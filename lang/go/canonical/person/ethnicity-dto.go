package person

// Source of truth: canonical-entities/docs/person/ethnicity.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	cdc_race_and_ethnicity "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	omb_spd_15 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	ons_ethnic_group_2021 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// EthnicityDto is the data transfer object for Ethnicity. OMBSPD15,
// CDCRaceAndEthnicity and ONSEthnicGroup2021 hold the IDs of the standard
// entries instead of the entries.
type EthnicityDto struct {
	Id                  id.ID                                    `json:"id"`
	Name                optioner.Option[string]                  `json:"name,omitzero"`
	Description         optioner.Option[description.Description] `json:"description,omitzero"`
	OMBSPD15            optioner.Option[id.ID]                   `json:"omb-spd-15,omitzero"`
	CDCRaceAndEthnicity optioner.Option[id.ID]                   `json:"cdc-race-and-ethnicity,omitzero"`
	ONSEthnicGroup2021  optioner.Option[id.ID]                   `json:"ons-ethnic-group-2021,omitzero"`
}

// Validate applies the Ethnicity rules, with the standard entries checked as
// IDs.
func (this EthnicityDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errEthnicityIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.OMBSPD15.Empty() && this.CDCRaceAndEthnicity.Empty() && this.ONSEthnicGroup2021.Empty() {
		errs = append(errs, errEthnicityRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := ethnicityNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errEthnicityNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errEthnicityDescriptionFn("%w", err))
		}
	}

	if this.OMBSPD15.Defined() {
		if err := this.OMBSPD15.Get().Validate(); err != nil {
			errs = append(errs, errOMBSPD15Fn("%w", err))
		}
	}

	if this.CDCRaceAndEthnicity.Defined() {
		if err := this.CDCRaceAndEthnicity.Get().Validate(); err != nil {
			errs = append(errs, errCDCFn("%w", err))
		}
	}

	if this.ONSEthnicGroup2021.Defined() {
		if err := this.ONSEthnicGroup2021.Get().Validate(); err != nil {
			errs = append(errs, errONS2021Fn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this EthnicityDto) MarshalJSON() ([]byte, error) {
	type alias EthnicityDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// EthnicityDto. The receiver is unchanged on error or JSON null.
func (this *EthnicityDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias EthnicityDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := EthnicityDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves OMBSPD15, CDCRaceAndEthnicity and ONSEthnicGroup2021 in
// field order and returns the validated Ethnicity. Every resolution failure
// wraps resolve.ErrResolve. A resolver is only called when its field is
// present, so it may be nil otherwise.
func (this EthnicityDto) ToModel(
	ombEntries resolve.Resolver[id.ID, omb_spd_15.OMBSPD15],
	cdcEntries resolve.Resolver[id.ID, cdc_race_and_ethnicity.CDCRaceAndEthnicity],
	onsEntries resolve.Resolver[id.ID, ons_ethnic_group_2021.ONSEthnicGroup2021],
) (Ethnicity, error) {
	if err := this.Validate(); err != nil {
		return Ethnicity{}, err
	}

	var errs []error

	omb, err := resolve.Option(ombEntries, this.OMBSPD15)

	if err != nil {
		errs = append(errs, fmt.Errorf("omb-spd-15 %w", err))
	}

	cdc, err := resolve.Option(cdcEntries, this.CDCRaceAndEthnicity)

	if err != nil {
		errs = append(errs, fmt.Errorf("cdc-race-and-ethnicity %w", err))
	}

	ons, err := resolve.Option(onsEntries, this.ONSEthnicGroup2021)

	if err != nil {
		errs = append(errs, fmt.Errorf("ons-ethnic-group-2021 %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Ethnicity{}, err
	}

	ethnicity := Ethnicity{
		Id:                  this.Id,
		Name:                this.Name,
		Description:         this.Description,
		OMBSPD15:            omb,
		CDCRaceAndEthnicity: cdc,
		ONSEthnicGroup2021:  ons,
	}

	if err := ethnicity.Validate(); err != nil {
		return Ethnicity{}, err
	}

	return ethnicity, nil
}

// ToDto returns the EthnicityDto for this Ethnicity.
func (this Ethnicity) ToDto() EthnicityDto {
	return EthnicityDto{
		Id:                  this.Id,
		Name:                this.Name,
		Description:         this.Description,
		OMBSPD15:            optioner.Map(this.OMBSPD15, func(entry omb_spd_15.OMBSPD15) id.ID { return entry.Id }),
		CDCRaceAndEthnicity: optioner.Map(this.CDCRaceAndEthnicity, func(entry cdc_race_and_ethnicity.CDCRaceAndEthnicity) id.ID { return entry.Id }),
		ONSEthnicGroup2021:  optioner.Map(this.ONSEthnicGroup2021, func(entry ons_ethnic_group_2021.ONSEthnicGroup2021) id.ID { return entry.Id }),
	}
}

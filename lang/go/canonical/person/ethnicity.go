package person

// Source of truth: canonical-entities/docs/person/ethnicity.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	cdc_race_and_ethnicity "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	omb_spd_15 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	ons_ethnic_group_2021 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	ethnicityNameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalidEthnicity is wrapped by every Ethnicity validation error.
	ErrInvalidEthnicity     = errorer.New("invalid ethnicity")
	ErrEthnicityName        = errorer.New("name")
	ErrEthnicityDescription = errorer.New("description")
	ErrOMBSPD15             = errorer.New("omb-spd-15")
	ErrCDCRaceAndEthnicity  = errorer.New("cdc-race-and-ethnicity")
	ErrONSEthnicGroup2021   = errorer.New("ons-ethnic-group-2021")
	ErrEthnicityRequired    = errorer.New("required")

	errEthnicityIdFn          = errorer.Func(ErrInvalidEthnicity, id.ErrInvalid)
	errEthnicityNameFn        = errorer.Func(ErrInvalidEthnicity, ErrEthnicityName)
	errEthnicityDescriptionFn = errorer.Func(ErrInvalidEthnicity, ErrEthnicityDescription)
	errOMBSPD15Fn             = errorer.Func(ErrInvalidEthnicity, ErrOMBSPD15)
	errCDCFn                  = errorer.Func(ErrInvalidEthnicity, ErrCDCRaceAndEthnicity)
	errONS2021Fn              = errorer.Func(ErrInvalidEthnicity, ErrONSEthnicGroup2021)
	errEthnicityRequiredFn    = errorer.Func(ErrInvalidEthnicity, ErrEthnicityRequired)
)

// Ethnicity is an ethnic group a person identifies with, such as Hispanic or
// Latino or Indian, independent of any one coding standard. It links to the
// entry for it in each standard that has one. The linked records are not owned.
type Ethnicity struct {
	Id                  id.ID                                                       `json:"id"`
	Name                optioner.Option[string]                                     `json:"name,omitzero"`
	Description         optioner.Option[description.Description]                    `json:"description,omitzero"`
	OMBSPD15            optioner.Option[omb_spd_15.OMBSPD15]                        `json:"omb-spd-15,omitzero"`
	CDCRaceAndEthnicity optioner.Option[cdc_race_and_ethnicity.CDCRaceAndEthnicity] `json:"cdc-race-and-ethnicity,omitzero"`
	ONSEthnicGroup2021  optioner.Option[ons_ethnic_group_2021.ONSEthnicGroup2021]   `json:"ons-ethnic-group-2021,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidEthnicity and the field's sentinel. At least one
// field must be present. Lengths are counted in characters (runes), not bytes.
func (this Ethnicity) Validate() error {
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
func (this Ethnicity) MarshalJSON() ([]byte, error) {
	type alias Ethnicity
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Ethnicity. The receiver is unchanged on error or JSON null.
func (this *Ethnicity) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Ethnicity
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	ethnicity := Ethnicity(decoded)

	if err := ethnicity.Validate(); err != nil {
		return err
	}

	*this = ethnicity
	return nil
}

// NewEthnicity returns a validated Ethnicity with a new ID. Pass optioner.None
// for any part that is not present.
func NewEthnicity(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	omb optioner.Option[omb_spd_15.OMBSPD15],
	cdc optioner.Option[cdc_race_and_ethnicity.CDCRaceAndEthnicity],
	ons optioner.Option[ons_ethnic_group_2021.ONSEthnicGroup2021],
) (Ethnicity, error) {
	ethnicity := Ethnicity{
		Id:                  id.Random(),
		Name:                name,
		Description:         desc,
		OMBSPD15:            omb,
		CDCRaceAndEthnicity: cdc,
		ONSEthnicGroup2021:  ons,
	}

	if err := ethnicity.Validate(); err != nil {
		return Ethnicity{}, err
	}

	return ethnicity, nil
}

// MustNewEthnicity is like NewEthnicity but panics if the Ethnicity is
// invalid.
func MustNewEthnicity(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	omb optioner.Option[omb_spd_15.OMBSPD15],
	cdc optioner.Option[cdc_race_and_ethnicity.CDCRaceAndEthnicity],
	ons optioner.Option[ons_ethnic_group_2021.ONSEthnicGroup2021],
) Ethnicity {
	ethnicity, err := NewEthnicity(name, desc, omb, cdc, ons)

	if err != nil {
		panic(err)
	}

	return ethnicity
}

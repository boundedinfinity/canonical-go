package phone_number

// Source of truth: canonical-entities/docs/phone/phone-number.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PhoneNumberDto is the data transfer object for PhoneNumber. Region holds the
// ID of the ISO3166 entry instead of the entry itself. E164 is computed from
// CountryCode and NationalSignificantNumber, so a value supplied in JSON is
// ignored.
type PhoneNumberDto struct {
	Id                        id.ID                   `json:"id"`
	CountryCode               int                     `json:"country-code"`
	NationalSignificantNumber string                  `json:"national-significant-number"`
	E164                      string                  `json:"e164"`
	Region                    id.ID                   `json:"region"`
	Extension                 optioner.Option[string] `json:"extension,omitzero"`
}

// Validate applies the PhoneNumber rules, with Region checked as an ID. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this PhoneNumberDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := countryCodeValidation.Validate(this.CountryCode); err != nil {
		errs = append(errs, errCountryCodeFn("%w", err))
	}

	if err := nationalSignificantNumberValidation.Validate(this.NationalSignificantNumber); err != nil {
		errs = append(errs, errNationalSignificantNumberFn("%w", err))
	}

	if err := e164Validation.Validate(this.E164); err != nil {
		errs = append(errs, errE164Fn("%w", err))
	}

	if err := this.Region.Validate(); err != nil {
		errs = append(errs, errRegionFn("%w", err))
	}

	if this.Extension.Defined() {
		if err := extensionValidation.Validate(this.Extension.Get()); err != nil {
			errs = append(errs, errExtensionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PhoneNumberDto) MarshalJSON() ([]byte, error) {
	type alias PhoneNumberDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PhoneNumberDto. E164 is computed from CountryCode and NationalSignificantNumber,
// so a value supplied in the JSON is ignored. The receiver is unchanged on error
// or JSON null.
func (this *PhoneNumberDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PhoneNumberDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PhoneNumberDto(decoded)
	dto.E164 = e164Of(dto.CountryCode, dto.NationalSignificantNumber)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Region and returns the validated PhoneNumber. E164 is
// computed from CountryCode and NationalSignificantNumber. A resolution failure
// wraps resolve.ErrResolve.
func (this PhoneNumberDto) ToModel(regions resolve.Resolver[id.ID, iso_3166.ISO3166]) (PhoneNumber, error) {
	if err := this.Validate(); err != nil {
		return PhoneNumber{}, err
	}

	region, err := resolve.One(regions, this.Region)

	if err != nil {
		return PhoneNumber{}, fmt.Errorf("region %w", err)
	}

	phoneNumber := PhoneNumber{
		Id:                        this.Id,
		CountryCode:               this.CountryCode,
		NationalSignificantNumber: this.NationalSignificantNumber,
		E164:                      e164Of(this.CountryCode, this.NationalSignificantNumber),
		Region:                    region,
		Extension:                 this.Extension,
	}

	if err := phoneNumber.Validate(); err != nil {
		return PhoneNumber{}, err
	}

	return phoneNumber, nil
}

// ToDto returns the PhoneNumberDto for this PhoneNumber.
func (this PhoneNumber) ToDto() PhoneNumberDto {
	return PhoneNumberDto{
		Id:                        this.Id,
		CountryCode:               this.CountryCode,
		NationalSignificantNumber: this.NationalSignificantNumber,
		E164:                      this.E164,
		Region:                    this.Region.Id,
		Extension:                 this.Extension,
	}
}

package iso_3166_2

// Source of truth: canonical-entities/docs/specifications/iso/iso-3166-2.md,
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

// ISO31662Dto is the data transfer object for ISO31662. Country holds the
// country's Alpha2Code and Parent holds the parent's Code, instead of the models
// themselves.
type ISO31662Dto struct {
	Id            id.ID                   `json:"id"`
	Code          string                  `json:"code"`
	Country       string                  `json:"country"`
	Name          string                  `json:"name"`
	Category      optioner.Option[string] `json:"category,omitzero"`
	Parent        optioner.Option[string] `json:"parent,omitzero"`
	AlternateCode optioner.Option[string] `json:"alternate-code,omitzero"`
	PreviousCode  optioner.Option[string] `json:"previous-code,omitzero"`
}

// Validate applies the ISO31662 rules, with Country checked as an Alpha2Code and
// Parent checked as a Code. A parent belongs to the same country when its Code
// starts with Country. A DTO cannot show a parent chain, so the no-cycles rule
// is checked by ToModel instead. Each failure wraps ErrInvalidISO31662 and the
// field's sentinel.
func (this ISO31662Dto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := codeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCodeFn("%w", err))
	}

	entry, inData := entriesByCode[this.Code]

	if !inData {
		errs = append(errs, errCodeFn("%q is not a code in iso-3166-2.json", this.Code))
	}

	if err := countryValidation.Validate(this.Country); err != nil {
		errs = append(errs, errCountryFn("%w", err))
	}

	if len(this.Code) < 2 || this.Code[:2] != this.Country {
		errs = append(errs, errCountryMismatchFn("%q, %q", this.Code, this.Country))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	} else if inData && this.Name != entry.Name {
		errs = append(errs, errNameFn("%q is not the iso-3166-2.json name %q for %q", this.Name, entry.Name, this.Code))
	}

	if this.Category.Defined() {
		if err := categoryValidation.Validate(this.Category.Get()); err != nil {
			errs = append(errs, errCategoryFn("%w", err))
		}
	}

	if this.Parent.Defined() {
		parent := this.Parent.Get()

		if err := parentValidation.Validate(parent); err != nil {
			errs = append(errs, errParentFn("%w", err))
		}

		if len(parent) < 2 || parent[:2] != this.Country {
			errs = append(errs, errParentCountryFn("%q, %q", parent, this.Country))
		}

		if parent == this.Code {
			errs = append(errs, errParentSelfFn("%q", this.Code))
		}
	}

	if this.AlternateCode.Defined() {
		if err := alternateCodeValidation.Validate(this.AlternateCode.Get()); err != nil {
			errs = append(errs, errAlternateCodeFn("%w", err))
		}
	}

	if this.PreviousCode.Defined() {
		if err := previousCodeValidation.Validate(this.PreviousCode.Get()); err != nil {
			errs = append(errs, errPreviousCodeFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ISO31662Dto) MarshalJSON() ([]byte, error) {
	type alias ISO31662Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISO31662Dto. A JSON null leaves the ISO31662Dto unchanged.
func (this *ISO31662Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO31662Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ISO31662Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Country (by Alpha2Code) and Parent (by Code) and returns the
// validated ISO31662. Every resolution failure is reported and wraps
// resolve.ErrResolve. The subdivisions resolver is only called when Parent is
// present, so it may be nil otherwise.
func (this ISO31662Dto) ToModel(
	countries resolve.Resolver[string, iso_3166.ISO3166],
	subdivisions resolve.Resolver[string, ISO31662],
) (ISO31662, error) {
	if err := this.Validate(); err != nil {
		return ISO31662{}, err
	}

	var errs []error

	country, err := resolve.One(countries, this.Country)

	if err != nil {
		errs = append(errs, fmt.Errorf("country %w", err))
	}

	parent, err := resolve.Option(subdivisions, this.Parent)

	if err != nil {
		errs = append(errs, fmt.Errorf("parent %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return ISO31662{}, err
	}

	iso := ISO31662{
		Id:            this.Id,
		Code:          this.Code,
		Country:       country,
		Name:          this.Name,
		Category:      this.Category,
		Parent:        parent,
		AlternateCode: this.AlternateCode,
		PreviousCode:  this.PreviousCode,
	}

	if err := iso.Validate(); err != nil {
		return ISO31662{}, err
	}

	return iso, nil
}

// ToDto returns the ISO31662Dto for this ISO31662.
func (this ISO31662) ToDto() ISO31662Dto {
	return ISO31662Dto{
		Id:            this.Id,
		Code:          this.Code,
		Country:       this.Country.Alpha2Code,
		Name:          this.Name,
		Category:      this.Category,
		Parent:        optioner.Map(this.Parent, iso31662Code),
		AlternateCode: this.AlternateCode,
		PreviousCode:  this.PreviousCode,
	}
}

func iso31662Code(iso ISO31662) string {
	return iso.Code
}

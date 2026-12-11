package language

// Source of truth: canonical-entities/docs/language/language.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// LanguageDto is the data transfer object for Language. ISO639 and HL7Language
// hold the IDs of the ISO639 and HL7Language records instead of the records.
type LanguageDto struct {
	Id          id.ID                     `json:"id"`
	Name        optioner.Option[string]   `json:"name,omitzero"`
	Aliases     optioner.Option[[]string] `json:"aliases,omitzero"`
	ISO639      optioner.Option[id.ID]    `json:"iso-639,omitzero"`
	HL7Language optioner.Option[id.ID]    `json:"hl7-language,omitzero"`
}

// Validate applies the Language rules, with ISO639 and HL7Language checked as
// IDs. Each failure wraps ErrInvalid and the field's sentinel.
func (this LanguageDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.Name.Empty() && this.Aliases.Empty() && this.ISO639.Empty() && this.HL7Language.Empty() {
		errs = append(errs, errRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := nameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errNameFn("%w", err))
		}
	}

	if this.Aliases.Defined() {
		aliases := this.Aliases.Get()

		if err := aliasesValidation.Validate(aliases); err != nil {
			errs = append(errs, errAliasesFn("%w", err))
		}

		seen := map[string]int{}

		for i, alias := range aliases {
			if j, ok := seen[alias]; ok {
				errs = append(errs, errAliasesFn("[%d] %q repeats [%d]", i, alias, j))
			} else {
				seen[alias] = i
			}
		}
	}

	if this.ISO639.Defined() {
		if err := this.ISO639.Get().Validate(); err != nil {
			errs = append(errs, errISO639Fn("%w", err))
		}
	}

	if this.HL7Language.Defined() {
		if err := this.HL7Language.Get().Validate(); err != nil {
			errs = append(errs, errHL7LanguageFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this LanguageDto) MarshalJSON() ([]byte, error) {
	type alias LanguageDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LanguageDto. The receiver is unchanged on error or JSON null.
func (this *LanguageDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LanguageDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := LanguageDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves ISO639 and HL7Language and returns the validated Language.
// Every resolution failure is reported and wraps resolve.ErrResolve. A
// resolver is only called when its field is present, so it may be nil
// otherwise.
func (this LanguageDto) ToModel(
	codes resolve.Resolver[id.ID, iso_639.ISO639],
	hl7Languages resolve.Resolver[id.ID, hl7_language.HL7Language],
) (Language, error) {
	if err := this.Validate(); err != nil {
		return Language{}, err
	}

	var errs []error

	isoEntry, err := resolve.Option(codes, this.ISO639)

	if err != nil {
		errs = append(errs, fmt.Errorf("iso-639 %w", err))
	}

	hl7Entry, err := resolve.Option(hl7Languages, this.HL7Language)

	if err != nil {
		errs = append(errs, fmt.Errorf("hl7-language %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Language{}, err
	}

	language := Language{
		Id:          this.Id,
		Name:        this.Name,
		Aliases:     this.Aliases,
		ISO639:      isoEntry,
		HL7Language: hl7Entry,
	}

	if err := language.Validate(); err != nil {
		return Language{}, err
	}

	return language, nil
}

// ToDto returns the LanguageDto for this Language.
func (this Language) ToDto() LanguageDto {
	return LanguageDto{
		Id:          this.Id,
		Name:        this.Name,
		Aliases:     this.Aliases,
		ISO639:      optioner.Map(this.ISO639, func(v iso_639.ISO639) id.ID { return v.Id }),
		HL7Language: optioner.Map(this.HL7Language, func(v hl7_language.HL7Language) id.ID { return v.Id }),
	}
}

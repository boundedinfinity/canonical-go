package affix

// Source of truth: canonical-entities/docs/person/affix/suffix.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SuffixDto is the data transfer object for Suffix. Category holds the ID of
// the SuffixCategory instead of the category itself.
type SuffixDto struct {
	Id            id.ID                                    `json:"id"`
	Name          string                                   `json:"name"`
	Abbreviations optioner.Option[[]string]                `json:"abbreviations,omitzero"`
	Description   optioner.Option[description.Description] `json:"description,omitzero"`
	Category      id.ID                                    `json:"category"`
}

// Validate applies the Suffix rules, with Category checked as an ID. Each
// failure wraps ErrInvalidSuffix and the field's sentinel.
func (this SuffixDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errSuffixIdFn("%w", err))
	}

	if err := suffixNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errSuffixNameFn("%w", err))
	}

	if this.Abbreviations.Defined() {
		abbreviations := this.Abbreviations.Get()

		if err := suffixAbbreviationsValidation.Validate(abbreviations); err != nil {
			errs = append(errs, errSuffixAbbreviationsFn("%w", err))
		}

		seen := map[string]int{}

		for i, abbreviation := range abbreviations {
			if j, ok := seen[abbreviation]; ok {
				errs = append(errs, errSuffixAbbreviationsFn("[%d] %q repeats [%d]", i, abbreviation, j))
			} else {
				seen[abbreviation] = i
			}
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errSuffixDescriptionFn("%w", err))
		}
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errSuffixCategoryFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this SuffixDto) MarshalJSON() ([]byte, error) {
	type alias SuffixDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// SuffixDto. The receiver is unchanged on error or JSON null.
func (this *SuffixDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SuffixDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := SuffixDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Category and returns the validated Suffix. A resolution
// failure wraps resolve.ErrResolve.
func (this SuffixDto) ToModel(categories resolve.Resolver[id.ID, SuffixCategory]) (Suffix, error) {
	if err := this.Validate(); err != nil {
		return Suffix{}, err
	}

	category, err := resolve.One(categories, this.Category)

	if err != nil {
		return Suffix{}, fmt.Errorf("category %w", err)
	}

	suffix := Suffix{
		Id:            this.Id,
		Name:          this.Name,
		Abbreviations: this.Abbreviations,
		Description:   this.Description,
		Category:      category,
	}

	if err := suffix.Validate(); err != nil {
		return Suffix{}, err
	}

	return suffix, nil
}

// ToDto returns the SuffixDto for this Suffix.
func (this Suffix) ToDto() SuffixDto {
	return SuffixDto{
		Id:            this.Id,
		Name:          this.Name,
		Abbreviations: this.Abbreviations,
		Description:   this.Description,
		Category:      this.Category.Id,
	}
}

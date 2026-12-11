package affix

// Source of truth: canonical-entities/docs/person/affix/prefix.md,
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

// PrefixDto is the data transfer object for Prefix. Category holds the ID of
// the PrefixCategory instead of the category itself.
type PrefixDto struct {
	Id            id.ID                                    `json:"id"`
	Name          string                                   `json:"name"`
	Abbreviations optioner.Option[[]string]                `json:"abbreviations,omitzero"`
	Description   optioner.Option[description.Description] `json:"description,omitzero"`
	Category      id.ID                                    `json:"category"`
}

// Validate applies the Prefix rules, with Category checked as an ID. Each
// failure wraps ErrInvalidPrefix and the field's sentinel.
func (this PrefixDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errPrefixIdFn("%w", err))
	}

	if err := prefixNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errPrefixNameFn("%w", err))
	}

	if this.Abbreviations.Defined() {
		abbreviations := this.Abbreviations.Get()

		if err := prefixAbbreviationsValidation.Validate(abbreviations); err != nil {
			errs = append(errs, errPrefixAbbreviationsFn("%w", err))
		}

		seen := map[string]int{}

		for i, abbreviation := range abbreviations {
			if j, ok := seen[abbreviation]; ok {
				errs = append(errs, errPrefixAbbreviationsFn("[%d] %q repeats [%d]", i, abbreviation, j))
			} else {
				seen[abbreviation] = i
			}
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errPrefixDescriptionFn("%w", err))
		}
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errPrefixCategoryFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PrefixDto) MarshalJSON() ([]byte, error) {
	type alias PrefixDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PrefixDto. The receiver is unchanged on error or JSON null.
func (this *PrefixDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrefixDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PrefixDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Category and returns the validated Prefix. A resolution
// failure wraps resolve.ErrResolve.
func (this PrefixDto) ToModel(categories resolve.Resolver[id.ID, PrefixCategory]) (Prefix, error) {
	if err := this.Validate(); err != nil {
		return Prefix{}, err
	}

	category, err := resolve.One(categories, this.Category)

	if err != nil {
		return Prefix{}, fmt.Errorf("category %w", err)
	}

	prefix := Prefix{
		Id:            this.Id,
		Name:          this.Name,
		Abbreviations: this.Abbreviations,
		Description:   this.Description,
		Category:      category,
	}

	if err := prefix.Validate(); err != nil {
		return Prefix{}, err
	}

	return prefix, nil
}

// ToDto returns the PrefixDto for this Prefix.
func (this Prefix) ToDto() PrefixDto {
	return PrefixDto{
		Id:            this.Id,
		Name:          this.Name,
		Abbreviations: this.Abbreviations,
		Description:   this.Description,
		Category:      this.Category.Id,
	}
}

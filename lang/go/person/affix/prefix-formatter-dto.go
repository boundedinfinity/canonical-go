package affix

// Source of truth: domain-model/person/affix/prefix-formatter.md,
// domain-model/person/affix/affix-formatter.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PrefixFormatterDto is the data transfer object for PrefixFormatter.
// Categories holds the IDs of the PrefixCategory values instead of the
// categories. JSON is flat: {"id", "name", "description", "abbreviate",
// "separator", "categories"}.
type PrefixFormatterDto struct {
	AffixFormatter
	Categories optioner.Option[[]id.ID] `json:"categories,omitzero"`
}

// Validate applies the PrefixFormatter rules, with each category checked as
// an ID. Each failure wraps ErrInvalidFormatter and the field's sentinel.
func (this PrefixFormatterDto) Validate() error {
	errs := []error{this.AffixFormatter.Validate()}

	if this.Categories.Defined() {
		if err := formatterIdsValidation.Validate(this.Categories.Get()); err != nil {
			errs = append(errs, errFormatterCategoriesFn("%w", err))
		}

		for i, category := range this.Categories.Get() {
			if err := category.Validate(); err != nil {
				errs = append(errs, errFormatterCategoriesFn("[%d] %w", i, err))
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PrefixFormatterDto) MarshalJSON() ([]byte, error) {
	type alias PrefixFormatterDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PrefixFormatterDto. A JSON null leaves the PrefixFormatterDto unchanged.
func (this *PrefixFormatterDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrefixFormatterDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PrefixFormatterDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Categories and returns the validated PrefixFormatter.
// A resolution failure wraps resolver.ErrResolve. categories may be nil when
// Categories is absent.
func (this PrefixFormatterDto) ToModel(categories resolver.Resolver[id.ID, PrefixCategory]) (PrefixFormatter, error) {
	if err := this.Validate(); err != nil {
		return PrefixFormatter{}, err
	}

	resolved, err := resolver.OptionAll(categories, this.Categories)

	if err != nil {
		return PrefixFormatter{}, fmt.Errorf("categories %w", err)
	}

	formatter := PrefixFormatter{AffixFormatter: this.AffixFormatter, Categories: resolved}

	if err := formatter.Validate(); err != nil {
		return PrefixFormatter{}, err
	}

	return formatter, nil
}

// ToDto returns the PrefixFormatterDto for this PrefixFormatter.
func (this PrefixFormatter) ToDto() PrefixFormatterDto {
	return PrefixFormatterDto{
		AffixFormatter: this.AffixFormatter,
		Categories:     optioner.Map(this.Categories, prefixCategoryIds),
	}
}

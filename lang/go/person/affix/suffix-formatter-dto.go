package affix

// Source of truth: domain-model/person/affix/suffix-formatter.md,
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

// SuffixFormatterDto is the data transfer object for SuffixFormatter.
// Categories holds the IDs of the SuffixCategory values instead of the
// categories. JSON is flat: {"id", "name", "description", "abbreviate",
// "separator", "categories"}.
type SuffixFormatterDto struct {
	AffixFormatter
	Categories optioner.Option[[]id.ID] `json:"categories,omitzero"`
}

// Validate applies the SuffixFormatter rules, with each category checked as
// an ID. Each failure wraps ErrInvalidFormatter and the field's sentinel.
func (this SuffixFormatterDto) Validate() error {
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
func (this SuffixFormatterDto) MarshalJSON() ([]byte, error) {
	type alias SuffixFormatterDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// SuffixFormatterDto. A JSON null leaves the SuffixFormatterDto unchanged.
func (this *SuffixFormatterDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SuffixFormatterDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := SuffixFormatterDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Categories and returns the validated SuffixFormatter.
// A resolution failure wraps resolver.ErrResolve. categories may be nil when
// Categories is absent.
func (this SuffixFormatterDto) ToModel(categories resolver.Resolver[id.ID, SuffixCategory]) (SuffixFormatter, error) {
	if err := this.Validate(); err != nil {
		return SuffixFormatter{}, err
	}

	resolved, err := resolver.OptionAll(categories, this.Categories)

	if err != nil {
		return SuffixFormatter{}, fmt.Errorf("categories %w", err)
	}

	formatter := SuffixFormatter{AffixFormatter: this.AffixFormatter, Categories: resolved}

	if err := formatter.Validate(); err != nil {
		return SuffixFormatter{}, err
	}

	return formatter, nil
}

// ToDto returns the SuffixFormatterDto for this SuffixFormatter.
func (this SuffixFormatter) ToDto() SuffixFormatterDto {
	return SuffixFormatterDto{
		AffixFormatter: this.AffixFormatter,
		Categories:     optioner.Map(this.Categories, suffixCategoryIds),
	}
}

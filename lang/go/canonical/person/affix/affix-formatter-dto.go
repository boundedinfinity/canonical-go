package affix

// Source of truth: canonical-entities/docs/person/affix/affix-formatter.md,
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

// AffixFormatterDto is the data transfer object for AffixFormatter.
// Categories holds the IDs of the categories instead of the categories.
type AffixFormatterDto struct {
	Id          id.ID                                    `json:"id"`
	Kind        Kind                                     `json:"kind"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Abbreviate  bool                                     `json:"abbreviate"`
	Categories  optioner.Option[[]id.ID]                 `json:"categories,omitzero"`
	Separator   string                                   `json:"separator"`
}

// Validate applies the AffixFormatter rules, with each category checked as an
// ID. Each failure wraps ErrInvalidFormatter and the field's sentinel. The
// category kind rule needs the categories themselves, so ToModel checks it.
func (this AffixFormatterDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errFormatterIdFn("%w", err))
	}

	if this.Kind != KindPrefix && this.Kind != KindSuffix {
		errs = append(errs, errFormatterKindFn("%q must be one of: %s, %s", this.Kind, KindPrefix, KindSuffix))
	}

	if err := formatterNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errFormatterNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errFormatterDescriptionFn("%w", err))
		}
	}

	if this.Categories.Defined() {
		categories := this.Categories.Get()

		if err := formatterIdsValidation.Validate(categories); err != nil {
			errs = append(errs, errFormatterCategoriesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, category := range categories {
			if err := category.Validate(); err != nil {
				errs = append(errs, errFormatterCategoriesFn("[%d] %w", i, err))
			}

			if j, ok := seen[category]; ok {
				errs = append(errs, errFormatterCategoriesFn("[%d] repeats [%d] (%s)", i, j, category))
			} else {
				seen[category] = i
			}
		}
	}

	if err := formatterSeparatorValidation.Validate(this.Separator); err != nil {
		errs = append(errs, errFormatterSeparatorFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AffixFormatterDto) MarshalJSON() ([]byte, error) {
	type alias AffixFormatterDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AffixFormatterDto. The receiver is unchanged on error or JSON null.
func (this *AffixFormatterDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AffixFormatterDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AffixFormatterDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Categories and returns the validated AffixFormatter. The
// resolver returns a PrefixCategory or SuffixCategory, and the rebuilt model's
// Validate checks that each matches Kind. A resolution failure wraps
// resolve.ErrResolve. categories may be nil when Categories is absent.
func (this AffixFormatterDto) ToModel(categories resolve.Resolver[id.ID, AffixCategory]) (AffixFormatter, error) {
	if err := this.Validate(); err != nil {
		return AffixFormatter{}, err
	}

	resolved, err := resolve.OptionAll(categories, this.Categories)

	if err != nil {
		return AffixFormatter{}, fmt.Errorf("categories %w", err)
	}

	formatter := AffixFormatter{
		Id:          this.Id,
		Kind:        this.Kind,
		Name:        this.Name,
		Description: this.Description,
		Abbreviate:  this.Abbreviate,
		Categories:  resolved,
		Separator:   this.Separator,
	}

	if err := formatter.Validate(); err != nil {
		return AffixFormatter{}, err
	}

	return formatter, nil
}

// ToDto returns the AffixFormatterDto for this AffixFormatter.
func (this AffixFormatter) ToDto() AffixFormatterDto {
	return AffixFormatterDto{
		Id:          this.Id,
		Kind:        this.Kind,
		Name:        this.Name,
		Description: this.Description,
		Abbreviate:  this.Abbreviate,
		Categories:  optioner.Map(this.Categories, affixCategoryIds),
		Separator:   this.Separator,
	}
}

func affixCategoryIds(categories []AffixCategory) []id.ID {
	ids := make([]id.ID, len(categories))

	for i, category := range categories {
		ids[i] = category.categoryId()
	}

	return ids
}

package name

// Source of truth: canonical-entities/docs/person/name/categorized-name.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrCategorizedName is wrapped by every CategorizedName validation
	// error. The field sentinels ErrName and ErrCategory are shared with the
	// other types in this package; ErrActivePeriod is local to CategorizedName.
	ErrCategorizedName = errorer.New("invalid categorized name")

	// ErrActivePeriod is the Active Period field of CategorizedName.
	ErrActivePeriod = errorer.New("active-period")

	errCategorizedNameIdFn           = errorer.Func(ErrCategorizedName, id.ErrInvalid)
	errCategorizedNameNameFn         = errorer.Func(ErrCategorizedName, ErrName)
	errCategorizedNameCategoryFn     = errorer.Func(ErrCategorizedName, ErrCategory)
	errCategorizedNameActivePeriodFn = errorer.Func(ErrCategorizedName, ErrActivePeriod)
)

// CategorizedName is a Name together with its NameCategory, such as "Mark
// Twain" as a Pen Name or "Bob" as a Nickname. It owns the Name and the Active
// Period; the Category exists on its own.
type CategorizedName struct {
	Id           id.ID                               `json:"id"`
	Name         Name                                `json:"name"`
	Category     NameCategory                        `json:"category"`
	ActivePeriod optioner.Option[time.DateTimeRange] `json:"active-period,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrCategorizedName and the field's sentinel, plus the
// nested model's own errors. Active Period has no rule of its own; when it is
// present its Date Time Range validation is applied.
func (this CategorizedName) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errCategorizedNameIdFn("%w", err))
	}

	if err := this.Name.Validate(); err != nil {
		errs = append(errs, errCategorizedNameNameFn("%w", err))
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errCategorizedNameCategoryFn("%w", err))
	}

	if this.ActivePeriod.Defined() {
		if err := this.ActivePeriod.Get().Validate(); err != nil {
			errs = append(errs, errCategorizedNameActivePeriodFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CategorizedName) MarshalJSON() ([]byte, error) {
	type alias CategorizedName
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CategorizedName. The receiver is unchanged on error or JSON null.
func (this *CategorizedName) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CategorizedName
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	categorized := CategorizedName(decoded)

	if err := categorized.Validate(); err != nil {
		return err
	}

	*this = categorized
	return nil
}

// NewCategorizedName returns a validated CategorizedName with a new ID. Pass
// optioner.None for an Active Period that isn't known.
func NewCategorizedName(name Name, category NameCategory, activePeriod optioner.Option[time.DateTimeRange]) (CategorizedName, error) {
	categorized := CategorizedName{
		Id:           id.Random(),
		Name:         name,
		Category:     category,
		ActivePeriod: activePeriod,
	}

	if err := categorized.Validate(); err != nil {
		return CategorizedName{}, err
	}

	return categorized, nil
}

// MustNewCategorizedName is like NewCategorizedName but panics if the
// CategorizedName is invalid.
func MustNewCategorizedName(name Name, category NameCategory, activePeriod optioner.Option[time.DateTimeRange]) CategorizedName {
	categorized, err := NewCategorizedName(name, category, activePeriod)

	if err != nil {
		panic(err)
	}

	return categorized
}

// Package ieee_260_1 implements the IEEE2601 data type.
//
// Source of truth: canonical-entities/docs/specifications/ieee/ieee-260-1.md
package ieee_260_1

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ieee2601NameValidation     = validation.String[string]("name").Min(1).Max(50)
	ieee2601SymbolValidation   = validation.String[string]("symbol").Min(1).Max(10)
	ieee2601QuantityValidation = validation.String[string]("quantity").OneOf("mass", "length", "volume", "area", "angle", "voltage", "electric-current")

	// ErrInvalidIEEE2601 is wrapped by every IEEE2601 validation error.
	ErrInvalidIEEE2601 = errorer.New("invalid ieee 260.1 unit")

	// Field sentinels shared by the model and its DTO.
	ErrId       = id.ErrInvalid
	ErrName     = errorer.New("name")
	ErrSymbol   = errorer.New("symbol")
	ErrQuantity = errorer.New("quantity")

	errIEEE2601IdFn       = errorer.Func(ErrInvalidIEEE2601, ErrId)
	errIEEE2601NameFn     = errorer.Func(ErrInvalidIEEE2601, ErrName)
	errIEEE2601SymbolFn   = errorer.Func(ErrInvalidIEEE2601, ErrSymbol)
	errIEEE2601QuantityFn = errorer.Func(ErrInvalidIEEE2601, ErrQuantity)
)

// IEEE2601 is one unit of measurement listed in IEEE 260.1, Standard for
// Letter Symbols for Measurement Units, with its name and its standard symbol.
type IEEE2601 struct {
	Id       id.ID  `json:"id"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Quantity string `json:"quantity"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidIEEE2601 and the field's sentinel (ErrName, etc.).
// Lengths are counted in characters (runes), not bytes.
func (this IEEE2601) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIEEE2601IdFn("%w", err))
	}

	// TODO: ieee-260-1.json is missing from canonical-entities; dataset membership/equality rules are not enforced

	if err := ieee2601NameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errIEEE2601NameFn("%w", err))
	}

	if err := ieee2601SymbolValidation.Validate(this.Symbol); err != nil {
		errs = append(errs, errIEEE2601SymbolFn("%w", err))
	}

	if err := ieee2601QuantityValidation.Validate(this.Quantity); err != nil {
		errs = append(errs, errIEEE2601QuantityFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this IEEE2601) MarshalJSON() ([]byte, error) {
	type alias IEEE2601
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// IEEE2601. The receiver is unchanged on error or JSON null.
func (this *IEEE2601) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias IEEE2601
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := IEEE2601(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewIEEE2601 returns a validated IEEE2601 with a new ID.
func NewIEEE2601(name, symbol, quantity string) (IEEE2601, error) {
	unit := IEEE2601{
		Id:       id.Random(),
		Name:     name,
		Symbol:   symbol,
		Quantity: quantity,
	}

	if err := unit.Validate(); err != nil {
		return IEEE2601{}, err
	}

	return unit, nil
}

// MustNewIEEE2601 is like NewIEEE2601 but panics if the IEEE2601 is invalid.
func MustNewIEEE2601(name, symbol, quantity string) IEEE2601 {
	unit, err := NewIEEE2601(name, symbol, quantity)

	if err != nil {
		panic(err)
	}

	return unit
}

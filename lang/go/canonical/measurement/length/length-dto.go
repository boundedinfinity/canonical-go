package length

// Source of truth: canonical-entities/docs/measurement/length/length.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// LengthDto is the data transfer object for Length. Unit holds the ID of the
// LengthUnit instead of the unit itself.
type LengthDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the Length rules, with Unit checked as an ID.
func (this LengthDto) Validate() error {
	var errs []error

	if math.IsNaN(this.Amount) || math.IsInf(this.Amount, 0) {
		errs = append(errs, errAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this LengthDto) MarshalJSON() ([]byte, error) {
	type alias LengthDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LengthDto. The receiver is unchanged on error or JSON null.
func (this *LengthDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LengthDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := LengthDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated Length.
func (this LengthDto) ToModel(units resolve.Resolver[id.ID, LengthUnit]) (Length, error) {
	if err := this.Validate(); err != nil {
		return ZeroLength, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroLength, err
	}

	length := Length{Amount: this.Amount, Unit: unit}

	if err := length.Validate(); err != nil {
		return ZeroLength, err
	}

	return length, nil
}

// ToDto returns the LengthDto for a Length.
func (this Length) ToDto() LengthDto {
	return LengthDto{Amount: this.Amount, Unit: this.Unit.Id}
}

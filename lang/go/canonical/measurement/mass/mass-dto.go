package mass

// Source of truth: canonical-entities/docs/measurement/mass/mass.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// MassDto is the data transfer object for Mass. Unit holds the ID of the
// MassUnit instead of the unit itself.
type MassDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the Mass rules, with Unit checked as an ID.
func (this MassDto) Validate() error {
	var errs []error

	if math.IsNaN(this.Amount) || math.IsInf(this.Amount, 0) {
		errs = append(errs, errMassAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errMassAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errMassUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this MassDto) MarshalJSON() ([]byte, error) {
	type alias MassDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded MassDto.
// The receiver is unchanged on error or JSON null.
func (this *MassDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MassDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := MassDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated Mass.
func (this MassDto) ToModel(units resolve.Resolver[id.ID, MassUnit]) (Mass, error) {
	if err := this.Validate(); err != nil {
		return ZeroMass, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroMass, err
	}

	m := Mass{Amount: this.Amount, Unit: unit}

	if err := m.Validate(); err != nil {
		return ZeroMass, err
	}

	return m, nil
}

// ToDto returns the MassDto for a Mass.
func (this Mass) ToDto() MassDto {
	return MassDto{Amount: this.Amount, Unit: this.Unit.Id}
}

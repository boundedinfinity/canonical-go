package electric_current

// Source of truth: canonical-entities/docs/measurement/electric-current/electric-current.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ElectricCurrentDto is the data transfer object for ElectricCurrent. Unit holds the ID of the
// ElectricCurrentUnit instead of the unit itself.
type ElectricCurrentDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the ElectricCurrent rules, with Unit checked as an ID.
//
// The amount must be finite; it can be negative.
func (this ElectricCurrentDto) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errElectricCurrentAmountFn("%v must be a finite number", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errElectricCurrentUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ElectricCurrentDto) MarshalJSON() ([]byte, error) {
	type alias ElectricCurrentDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ElectricCurrentDto. The receiver is unchanged on error or JSON null.
func (this *ElectricCurrentDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ElectricCurrentDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ElectricCurrentDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated ElectricCurrent.
func (this ElectricCurrentDto) ToModel(units resolve.Resolver[id.ID, ElectricCurrentUnit]) (ElectricCurrent, error) {
	if err := this.Validate(); err != nil {
		return ZeroElectricCurrent, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroElectricCurrent, err
	}

	current := ElectricCurrent{Amount: this.Amount, Unit: unit}

	if err := current.Validate(); err != nil {
		return ZeroElectricCurrent, err
	}

	return current, nil
}

// ToDto returns the ElectricCurrentDto for this ElectricCurrent.
func (this ElectricCurrent) ToDto() ElectricCurrentDto {
	return ElectricCurrentDto{Amount: this.Amount, Unit: this.Unit.Id}
}

// ElectricCurrentUnitDto is the data transfer object for ElectricCurrentUnit. The unit refers
// to no other entity, so the DTO has the same fields, and its Validate reuses
// the model's.
type ElectricCurrentUnitDto struct {
	Id          id.ID                                    `json:"id"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	IEEE        optioner.Option[ieee_260_1.IEEE2601]     `json:"ieee-260-1,omitzero"`
	UCUM        optioner.Option[ucum.UCUM]               `json:"ucum,omitzero"`
}

// Validate applies the ElectricCurrentUnit rules.
func (this ElectricCurrentUnitDto) Validate() error {
	return ElectricCurrentUnit(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ElectricCurrentUnitDto) MarshalJSON() ([]byte, error) {
	type alias ElectricCurrentUnitDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ElectricCurrentUnitDto. The receiver is unchanged on error or JSON null.
func (this *ElectricCurrentUnitDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ElectricCurrentUnitDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ElectricCurrentUnitDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ElectricCurrentUnit for this ElectricCurrentUnitDto.
func (this ElectricCurrentUnitDto) ToModel() (ElectricCurrentUnit, error) {
	unit := ElectricCurrentUnit(this)

	if err := unit.Validate(); err != nil {
		return ElectricCurrentUnit{}, err
	}

	return unit, nil
}

// ToDto returns the ElectricCurrentUnitDto for this ElectricCurrentUnit.
func (this ElectricCurrentUnit) ToDto() ElectricCurrentUnitDto {
	return ElectricCurrentUnitDto(this)
}

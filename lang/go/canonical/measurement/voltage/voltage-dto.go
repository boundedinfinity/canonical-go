package voltage

// Source of truth: canonical-entities/docs/measurement/voltage/voltage.md,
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

// VoltageDto is the data transfer object for Voltage. Unit holds the ID of the
// VoltageUnit instead of the unit itself.
type VoltageDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the Voltage rules, with Unit checked as an ID.
//
// The amount must be finite; it can be negative.
func (this VoltageDto) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errVoltageAmountFn("%v must be a finite number", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errVoltageUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this VoltageDto) MarshalJSON() ([]byte, error) {
	type alias VoltageDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// VoltageDto. The receiver is unchanged on error or JSON null.
func (this *VoltageDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias VoltageDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := VoltageDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated Voltage.
func (this VoltageDto) ToModel(units resolve.Resolver[id.ID, VoltageUnit]) (Voltage, error) {
	if err := this.Validate(); err != nil {
		return ZeroVoltage, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroVoltage, err
	}

	voltage := Voltage{Amount: this.Amount, Unit: unit}

	if err := voltage.Validate(); err != nil {
		return ZeroVoltage, err
	}

	return voltage, nil
}

// ToDto returns the VoltageDto for this Voltage.
func (this Voltage) ToDto() VoltageDto {
	return VoltageDto{Amount: this.Amount, Unit: this.Unit.Id}
}

// VoltageUnitDto is the data transfer object for VoltageUnit. The unit refers
// to no other entity, so the DTO has the same fields, and its Validate reuses
// the model's.
type VoltageUnitDto struct {
	Id          id.ID                                    `json:"id"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	IEEE        optioner.Option[ieee2601.IEEE2601]       `json:"ieee-260-1,omitzero"`
	UCUM        optioner.Option[ucum.UCUM]               `json:"ucum,omitzero"`
}

// Validate applies the VoltageUnit rules.
func (this VoltageUnitDto) Validate() error {
	return VoltageUnit(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this VoltageUnitDto) MarshalJSON() ([]byte, error) {
	type alias VoltageUnitDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// VoltageUnitDto. The receiver is unchanged on error or JSON null.
func (this *VoltageUnitDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias VoltageUnitDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := VoltageUnitDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated VoltageUnit for this VoltageUnitDto.
func (this VoltageUnitDto) ToModel() (VoltageUnit, error) {
	unit := VoltageUnit(this)

	if err := unit.Validate(); err != nil {
		return VoltageUnit{}, err
	}

	return unit, nil
}

// ToDto returns the VoltageUnitDto for this VoltageUnit.
func (this VoltageUnit) ToDto() VoltageUnitDto {
	return VoltageUnitDto(this)
}

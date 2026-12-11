package angle

// Source of truth: canonical-entities/docs/measurement/angle/angle.md,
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

// AngleDto is the data transfer object for Angle. Unit holds the ID of the
// AngleUnit instead of the unit itself.
type AngleDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the Angle rules, with Unit checked as an ID.
//
// The amount must be finite; it can be negative.
func (this AngleDto) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errAngleAmountFn("%v must be a finite number", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errAngleUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AngleDto) MarshalJSON() ([]byte, error) {
	type alias AngleDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AngleDto. The receiver is unchanged on error or JSON null.
func (this *AngleDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AngleDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AngleDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated Angle.
func (this AngleDto) ToModel(units resolve.Resolver[id.ID, AngleUnit]) (Angle, error) {
	if err := this.Validate(); err != nil {
		return ZeroAngle, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroAngle, err
	}

	angle := Angle{Amount: this.Amount, Unit: unit}

	if err := angle.Validate(); err != nil {
		return ZeroAngle, err
	}

	return angle, nil
}

// ToDto returns the AngleDto for this Angle.
func (this Angle) ToDto() AngleDto {
	return AngleDto{Amount: this.Amount, Unit: this.Unit.Id}
}

// AngleUnitDto is the data transfer object for AngleUnit. The unit refers
// to no other entity, so the DTO has the same fields, and its Validate reuses
// the model's.
type AngleUnitDto struct {
	Id          id.ID                                    `json:"id"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	IEEE        optioner.Option[ieee2601.IEEE2601]       `json:"ieee-260-1,omitzero"`
	UCUM        optioner.Option[ucum.UCUM]               `json:"ucum,omitzero"`
}

// Validate applies the AngleUnit rules.
func (this AngleUnitDto) Validate() error {
	return AngleUnit(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this AngleUnitDto) MarshalJSON() ([]byte, error) {
	type alias AngleUnitDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AngleUnitDto. The receiver is unchanged on error or JSON null.
func (this *AngleUnitDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AngleUnitDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AngleUnitDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated AngleUnit for this AngleUnitDto.
func (this AngleUnitDto) ToModel() (AngleUnit, error) {
	unit := AngleUnit(this)

	if err := unit.Validate(); err != nil {
		return AngleUnit{}, err
	}

	return unit, nil
}

// ToDto returns the AngleUnitDto for this AngleUnit.
func (this AngleUnit) ToDto() AngleUnitDto {
	return AngleUnitDto(this)
}

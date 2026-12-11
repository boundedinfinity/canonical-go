package area

// Source of truth: canonical-entities/docs/measurement/area/area.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// AreaDto is the data transfer object for Area. Unit holds the ID of the
// AreaUnit instead of the unit itself.
type AreaDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the Area rules, with Unit checked as an ID.
//
// The amount must be finite and >= 0.
func (this AreaDto) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errAreaAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errAreaAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errAreaUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AreaDto) MarshalJSON() ([]byte, error) {
	type alias AreaDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AreaDto. The receiver is unchanged on error or JSON null.
func (this *AreaDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AreaDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AreaDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated Area.
func (this AreaDto) ToModel(units resolve.Resolver[id.ID, AreaUnit]) (Area, error) {
	if err := this.Validate(); err != nil {
		return ZeroArea, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroArea, err
	}

	area := Area{Amount: this.Amount, Unit: unit}

	if err := area.Validate(); err != nil {
		return ZeroArea, err
	}

	return area, nil
}

// ToDto returns the AreaDto for this Area.
func (this Area) ToDto() AreaDto {
	return AreaDto{Amount: this.Amount, Unit: this.Unit.Id}
}

// AreaUnitDto is the data transfer object for AreaUnit. The unit refers
// to no other entity, so the DTO has the same fields, and its Validate reuses
// the model's.
type AreaUnitDto struct {
	Id                      id.ID                                            `json:"id"`
	Name                    optioner.Option[string]                          `json:"name,omitzero"`
	Description             optioner.Option[description.Description]         `json:"description,omitzero"`
	IEEE                    optioner.Option[ieee_260_1.IEEE2601]             `json:"ieee-260-1,omitzero"`
	NIST                    optioner.Option[nist_handbook_44.NISTHandbook44] `json:"nist-handbook-44,omitzero"`
	UKWeightsAndMeasuresAct optioner.Option[uk.UKWeightsAndMeasuresAct1985]  `json:"uk-weights-and-measures-act-1985,omitzero"`
	UCUM                    optioner.Option[ucum.UCUM]                       `json:"ucum,omitzero"`
}

// Validate applies the AreaUnit rules.
func (this AreaUnitDto) Validate() error {
	return AreaUnit(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this AreaUnitDto) MarshalJSON() ([]byte, error) {
	type alias AreaUnitDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AreaUnitDto. The receiver is unchanged on error or JSON null.
func (this *AreaUnitDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AreaUnitDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AreaUnitDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated AreaUnit for this AreaUnitDto.
func (this AreaUnitDto) ToModel() (AreaUnit, error) {
	unit := AreaUnit(this)

	if err := unit.Validate(); err != nil {
		return AreaUnit{}, err
	}

	return unit, nil
}

// ToDto returns the AreaUnitDto for this AreaUnit.
func (this AreaUnit) ToDto() AreaUnitDto {
	return AreaUnitDto(this)
}

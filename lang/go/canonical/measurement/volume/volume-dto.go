package volume

// Source of truth: canonical-entities/docs/measurement/volume/volume.md,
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

// VolumeDto is the data transfer object for Volume. Unit holds the ID of the
// VolumeUnit instead of the unit itself.
type VolumeDto struct {
	Amount float64 `json:"amount"`
	Unit   id.ID   `json:"unit"`
}

// Validate applies the Volume rules, with Unit checked as an ID.
//
// The amount must be finite and >= 0.
func (this VolumeDto) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errVolumeAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errVolumeAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errVolumeUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this VolumeDto) MarshalJSON() ([]byte, error) {
	type alias VolumeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// VolumeDto. The receiver is unchanged on error or JSON null.
func (this *VolumeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias VolumeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := VolumeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Unit and returns the validated Volume.
func (this VolumeDto) ToModel(units resolve.Resolver[id.ID, VolumeUnit]) (Volume, error) {
	if err := this.Validate(); err != nil {
		return ZeroVolume, err
	}

	unit, err := resolve.One(units, this.Unit)

	if err != nil {
		return ZeroVolume, err
	}

	volume := Volume{Amount: this.Amount, Unit: unit}

	if err := volume.Validate(); err != nil {
		return ZeroVolume, err
	}

	return volume, nil
}

// ToDto returns the VolumeDto for this Volume.
func (this Volume) ToDto() VolumeDto {
	return VolumeDto{Amount: this.Amount, Unit: this.Unit.Id}
}

// VolumeUnitDto is the data transfer object for VolumeUnit. The unit refers
// to no other entity, so the DTO has the same fields, and its Validate reuses
// the model's.
type VolumeUnitDto struct {
	Id                      id.ID                                            `json:"id"`
	Name                    optioner.Option[string]                          `json:"name,omitzero"`
	Description             optioner.Option[description.Description]         `json:"description,omitzero"`
	IEEE                    optioner.Option[ieee_260_1.IEEE2601]             `json:"ieee-260-1,omitzero"`
	NIST                    optioner.Option[nist_handbook_44.NISTHandbook44] `json:"nist-handbook-44,omitzero"`
	UKWeightsAndMeasuresAct optioner.Option[uk.UKWeightsAndMeasuresAct1985]  `json:"uk-weights-and-measures-act-1985,omitzero"`
	UCUM                    optioner.Option[ucum.UCUM]                       `json:"ucum,omitzero"`
}

// Validate applies the VolumeUnit rules.
func (this VolumeUnitDto) Validate() error {
	return VolumeUnit(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this VolumeUnitDto) MarshalJSON() ([]byte, error) {
	type alias VolumeUnitDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// VolumeUnitDto. The receiver is unchanged on error or JSON null.
func (this *VolumeUnitDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias VolumeUnitDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := VolumeUnitDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated VolumeUnit for this VolumeUnitDto.
func (this VolumeUnitDto) ToModel() (VolumeUnit, error) {
	unit := VolumeUnit(this)

	if err := unit.Validate(); err != nil {
		return VolumeUnit{}, err
	}

	return unit, nil
}

// ToDto returns the VolumeUnitDto for this VolumeUnit.
func (this VolumeUnit) ToDto() VolumeUnitDto {
	return VolumeUnitDto(this)
}

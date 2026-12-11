package person

// Source of truth: canonical-entities/docs/person/body-measurement.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// BodyMeasurementDto is the data transfer object for BodyMeasurement. Every
// length field holds a LengthDto, whose Unit is the LengthUnit's ID, and
// Weight holds a MassDto, whose Unit is the MassUnit's ID.
type BodyMeasurementDto struct {
	Height           optioner.Option[length.LengthDto] `json:"height,omitzero"`
	Weight           optioner.Option[mass.MassDto]     `json:"weight,omitzero"`
	NeckGirth        optioner.Option[length.LengthDto] `json:"neck-girth,omitzero"`
	ShoulderWidth    optioner.Option[length.LengthDto] `json:"shoulder-width,omitzero"`
	ChestGirth       optioner.Option[length.LengthDto] `json:"chest-girth,omitzero"`
	UnderBustGirth   optioner.Option[length.LengthDto] `json:"under-bust-girth,omitzero"`
	WaistGirth       optioner.Option[length.LengthDto] `json:"waist-girth,omitzero"`
	HipGirth         optioner.Option[length.LengthDto] `json:"hip-girth,omitzero"`
	ArmLength        optioner.Option[length.LengthDto] `json:"arm-length,omitzero"`
	UpperArmGirth    optioner.Option[length.LengthDto] `json:"upper-arm-girth,omitzero"`
	WristGirth       optioner.Option[length.LengthDto] `json:"wrist-girth,omitzero"`
	InsideLegLength  optioner.Option[length.LengthDto] `json:"inside-leg-length,omitzero"`
	OutsideLegLength optioner.Option[length.LengthDto] `json:"outside-leg-length,omitzero"`
	ThighGirth       optioner.Option[length.LengthDto] `json:"thigh-girth,omitzero"`
	HeadGirth        optioner.Option[length.LengthDto] `json:"head-girth,omitzero"`
	FootLength       optioner.Option[length.LengthDto] `json:"foot-length,omitzero"`
	HandGirth        optioner.Option[length.LengthDto] `json:"hand-girth,omitzero"`
}

// Validate applies the BodyMeasurement rules, with each present measurement
// checked as a DTO and required to be greater than 0.
func (this BodyMeasurementDto) Validate() error {
	var errs []error

	if this.Height.Defined() {
		if err := lengthDtoPositive(this.Height.Get()); err != nil {
			errs = append(errs, errHeightFn("%w", err))
		}
	}

	if this.Weight.Defined() {
		if err := massDtoPositive(this.Weight.Get()); err != nil {
			errs = append(errs, errWeightFn("%w", err))
		}
	}

	if this.NeckGirth.Defined() {
		if err := lengthDtoPositive(this.NeckGirth.Get()); err != nil {
			errs = append(errs, errNeckGirthFn("%w", err))
		}
	}

	if this.ShoulderWidth.Defined() {
		if err := lengthDtoPositive(this.ShoulderWidth.Get()); err != nil {
			errs = append(errs, errShoulderWidthFn("%w", err))
		}
	}

	if this.ChestGirth.Defined() {
		if err := lengthDtoPositive(this.ChestGirth.Get()); err != nil {
			errs = append(errs, errChestGirthFn("%w", err))
		}
	}

	if this.UnderBustGirth.Defined() {
		if err := lengthDtoPositive(this.UnderBustGirth.Get()); err != nil {
			errs = append(errs, errUnderBustGirthFn("%w", err))
		}
	}

	if this.WaistGirth.Defined() {
		if err := lengthDtoPositive(this.WaistGirth.Get()); err != nil {
			errs = append(errs, errWaistGirthFn("%w", err))
		}
	}

	if this.HipGirth.Defined() {
		if err := lengthDtoPositive(this.HipGirth.Get()); err != nil {
			errs = append(errs, errHipGirthFn("%w", err))
		}
	}

	if this.ArmLength.Defined() {
		if err := lengthDtoPositive(this.ArmLength.Get()); err != nil {
			errs = append(errs, errArmLengthFn("%w", err))
		}
	}

	if this.UpperArmGirth.Defined() {
		if err := lengthDtoPositive(this.UpperArmGirth.Get()); err != nil {
			errs = append(errs, errUpperArmGirthFn("%w", err))
		}
	}

	if this.WristGirth.Defined() {
		if err := lengthDtoPositive(this.WristGirth.Get()); err != nil {
			errs = append(errs, errWristGirthFn("%w", err))
		}
	}

	if this.InsideLegLength.Defined() {
		if err := lengthDtoPositive(this.InsideLegLength.Get()); err != nil {
			errs = append(errs, errInsideLegLengthFn("%w", err))
		}
	}

	if this.OutsideLegLength.Defined() {
		if err := lengthDtoPositive(this.OutsideLegLength.Get()); err != nil {
			errs = append(errs, errOutsideLegLengthFn("%w", err))
		}
	}

	if this.ThighGirth.Defined() {
		if err := lengthDtoPositive(this.ThighGirth.Get()); err != nil {
			errs = append(errs, errThighGirthFn("%w", err))
		}
	}

	if this.HeadGirth.Defined() {
		if err := lengthDtoPositive(this.HeadGirth.Get()); err != nil {
			errs = append(errs, errHeadGirthFn("%w", err))
		}
	}

	if this.FootLength.Defined() {
		if err := lengthDtoPositive(this.FootLength.Get()); err != nil {
			errs = append(errs, errFootLengthFn("%w", err))
		}
	}

	if this.HandGirth.Defined() {
		if err := lengthDtoPositive(this.HandGirth.Get()); err != nil {
			errs = append(errs, errHandGirthFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this BodyMeasurementDto) MarshalJSON() ([]byte, error) {
	type alias BodyMeasurementDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// BodyMeasurementDto. The receiver is unchanged on error or JSON null.
func (this *BodyMeasurementDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias BodyMeasurementDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := BodyMeasurementDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves each present measurement's unit and returns the validated
// BodyMeasurement. Length fields share the length-unit resolver and Weight uses
// the mass-unit resolver.
func (this BodyMeasurementDto) ToModel(
	lengthUnits resolve.Resolver[id.ID, length.LengthUnit],
	massUnits resolve.Resolver[id.ID, mass.MassUnit],
) (BodyMeasurement, error) {
	var measurement BodyMeasurement
	var errs []error

	resolveLength := func(dto optioner.Option[length.LengthDto], field string) optioner.Option[length.Length] {
		if dto.Empty() {
			return optioner.None[length.Length]()
		}

		value, err := dto.Get().ToModel(lengthUnits)

		if err != nil {
			errs = append(errs, fieldError(field, err))
			return optioner.None[length.Length]()
		}

		return optioner.Some(value)
	}

	measurement.Height = resolveLength(this.Height, "height")
	measurement.NeckGirth = resolveLength(this.NeckGirth, "neck-girth")
	measurement.ShoulderWidth = resolveLength(this.ShoulderWidth, "shoulder-width")
	measurement.ChestGirth = resolveLength(this.ChestGirth, "chest-girth")
	measurement.UnderBustGirth = resolveLength(this.UnderBustGirth, "under-bust-girth")
	measurement.WaistGirth = resolveLength(this.WaistGirth, "waist-girth")
	measurement.HipGirth = resolveLength(this.HipGirth, "hip-girth")
	measurement.ArmLength = resolveLength(this.ArmLength, "arm-length")
	measurement.UpperArmGirth = resolveLength(this.UpperArmGirth, "upper-arm-girth")
	measurement.WristGirth = resolveLength(this.WristGirth, "wrist-girth")
	measurement.InsideLegLength = resolveLength(this.InsideLegLength, "inside-leg-length")
	measurement.OutsideLegLength = resolveLength(this.OutsideLegLength, "outside-leg-length")
	measurement.ThighGirth = resolveLength(this.ThighGirth, "thigh-girth")
	measurement.HeadGirth = resolveLength(this.HeadGirth, "head-girth")
	measurement.FootLength = resolveLength(this.FootLength, "foot-length")
	measurement.HandGirth = resolveLength(this.HandGirth, "hand-girth")

	if this.Weight.Defined() {
		weight, err := this.Weight.Get().ToModel(massUnits)

		if err != nil {
			errs = append(errs, fieldError("weight", err))
		} else {
			measurement.Weight = optioner.Some(weight)
		}
	} else {
		measurement.Weight = optioner.None[mass.Mass]()
	}

	if err := errorer.Join(errs...); err != nil {
		return BodyMeasurement{}, err
	}

	if err := measurement.Validate(); err != nil {
		return BodyMeasurement{}, err
	}

	return measurement, nil
}

// ToDto returns the BodyMeasurementDto for this BodyMeasurement.
func (this BodyMeasurement) ToDto() BodyMeasurementDto {
	lengthDto := func(value optioner.Option[length.Length]) optioner.Option[length.LengthDto] {
		return optioner.Map(value, func(l length.Length) length.LengthDto { return l.ToDto() })
	}

	return BodyMeasurementDto{
		Height:           lengthDto(this.Height),
		Weight:           optioner.Map(this.Weight, func(m mass.Mass) mass.MassDto { return m.ToDto() }),
		NeckGirth:        lengthDto(this.NeckGirth),
		ShoulderWidth:    lengthDto(this.ShoulderWidth),
		ChestGirth:       lengthDto(this.ChestGirth),
		UnderBustGirth:   lengthDto(this.UnderBustGirth),
		WaistGirth:       lengthDto(this.WaistGirth),
		HipGirth:         lengthDto(this.HipGirth),
		ArmLength:        lengthDto(this.ArmLength),
		UpperArmGirth:    lengthDto(this.UpperArmGirth),
		WristGirth:       lengthDto(this.WristGirth),
		InsideLegLength:  lengthDto(this.InsideLegLength),
		OutsideLegLength: lengthDto(this.OutsideLegLength),
		ThighGirth:       lengthDto(this.ThighGirth),
		HeadGirth:        lengthDto(this.HeadGirth),
		FootLength:       lengthDto(this.FootLength),
		HandGirth:        lengthDto(this.HandGirth),
	}
}

func lengthDtoPositive(dto length.LengthDto) error {
	if err := dto.Validate(); err != nil {
		return err
	}

	if dto.Amount <= 0 {
		return fmt.Errorf("amount must be > 0")
	}

	return nil
}

func massDtoPositive(dto mass.MassDto) error {
	if err := dto.Validate(); err != nil {
		return err
	}

	if dto.Amount <= 0 {
		return fmt.Errorf("amount must be > 0")
	}

	return nil
}

func fieldError(field string, err error) error {
	return fmt.Errorf("%s: %w", field, err)
}

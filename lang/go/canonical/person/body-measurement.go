package person

// Source of truth: canonical-entities/docs/person/body-measurement.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrInvalidBodyMeasurement is wrapped by every BodyMeasurement validation
	// error.
	ErrInvalidBodyMeasurement = errorer.New("invalid body measurement")

	ErrHeight           = errorer.New("height")
	ErrWeight           = errorer.New("weight")
	ErrNeckGirth        = errorer.New("neck-girth")
	ErrShoulderWidth    = errorer.New("shoulder-width")
	ErrChestGirth       = errorer.New("chest-girth")
	ErrUnderBustGirth   = errorer.New("under-bust-girth")
	ErrWaistGirth       = errorer.New("waist-girth")
	ErrHipGirth         = errorer.New("hip-girth")
	ErrArmLength        = errorer.New("arm-length")
	ErrUpperArmGirth    = errorer.New("upper-arm-girth")
	ErrWristGirth       = errorer.New("wrist-girth")
	ErrInsideLegLength  = errorer.New("inside-leg-length")
	ErrOutsideLegLength = errorer.New("outside-leg-length")
	ErrThighGirth       = errorer.New("thigh-girth")
	ErrHeadGirth        = errorer.New("head-girth")
	ErrFootLength       = errorer.New("foot-length")
	ErrHandGirth        = errorer.New("hand-girth")

	errHeightFn           = errorer.Func(ErrInvalidBodyMeasurement, ErrHeight)
	errWeightFn           = errorer.Func(ErrInvalidBodyMeasurement, ErrWeight)
	errNeckGirthFn        = errorer.Func(ErrInvalidBodyMeasurement, ErrNeckGirth)
	errShoulderWidthFn    = errorer.Func(ErrInvalidBodyMeasurement, ErrShoulderWidth)
	errChestGirthFn       = errorer.Func(ErrInvalidBodyMeasurement, ErrChestGirth)
	errUnderBustGirthFn   = errorer.Func(ErrInvalidBodyMeasurement, ErrUnderBustGirth)
	errWaistGirthFn       = errorer.Func(ErrInvalidBodyMeasurement, ErrWaistGirth)
	errHipGirthFn         = errorer.Func(ErrInvalidBodyMeasurement, ErrHipGirth)
	errArmLengthFn        = errorer.Func(ErrInvalidBodyMeasurement, ErrArmLength)
	errUpperArmGirthFn    = errorer.Func(ErrInvalidBodyMeasurement, ErrUpperArmGirth)
	errWristGirthFn       = errorer.Func(ErrInvalidBodyMeasurement, ErrWristGirth)
	errInsideLegLengthFn  = errorer.Func(ErrInvalidBodyMeasurement, ErrInsideLegLength)
	errOutsideLegLengthFn = errorer.Func(ErrInvalidBodyMeasurement, ErrOutsideLegLength)
	errThighGirthFn       = errorer.Func(ErrInvalidBodyMeasurement, ErrThighGirth)
	errHeadGirthFn        = errorer.Func(ErrInvalidBodyMeasurement, ErrHeadGirth)
	errFootLengthFn       = errorer.Func(ErrInvalidBodyMeasurement, ErrFootLength)
	errHandGirthFn        = errorer.Func(ErrInvalidBodyMeasurement, ErrHandGirth)
)

// BodyMeasurement is a person's body measurements, such as height, weight,
// waist girth and inside leg length. The girths and lengths are each a
// Length defined by ISO 8559-1, used for fitting clothing. Height, Weight and
// the other measurements hold the most recent known values; they aren't a
// history.
type BodyMeasurement struct {
	Height           optioner.Option[length.Length] `json:"height,omitzero"`
	Weight           optioner.Option[mass.Mass]     `json:"weight,omitzero"`
	NeckGirth        optioner.Option[length.Length] `json:"neck-girth,omitzero"`
	ShoulderWidth    optioner.Option[length.Length] `json:"shoulder-width,omitzero"`
	ChestGirth       optioner.Option[length.Length] `json:"chest-girth,omitzero"`
	UnderBustGirth   optioner.Option[length.Length] `json:"under-bust-girth,omitzero"`
	WaistGirth       optioner.Option[length.Length] `json:"waist-girth,omitzero"`
	HipGirth         optioner.Option[length.Length] `json:"hip-girth,omitzero"`
	ArmLength        optioner.Option[length.Length] `json:"arm-length,omitzero"`
	UpperArmGirth    optioner.Option[length.Length] `json:"upper-arm-girth,omitzero"`
	WristGirth       optioner.Option[length.Length] `json:"wrist-girth,omitzero"`
	InsideLegLength  optioner.Option[length.Length] `json:"inside-leg-length,omitzero"`
	OutsideLegLength optioner.Option[length.Length] `json:"outside-leg-length,omitzero"`
	ThighGirth       optioner.Option[length.Length] `json:"thigh-girth,omitzero"`
	HeadGirth        optioner.Option[length.Length] `json:"head-girth,omitzero"`
	FootLength       optioner.Option[length.Length] `json:"foot-length,omitzero"`
	HandGirth        optioner.Option[length.Length] `json:"hand-girth,omitzero"`
}

// Validate checks every present measurement and returns all failures joined
// together. Each failure wraps ErrInvalidBodyMeasurement and the field's
// sentinel. Every present amount must be greater than 0.
func (this BodyMeasurement) Validate() error {
	var errs []error

	if this.Height.Defined() {
		if err := this.Height.Get().Validate(); err != nil {
			errs = append(errs, errHeightFn("%w", err))
		} else if this.Height.Get().Amount <= 0 {
			errs = append(errs, errHeightFn("amount must be > 0"))
		}
	}

	if this.Weight.Defined() {
		if err := this.Weight.Get().Validate(); err != nil {
			errs = append(errs, errWeightFn("%w", err))
		} else if this.Weight.Get().Amount <= 0 {
			errs = append(errs, errWeightFn("amount must be > 0"))
		}
	}

	if this.NeckGirth.Defined() {
		if err := this.NeckGirth.Get().Validate(); err != nil {
			errs = append(errs, errNeckGirthFn("%w", err))
		} else if this.NeckGirth.Get().Amount <= 0 {
			errs = append(errs, errNeckGirthFn("amount must be > 0"))
		}
	}

	if this.ShoulderWidth.Defined() {
		if err := this.ShoulderWidth.Get().Validate(); err != nil {
			errs = append(errs, errShoulderWidthFn("%w", err))
		} else if this.ShoulderWidth.Get().Amount <= 0 {
			errs = append(errs, errShoulderWidthFn("amount must be > 0"))
		}
	}

	if this.ChestGirth.Defined() {
		if err := this.ChestGirth.Get().Validate(); err != nil {
			errs = append(errs, errChestGirthFn("%w", err))
		} else if this.ChestGirth.Get().Amount <= 0 {
			errs = append(errs, errChestGirthFn("amount must be > 0"))
		}
	}

	if this.UnderBustGirth.Defined() {
		if err := this.UnderBustGirth.Get().Validate(); err != nil {
			errs = append(errs, errUnderBustGirthFn("%w", err))
		} else if this.UnderBustGirth.Get().Amount <= 0 {
			errs = append(errs, errUnderBustGirthFn("amount must be > 0"))
		}
	}

	if this.WaistGirth.Defined() {
		if err := this.WaistGirth.Get().Validate(); err != nil {
			errs = append(errs, errWaistGirthFn("%w", err))
		} else if this.WaistGirth.Get().Amount <= 0 {
			errs = append(errs, errWaistGirthFn("amount must be > 0"))
		}
	}

	if this.HipGirth.Defined() {
		if err := this.HipGirth.Get().Validate(); err != nil {
			errs = append(errs, errHipGirthFn("%w", err))
		} else if this.HipGirth.Get().Amount <= 0 {
			errs = append(errs, errHipGirthFn("amount must be > 0"))
		}
	}

	if this.ArmLength.Defined() {
		if err := this.ArmLength.Get().Validate(); err != nil {
			errs = append(errs, errArmLengthFn("%w", err))
		} else if this.ArmLength.Get().Amount <= 0 {
			errs = append(errs, errArmLengthFn("amount must be > 0"))
		}
	}

	if this.UpperArmGirth.Defined() {
		if err := this.UpperArmGirth.Get().Validate(); err != nil {
			errs = append(errs, errUpperArmGirthFn("%w", err))
		} else if this.UpperArmGirth.Get().Amount <= 0 {
			errs = append(errs, errUpperArmGirthFn("amount must be > 0"))
		}
	}

	if this.WristGirth.Defined() {
		if err := this.WristGirth.Get().Validate(); err != nil {
			errs = append(errs, errWristGirthFn("%w", err))
		} else if this.WristGirth.Get().Amount <= 0 {
			errs = append(errs, errWristGirthFn("amount must be > 0"))
		}
	}

	if this.InsideLegLength.Defined() {
		if err := this.InsideLegLength.Get().Validate(); err != nil {
			errs = append(errs, errInsideLegLengthFn("%w", err))
		} else if this.InsideLegLength.Get().Amount <= 0 {
			errs = append(errs, errInsideLegLengthFn("amount must be > 0"))
		}
	}

	if this.OutsideLegLength.Defined() {
		if err := this.OutsideLegLength.Get().Validate(); err != nil {
			errs = append(errs, errOutsideLegLengthFn("%w", err))
		} else if this.OutsideLegLength.Get().Amount <= 0 {
			errs = append(errs, errOutsideLegLengthFn("amount must be > 0"))
		}
	}

	if this.ThighGirth.Defined() {
		if err := this.ThighGirth.Get().Validate(); err != nil {
			errs = append(errs, errThighGirthFn("%w", err))
		} else if this.ThighGirth.Get().Amount <= 0 {
			errs = append(errs, errThighGirthFn("amount must be > 0"))
		}
	}

	if this.HeadGirth.Defined() {
		if err := this.HeadGirth.Get().Validate(); err != nil {
			errs = append(errs, errHeadGirthFn("%w", err))
		} else if this.HeadGirth.Get().Amount <= 0 {
			errs = append(errs, errHeadGirthFn("amount must be > 0"))
		}
	}

	if this.FootLength.Defined() {
		if err := this.FootLength.Get().Validate(); err != nil {
			errs = append(errs, errFootLengthFn("%w", err))
		} else if this.FootLength.Get().Amount <= 0 {
			errs = append(errs, errFootLengthFn("amount must be > 0"))
		}
	}

	if this.HandGirth.Defined() {
		if err := this.HandGirth.Get().Validate(); err != nil {
			errs = append(errs, errHandGirthFn("%w", err))
		} else if this.HandGirth.Get().Amount <= 0 {
			errs = append(errs, errHandGirthFn("amount must be > 0"))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this BodyMeasurement) MarshalJSON() ([]byte, error) {
	type alias BodyMeasurement
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// BodyMeasurement. The receiver is unchanged on error or JSON null.
func (this *BodyMeasurement) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias BodyMeasurement
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	measurement := BodyMeasurement(decoded)

	if err := measurement.Validate(); err != nil {
		return err
	}

	*this = measurement
	return nil
}

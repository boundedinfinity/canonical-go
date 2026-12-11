package uk_weights_and_measures_act_1985

// Source of truth: canonical-entities/docs/specifications/uk/uk-weights-and-measures-act-1985.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// UKWeightsAndMeasuresAct1985Dto is the data transfer object for
// UKWeightsAndMeasuresAct1985. UKWeightsAndMeasuresAct1985 holds no other
// Entities, so the DTO has the same fields.
type UKWeightsAndMeasuresAct1985Dto struct {
	Id         id.ID                     `json:"id"`
	Name       string                    `json:"name"`
	Aliases    optioner.Option[[]string] `json:"aliases,omitzero"`
	Definition string                    `json:"definition"`
	Quantity   string                    `json:"quantity"`
	Part       string                    `json:"part"`
	SIValue    optioner.Option[float64]  `json:"si-value,omitzero"`
	SIRatio    optioner.Option[string]   `json:"si-ratio,omitzero"`
}

// Validate applies the UKWeightsAndMeasuresAct1985 rules; see
// UKWeightsAndMeasuresAct1985.Validate.
func (this UKWeightsAndMeasuresAct1985Dto) Validate() error {
	return UKWeightsAndMeasuresAct1985(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this UKWeightsAndMeasuresAct1985Dto) MarshalJSON() ([]byte, error) {
	return json.Marshal(UKWeightsAndMeasuresAct1985(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// UKWeightsAndMeasuresAct1985Dto. The receiver is unchanged on error or JSON
// null.
func (this *UKWeightsAndMeasuresAct1985Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var unit UKWeightsAndMeasuresAct1985
	if err := json.Unmarshal(data, &unit); err != nil {
		return err
	}

	*this = UKWeightsAndMeasuresAct1985Dto(unit)
	return nil
}

// ToModel returns the validated UKWeightsAndMeasuresAct1985 for this
// UKWeightsAndMeasuresAct1985Dto.
func (this UKWeightsAndMeasuresAct1985Dto) ToModel() (UKWeightsAndMeasuresAct1985, error) {
	unit := UKWeightsAndMeasuresAct1985(this)

	if err := unit.Validate(); err != nil {
		return UKWeightsAndMeasuresAct1985{}, err
	}

	return unit, nil
}

// ToDto returns the UKWeightsAndMeasuresAct1985Dto for this
// UKWeightsAndMeasuresAct1985.
func (this UKWeightsAndMeasuresAct1985) ToDto() UKWeightsAndMeasuresAct1985Dto {
	return UKWeightsAndMeasuresAct1985Dto(this)
}

package omb_spd_15

// Source of truth: canonical-entities/docs/specifications/omb/omb-spd-15.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// OMBSPD15Dto is the data transfer object for OMBSPD15. An OMBSPD15 refers to
// no other entity, so the DTO has the same fields, and its Validate reuses the
// model's.
type OMBSPD15Dto struct {
	Id         id.ID  `json:"id"`
	Name       string `json:"name"`
	Definition string `json:"definition"`
}

// Validate applies the OMBSPD15 rules.
func (this OMBSPD15Dto) Validate() error {
	return OMBSPD15(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this OMBSPD15Dto) MarshalJSON() ([]byte, error) {
	type alias OMBSPD15Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// OMBSPD15Dto. The receiver is unchanged on error or JSON null.
func (this *OMBSPD15Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias OMBSPD15Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := OMBSPD15Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated OMBSPD15 for this OMBSPD15Dto.
func (this OMBSPD15Dto) ToModel() (OMBSPD15, error) {
	category := OMBSPD15(this)

	if err := category.Validate(); err != nil {
		return OMBSPD15{}, err
	}

	return category, nil
}

// ToDto returns the OMBSPD15Dto for this OMBSPD15.
func (this OMBSPD15) ToDto() OMBSPD15Dto {
	return OMBSPD15Dto(this)
}

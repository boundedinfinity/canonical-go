package ons_ethnic_group_2021

// Source of truth: canonical-entities/docs/specifications/uk/ons-ethnic-group-2021.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// ONSEthnicGroup2021Dto is the data transfer object for ONSEthnicGroup2021.
// An ONSEthnicGroup2021 refers to no other entity, so the DTO has the same
// fields, and its Validate reuses the model's.
type ONSEthnicGroup2021Dto struct {
	Id        id.ID  `json:"id"`
	Code      int    `json:"code"`
	Name      string `json:"name"`
	GroupCode int    `json:"group-code"`
	GroupName string `json:"group-name"`
}

// Validate applies the ONSEthnicGroup2021 rules.
func (this ONSEthnicGroup2021Dto) Validate() error {
	return ONSEthnicGroup2021(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ONSEthnicGroup2021Dto) MarshalJSON() ([]byte, error) {
	type alias ONSEthnicGroup2021Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ONSEthnicGroup2021Dto. The receiver is unchanged on error or JSON null.
func (this *ONSEthnicGroup2021Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ONSEthnicGroup2021Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ONSEthnicGroup2021Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ONSEthnicGroup2021 for this DTO.
func (this ONSEthnicGroup2021Dto) ToModel() (ONSEthnicGroup2021, error) {
	group := ONSEthnicGroup2021(this)

	if err := group.Validate(); err != nil {
		return ONSEthnicGroup2021{}, err
	}

	return group, nil
}

// ToDto returns the ONSEthnicGroup2021Dto for this ONSEthnicGroup2021.
func (this ONSEthnicGroup2021) ToDto() ONSEthnicGroup2021Dto {
	return ONSEthnicGroup2021Dto(this)
}

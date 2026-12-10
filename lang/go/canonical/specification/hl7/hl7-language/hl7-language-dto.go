package hl7language

// Source of truth: canonical-entities/docs/specifications/hl7/hl7-language.md,
// canonical-entities/docs/global-notes/dto.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// HL7LanguageDto is the data transfer object for HL7Language. The model refers
// to no other entity, so the DTO has the same fields and its Validate reuses
// the model's.
type HL7LanguageDto struct {
	Id   id.ID  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Validate applies the HL7Language rules.
func (this HL7LanguageDto) Validate() error {
	return HL7Language(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HL7LanguageDto) MarshalJSON() ([]byte, error) {
	type alias HL7LanguageDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HL7LanguageDto. The code is lowercased before it is validated. The receiver
// is unchanged on error or JSON null.
func (this *HL7LanguageDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HL7LanguageDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := HL7LanguageDto(decoded)
	dto.Code = strings.ToLower(dto.Code)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated HL7Language for this HL7LanguageDto.
func (this HL7LanguageDto) ToModel() (HL7Language, error) {
	language := HL7Language(this)

	if err := language.Validate(); err != nil {
		return HL7Language{}, err
	}

	return language, nil
}

// ToDto returns the HL7LanguageDto for this HL7Language.
func (this HL7Language) ToDto() HL7LanguageDto {
	return HL7LanguageDto(this)
}

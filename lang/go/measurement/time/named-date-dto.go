package time

// Source of truth: domain-model/measurement/time/named-date.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// NamedDateDto is the data transfer object for NamedDate. NamedDate holds no
// other Entities, so NamedDateDto has the same fields.
type NamedDateDto struct {
	Id           id.ID                   `json:"id"`
	Name         string                  `json:"name"`
	Abbreviation optioner.Option[string] `json:"abbreviation,omitzero"`
	Date         Date                    `json:"date"`
}

// Validate applies the NamedDate rules; see NamedDate.Validate.
func (this NamedDateDto) Validate() error {
	return NamedDate(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this NamedDateDto) MarshalJSON() ([]byte, error) {
	type alias NamedDateDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NamedDateDto. A JSON null leaves the NamedDateDto unchanged.
func (this *NamedDateDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NamedDateDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := NamedDateDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated NamedDate for this NamedDateDto.
func (this NamedDateDto) ToModel() (NamedDate, error) {
	namedDate := NamedDate(this)

	if err := namedDate.Validate(); err != nil {
		return NamedDate{}, err
	}

	return namedDate, nil
}

// ToDto returns the NamedDateDto for this NamedDate.
func (this NamedDate) ToDto() NamedDateDto {
	return NamedDateDto(this)
}

package name

// Source of truth: canonical-entities/docs/person/name/name-formatter.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// NameFormatterDto is the data transfer object for NameFormatter.
// NameFormatter holds no other entities, so NameFormatterDto has the same
// fields.
type NameFormatterDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Pattern     string                                   `json:"pattern"`
}

// Validate applies the NameFormatter rules; see NameFormatter.Validate.
func (this NameFormatterDto) Validate() error {
	return NameFormatter(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this NameFormatterDto) MarshalJSON() ([]byte, error) {
	type alias NameFormatterDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NameFormatterDto. A JSON null leaves the NameFormatterDto unchanged.
func (this *NameFormatterDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameFormatterDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := NameFormatterDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated NameFormatter for this NameFormatterDto.
func (this NameFormatterDto) ToModel() (NameFormatter, error) {
	formatter := NameFormatter(this)

	if err := formatter.Validate(); err != nil {
		return NameFormatter{}, err
	}

	return formatter, nil
}

// ToDto returns the NameFormatterDto for this NameFormatter.
func (this NameFormatter) ToDto() NameFormatterDto {
	return NameFormatterDto(this)
}

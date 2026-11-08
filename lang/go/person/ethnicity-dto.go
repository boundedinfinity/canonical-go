package person

// Source of truth: domain-model/person/ethnicity.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// EthnicityDto is the data transfer object for Ethnicity. Ethnicity holds no
// other Entities, so EthnicityDto has the same fields.
type EthnicityDto struct {
	Id   id.ID  `json:"id"`
	Name string `json:"name"`
}

// Validate applies the Ethnicity rules; see Ethnicity.Validate.
func (this EthnicityDto) Validate() error {
	return Ethnicity(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this EthnicityDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(Ethnicity(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// EthnicityDto, with the same rules as Ethnicity.UnmarshalJSON.
// A JSON null leaves the EthnicityDto unchanged.
func (this *EthnicityDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var ethnicity Ethnicity

	if err := json.Unmarshal(data, &ethnicity); err != nil {
		return err
	}

	*this = EthnicityDto(ethnicity)
	return nil
}

// ToModel returns the validated Ethnicity for this EthnicityDto.
func (this EthnicityDto) ToModel() (Ethnicity, error) {
	ethnicity := Ethnicity(this)

	if err := ethnicity.Validate(); err != nil {
		return Ethnicity{}, err
	}

	return ethnicity, nil
}

// ToDto returns the EthnicityDto for this Ethnicity.
func (this Ethnicity) ToDto() EthnicityDto {
	return EthnicityDto(this)
}

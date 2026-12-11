package country_code

// Source of truth: canonical-entities/docs/specifications/commonwealth-sport/country-code.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// CountryCodeDto is the data transfer object for CountryCode. A CountryCode
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's.
type CountryCodeDto struct {
	Id   id.ID  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Validate applies the CountryCode rules.
func (this CountryCodeDto) Validate() error {
	return CountryCode(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this CountryCodeDto) MarshalJSON() ([]byte, error) {
	type alias CountryCodeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CountryCodeDto. The receiver is unchanged on error or JSON null.
func (this *CountryCodeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CountryCodeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CountryCodeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated CountryCode for this CountryCodeDto.
func (this CountryCodeDto) ToModel() (CountryCode, error) {
	code := CountryCode(this)

	if err := code.Validate(); err != nil {
		return CountryCode{}, err
	}

	return code, nil
}

// ToDto returns the CountryCodeDto for this CountryCode.
func (this CountryCode) ToDto() CountryCodeDto {
	return CountryCodeDto(this)
}

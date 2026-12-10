package insurance

// Source of truth: canonical-entities/docs/insurance/insurance.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// InsuranceDto is the data transfer object for Insurance. Period is a
// DateRange, which holds no entity references, so it is copied as-is.
type InsuranceDto struct {
	Id           id.ID                           `json:"id"`
	Provider     string                          `json:"provider"`
	PolicyNumber string                          `json:"policy-number"`
	Period       optioner.Option[time.DateRange] `json:"period,omitzero"`
}

// Validate applies the Insurance rules.
func (this InsuranceDto) Validate() error {
	return Insurance(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this InsuranceDto) MarshalJSON() ([]byte, error) {
	type alias InsuranceDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// InsuranceDto.
func (this *InsuranceDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias InsuranceDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := InsuranceDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated Insurance for this InsuranceDto.
func (this InsuranceDto) ToModel() (Insurance, error) {
	insurance := Insurance(this)

	if err := insurance.Validate(); err != nil {
		return Insurance{}, err
	}

	return insurance, nil
}

// ToDto returns the InsuranceDto for this Insurance.
func (this Insurance) ToDto() InsuranceDto {
	return InsuranceDto(this)
}

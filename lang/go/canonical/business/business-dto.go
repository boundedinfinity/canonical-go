package business

// Source of truth: canonical-entities/docs/business/business.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// BusinessDto is the data transfer object for Business. Business refers to no
// other entity, so the DTO has the same fields and reuses the model's Validate.
type BusinessDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the Business rules.
func (this BusinessDto) Validate() error {
	return Business(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this BusinessDto) MarshalJSON() ([]byte, error) {
	type alias BusinessDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// BusinessDto.
func (this *BusinessDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias BusinessDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := BusinessDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated Business for this BusinessDto.
func (this BusinessDto) ToModel() (Business, error) {
	business := Business(this)

	if err := business.Validate(); err != nil {
		return Business{}, err
	}

	return business, nil
}

// ToDto returns the BusinessDto for this Business.
func (this Business) ToDto() BusinessDto {
	return BusinessDto(this)
}

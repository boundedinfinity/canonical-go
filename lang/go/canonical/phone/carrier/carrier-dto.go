package carrier

// Source of truth: canonical-entities/docs/phone/carrier/carrier.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CarrierDto is the data transfer object for Carrier. A Carrier references no
// other entity, so the DTO has the same fields and its Validate reuses the
// model's.
type CarrierDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the Carrier rules.
func (this CarrierDto) Validate() error {
	return Carrier(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this CarrierDto) MarshalJSON() ([]byte, error) {
	type alias CarrierDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CarrierDto. The receiver is unchanged on error or JSON null.
func (this *CarrierDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CarrierDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CarrierDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated Carrier for this CarrierDto.
func (this CarrierDto) ToModel() (Carrier, error) {
	carrier := Carrier(this)

	if err := carrier.Validate(); err != nil {
		return Carrier{}, err
	}

	return carrier, nil
}

// ToDto returns the CarrierDto for this Carrier.
func (this Carrier) ToDto() CarrierDto {
	return CarrierDto(this)
}

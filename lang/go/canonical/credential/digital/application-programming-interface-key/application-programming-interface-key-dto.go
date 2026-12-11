package application_programming_interface_key

// Source of truth: canonical-entities/docs/credential/digital/application-programming-interface-key.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ApplicationProgrammingInterfaceKeyDto is the data transfer object for
// ApplicationProgrammingInterfaceKey. It refers to no other model, so every
// field is copied as-is.
type ApplicationProgrammingInterfaceKeyDto struct {
	Id          id.ID                                    `json:"id"`
	Key         string                                   `json:"key"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the model's rules.
func (this ApplicationProgrammingInterfaceKeyDto) Validate() error {
	value, err := this.ToModel()

	if err != nil {
		return err
	}

	return value.Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ApplicationProgrammingInterfaceKeyDto) MarshalJSON() ([]byte, error) {
	type alias ApplicationProgrammingInterfaceKeyDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *ApplicationProgrammingInterfaceKeyDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ApplicationProgrammingInterfaceKeyDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := ApplicationProgrammingInterfaceKeyDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the model to its DTO.
func (this ApplicationProgrammingInterfaceKey) ToDto() ApplicationProgrammingInterfaceKeyDto {
	return ApplicationProgrammingInterfaceKeyDto{
		Id:          this.Id,
		Key:         this.Key,
		URL:         this.URL,
		Description: this.Description,
	}
}

// ToModel returns the model. It refers to nothing, so it takes no resolvers.
func (this ApplicationProgrammingInterfaceKeyDto) ToModel() (ApplicationProgrammingInterfaceKey, error) {
	return ApplicationProgrammingInterfaceKey{
		Id:          this.Id,
		Key:         this.Key,
		URL:         this.URL,
		Description: this.Description,
	}, nil
}

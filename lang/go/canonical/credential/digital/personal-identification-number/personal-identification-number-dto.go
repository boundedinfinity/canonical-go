package personal_identification_number

// Source of truth: canonical-entities/docs/credential/digital/personal-identification-number.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PersonalIdentificationNumberDto is the data transfer object for
// PersonalIdentificationNumber. It refers to no other model, so every field is
// copied as-is.
type PersonalIdentificationNumberDto struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the PersonalIdentificationNumber rules.
func (this PersonalIdentificationNumberDto) Validate() error {
	value, err := this.ToModel()

	if err != nil {
		return err
	}

	return value.Validate()
}

// MarshalJSON implements json.Marshaler.
func (this PersonalIdentificationNumberDto) MarshalJSON() ([]byte, error) {
	type alias PersonalIdentificationNumberDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO. The
// receiver is unchanged on error or JSON null.
func (this *PersonalIdentificationNumberDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PersonalIdentificationNumberDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PersonalIdentificationNumberDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the PersonalIdentificationNumber to its DTO.
func (this PersonalIdentificationNumber) ToDto() PersonalIdentificationNumberDto {
	return PersonalIdentificationNumberDto{
		Id:          this.Id,
		Code:        this.Code,
		Description: this.Description,
	}
}

// ToModel returns the PersonalIdentificationNumber. It refers to nothing, so it
// takes no resolvers.
func (this PersonalIdentificationNumberDto) ToModel() (PersonalIdentificationNumber, error) {
	return PersonalIdentificationNumber{
		Id:          this.Id,
		Code:        this.Code,
		Description: this.Description,
	}, nil
}

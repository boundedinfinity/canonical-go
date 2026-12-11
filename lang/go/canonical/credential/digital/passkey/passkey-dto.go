package passkey

// Source of truth: canonical-entities/docs/credential/digital/passkey.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PasskeyDto is the data transfer object for Passkey. It refers to no other
// model — URL is a value — so every field is copied as-is.
type PasskeyDto struct {
	Id           id.ID                                    `json:"id"`
	URL          url.URL                                  `json:"url"`
	Username     optioner.Option[string]                  `json:"username,omitzero"`
	CredentialId string                                   `json:"credential-id"`
	PrivateKey   string                                   `json:"private-key"`
	Description  optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the Passkey rules.
func (this PasskeyDto) Validate() error {
	value, err := this.ToModel()

	if err != nil {
		return err
	}

	return value.Validate()
}

// MarshalJSON implements json.Marshaler.
func (this PasskeyDto) MarshalJSON() ([]byte, error) {
	type alias PasskeyDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PasskeyDto. The receiver is unchanged on error or JSON null.
func (this *PasskeyDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PasskeyDto

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PasskeyDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the Passkey to its DTO.
func (this Passkey) ToDto() PasskeyDto {
	return PasskeyDto{
		Id:           this.Id,
		URL:          this.URL,
		Username:     this.Username,
		CredentialId: this.CredentialId,
		PrivateKey:   this.PrivateKey,
		Description:  this.Description,
	}
}

// ToModel returns the Passkey. It refers to nothing, so it takes no resolvers.
func (this PasskeyDto) ToModel() (Passkey, error) {
	return Passkey{
		Id:           this.Id,
		URL:          this.URL,
		Username:     this.Username,
		CredentialId: this.CredentialId,
		PrivateKey:   this.PrivateKey,
		Description:  this.Description,
	}, nil
}

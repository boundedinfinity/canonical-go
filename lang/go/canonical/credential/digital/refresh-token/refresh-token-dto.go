package refresh_token

// Source of truth: canonical-entities/docs/credential/digital/refresh-token.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// RefreshTokenDto is the data transfer object for RefreshToken. A RefreshToken
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's.
type RefreshTokenDto struct {
	Id          id.ID                                    `json:"id"`
	Value       string                                   `json:"value"`
	IssuedAt    optioner.Option[time.DateTime]           `json:"issued-at,omitzero"`
	ExpiresAt   optioner.Option[time.DateTime]           `json:"expires-at,omitzero"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the RefreshToken rules.
func (this RefreshTokenDto) Validate() error {
	return RefreshToken(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this RefreshTokenDto) MarshalJSON() ([]byte, error) {
	type alias RefreshTokenDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// RefreshTokenDto. The receiver is unchanged on error or JSON null.
func (this *RefreshTokenDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias RefreshTokenDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := RefreshTokenDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated RefreshToken for this RefreshTokenDto.
func (this RefreshTokenDto) ToModel() (RefreshToken, error) {
	value := RefreshToken(this)

	if err := value.Validate(); err != nil {
		return RefreshToken{}, err
	}

	return value, nil
}

// ToDto returns the RefreshTokenDto for this RefreshToken.
func (this RefreshToken) ToDto() RefreshTokenDto {
	return RefreshTokenDto(this)
}

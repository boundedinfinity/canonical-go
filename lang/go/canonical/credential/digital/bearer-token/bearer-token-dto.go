package bearer_token

// Source of truth: canonical-entities/docs/credential/digital/bearer-token.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// BearerTokenDto is the data transfer object for BearerToken. A BearerToken
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's.
type BearerTokenDto struct {
	Id          id.ID                                    `json:"id"`
	Value       string                                   `json:"value"`
	IssuedAt    optioner.Option[time.DateTime]           `json:"issued-at,omitzero"`
	ExpiresAt   optioner.Option[time.DateTime]           `json:"expires-at,omitzero"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the BearerToken rules.
func (this BearerTokenDto) Validate() error {
	return BearerToken(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this BearerTokenDto) MarshalJSON() ([]byte, error) {
	type alias BearerTokenDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// BearerTokenDto. The receiver is unchanged on error or JSON null.
func (this *BearerTokenDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias BearerTokenDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := BearerTokenDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated BearerToken for this BearerTokenDto.
func (this BearerTokenDto) ToModel() (BearerToken, error) {
	value := BearerToken(this)

	if err := value.Validate(); err != nil {
		return BearerToken{}, err
	}

	return value, nil
}

// ToDto returns the BearerTokenDto for this BearerToken.
func (this BearerToken) ToDto() BearerTokenDto {
	return BearerTokenDto(this)
}

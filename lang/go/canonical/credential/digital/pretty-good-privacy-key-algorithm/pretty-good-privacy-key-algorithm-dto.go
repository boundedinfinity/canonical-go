package pretty_good_privacy_key_algorithm

// Source of truth: canonical-entities/docs/credential/digital/pretty-good-privacy-key-algorithm.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PrettyGoodPrivacyKeyAlgorithmDto is the data transfer object for
// PrettyGoodPrivacyKeyAlgorithm. It refers to no other entity, so the DTO has
// the same fields and reuses the model's rules.
type PrettyGoodPrivacyKeyAlgorithmDto struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the PrettyGoodPrivacyKeyAlgorithm rules.
func (this PrettyGoodPrivacyKeyAlgorithmDto) Validate() error {
	return PrettyGoodPrivacyKeyAlgorithm(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this PrettyGoodPrivacyKeyAlgorithmDto) MarshalJSON() ([]byte, error) {
	type alias PrettyGoodPrivacyKeyAlgorithmDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO. The
// receiver is unchanged on error or JSON null.
func (this *PrettyGoodPrivacyKeyAlgorithmDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrettyGoodPrivacyKeyAlgorithmDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PrettyGoodPrivacyKeyAlgorithmDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated PrettyGoodPrivacyKeyAlgorithm for this DTO.
func (this PrettyGoodPrivacyKeyAlgorithmDto) ToModel() (PrettyGoodPrivacyKeyAlgorithm, error) {
	value := PrettyGoodPrivacyKeyAlgorithm(this)

	if err := value.Validate(); err != nil {
		return PrettyGoodPrivacyKeyAlgorithm{}, err
	}

	return value, nil
}

// ToDto returns the DTO for this PrettyGoodPrivacyKeyAlgorithm.
func (this PrettyGoodPrivacyKeyAlgorithm) ToDto() PrettyGoodPrivacyKeyAlgorithmDto {
	return PrettyGoodPrivacyKeyAlgorithmDto(this)
}

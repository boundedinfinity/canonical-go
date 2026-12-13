package secure_shell_key_algorithm

// Source of truth: canonical-entities/docs/credential/digital/secure-shell-key-algorithm.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SecureShellKeyAlgorithmDto is the data transfer object for
// SecureShellKeyAlgorithm. It refers to no other entity, so the DTO has the
// same fields and reuses the model's rules.
type SecureShellKeyAlgorithmDto struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the SecureShellKeyAlgorithm rules.
func (this SecureShellKeyAlgorithmDto) Validate() error {
	return SecureShellKeyAlgorithm(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this SecureShellKeyAlgorithmDto) MarshalJSON() ([]byte, error) {
	type alias SecureShellKeyAlgorithmDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO. The
// receiver is unchanged on error or JSON null.
func (this *SecureShellKeyAlgorithmDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SecureShellKeyAlgorithmDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := SecureShellKeyAlgorithmDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated SecureShellKeyAlgorithm for this DTO.
func (this SecureShellKeyAlgorithmDto) ToModel() (SecureShellKeyAlgorithm, error) {
	value := SecureShellKeyAlgorithm(this)

	if err := value.Validate(); err != nil {
		return SecureShellKeyAlgorithm{}, err
	}

	return value, nil
}

// ToDto returns the DTO for this SecureShellKeyAlgorithm.
func (this SecureShellKeyAlgorithm) ToDto() SecureShellKeyAlgorithmDto {
	return SecureShellKeyAlgorithmDto(this)
}

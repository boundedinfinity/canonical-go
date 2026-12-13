package secure_shell_key_pair

// Source of truth: canonical-entities/docs/credential/digital/secure-shell-key-pair.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"strings"

	sshalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SecureShellKeyPairDto is the data transfer object for SecureShellKeyPair.
// Algorithm holds the ID of the algorithm record instead of the record.
type SecureShellKeyPairDto struct {
	Id          id.ID                                    `json:"id"`
	Algorithm   id.ID                                    `json:"algorithm"`
	PublicKey   string                                   `json:"public-key"`
	PrivateKey  string                                   `json:"private-key"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the key pair's own rules with Algorithm checked as an ID. The
// rule tying the public key's key type to the algorithm's code is checked by
// ToModel, which has the algorithm.
func (this SecureShellKeyPairDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Algorithm.Validate(); err != nil {
		errs = append(errs, errAlgorithmFn("%w", err))
	}

	if err := publicKeyValidation.Validate(this.PublicKey); err != nil {
		errs = append(errs, errPublicKeyFn("%w", err))
	}

	if len(strings.TrimSpace(this.PrivateKey)) == 0 {
		errs = append(errs, errPrivateKeyFn("must not be empty"))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this SecureShellKeyPairDto) MarshalJSON() ([]byte, error) {
	type alias SecureShellKeyPairDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO. The
// receiver is unchanged on error or JSON null.
func (this *SecureShellKeyPairDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SecureShellKeyPairDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := SecureShellKeyPairDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Algorithm and returns the validated key pair.
func (this SecureShellKeyPairDto) ToModel(algorithms resolve.Resolver[id.ID, sshalgorithm.SecureShellKeyAlgorithm]) (SecureShellKeyPair, error) {
	algorithm, err := resolve.One(algorithms, this.Algorithm)

	if err != nil {
		return SecureShellKeyPair{}, err
	}

	value := SecureShellKeyPair{
		Id:          this.Id,
		Algorithm:   algorithm,
		PublicKey:   this.PublicKey,
		PrivateKey:  this.PrivateKey,
		Description: this.Description,
	}

	if err := value.Validate(); err != nil {
		return SecureShellKeyPair{}, err
	}

	return value, nil
}

// ToDto converts the key pair to its DTO, replacing the algorithm with its ID.
func (this SecureShellKeyPair) ToDto() SecureShellKeyPairDto {
	return SecureShellKeyPairDto{
		Id:          this.Id,
		Algorithm:   this.Algorithm.Id,
		PublicKey:   this.PublicKey,
		PrivateKey:  this.PrivateKey,
		Description: this.Description,
	}
}

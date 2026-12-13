package pretty_good_privacy_key_pair

// Source of truth: canonical-entities/docs/credential/digital/pretty-good-privacy-key-pair.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"strings"

	pgpalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PrettyGoodPrivacyKeyPairDto is the data transfer model for the key pair.
// Algorithm holds the ID of the algorithm record instead of the record.
type PrettyGoodPrivacyKeyPairDto struct {
	Id          id.ID                                    `json:"id"`
	Algorithm   id.ID                                    `json:"algorithm"`
	PublicKey   string                                   `json:"public-key"`
	PrivateKey  string                                   `json:"private-key"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the key pair's own rules, with Algorithm checked as an ID.
func (this PrettyGoodPrivacyKeyPairDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Algorithm.Validate(); err != nil {
		errs = append(errs, errAlgorithmFn("%w", err))
	}

	if armored := strings.TrimSpace(this.PublicKey); !strings.HasPrefix(armored, publicKeyBegin) || !strings.HasSuffix(armored, publicKeyEnd) {
		errs = append(errs, errPublicKeyFn("must be an armored PGP public key block"))
	}

	if armored := strings.TrimSpace(this.PrivateKey); !strings.HasPrefix(armored, privateKeyBegin) || !strings.HasSuffix(armored, privateKeyEnd) {
		errs = append(errs, errPrivateKeyFn("must be an armored PGP private key block"))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PrettyGoodPrivacyKeyPairDto) MarshalJSON() ([]byte, error) {
	type alias PrettyGoodPrivacyKeyPairDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO. The
// receiver is unchanged on error or JSON null.
func (this *PrettyGoodPrivacyKeyPairDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrettyGoodPrivacyKeyPairDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PrettyGoodPrivacyKeyPairDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Algorithm and returns the validated key pair.
func (this PrettyGoodPrivacyKeyPairDto) ToModel(algorithms resolve.Resolver[id.ID, pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm]) (PrettyGoodPrivacyKeyPair, error) {
	algorithm, err := resolve.One(algorithms, this.Algorithm)

	if err != nil {
		return PrettyGoodPrivacyKeyPair{}, err
	}

	value := PrettyGoodPrivacyKeyPair{
		Id:          this.Id,
		Algorithm:   algorithm,
		PublicKey:   this.PublicKey,
		PrivateKey:  this.PrivateKey,
		Description: this.Description,
	}

	if err := value.Validate(); err != nil {
		return PrettyGoodPrivacyKeyPair{}, err
	}

	return value, nil
}

// ToDto converts the key pair to its DTO, replacing the algorithm with its ID.
func (this PrettyGoodPrivacyKeyPair) ToDto() PrettyGoodPrivacyKeyPairDto {
	return PrettyGoodPrivacyKeyPairDto{
		Id:          this.Id,
		Algorithm:   this.Algorithm.Id,
		PublicKey:   this.PublicKey,
		PrivateKey:  this.PrivateKey,
		Description: this.Description,
	}
}

// Package secure_shell_key_pair implements the Secure Shell Key Pair entity.
//
// Source of truth: canonical-entities/docs/credential/digital/secure-shell-key-pair.md
//
// TODO: the spec's rule that the public key must be the one derived from the
// private key needs key parsing, which this repository has no dependency for.
// The other cross-field rule — the public key starts with the Algorithm's Code —
// is checked here.
package secure_shell_key_pair

import (
	"encoding/json"
	"regexp"
	"strings"

	sshalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// publicKeyPattern is the spec's validation rule for Public Key: an OpenSSH
// one-line public key, its key type first, then the base64 blob, then an
// optional comment.
var publicKeyPattern = regexp.MustCompile(`^(ssh-[a-z0-9-]+|ecdsa-sha2-nistp(256|384|521)|sk-[a-z0-9-]+@openssh\.com) [A-Za-z0-9+/]+={0,2}( .+)?$`)

var (
	publicKeyValidation = validation.String[string]("public-key").Match(publicKeyPattern)

	// ErrInvalid is wrapped by every SecureShellKeyPair validation error.
	ErrInvalid = errorer.New("invalid secure shell key pair")
	// ErrId aliases id.ErrInvalid.
	ErrId          = id.ErrInvalid
	ErrAlgorithm   = errorer.New("algorithm")
	ErrPublicKey   = errorer.New("public-key")
	ErrPrivateKey  = errorer.New("private-key")
	ErrDescription = errorer.New("description")
	ErrKeyType     = errorer.New("public-key does not start with the algorithm's code")

	errIdFn          = errorer.Func(ErrInvalid, ErrId)
	errAlgorithmFn   = errorer.Func(ErrInvalid, ErrAlgorithm)
	errPublicKeyFn   = errorer.Func(ErrInvalid, ErrPublicKey)
	errPrivateKeyFn  = errorer.Func(ErrInvalid, ErrPrivateKey)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
	errKeyTypeFn     = errorer.Func(ErrInvalid, ErrKeyType)
)

// SecureShellKeyPair is a public key and its matching private key that prove a
// client's identity to a server over Secure Shell, e.g. for a remote sign-in.
//
// The private key is a secret: it is never logged and never repeated in an
// error message.
type SecureShellKeyPair struct {
	Id          id.ID                                    `json:"id"`
	Algorithm   sshalgorithm.SecureShellKeyAlgorithm     `json:"algorithm"`
	PublicKey   string                                   `json:"public-key"`
	PrivateKey  string                                   `json:"private-key"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. The public key's first
// whitespace-separated token must be the Algorithm's Code.
func (this SecureShellKeyPair) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Algorithm.Validate(); err != nil {
		errs = append(errs, errAlgorithmFn("%w", err))
	}

	if err := publicKeyValidation.Validate(this.PublicKey); err != nil {
		errs = append(errs, errPublicKeyFn("%w", err))
	} else if keyType := strings.Fields(this.PublicKey)[0]; this.Algorithm.Code != "" && keyType != this.Algorithm.Code {
		errs = append(errs, errKeyTypeFn("%q is not %q", keyType, this.Algorithm.Code))
	}

	// The private key is not quoted in the message.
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
func (this SecureShellKeyPair) MarshalJSON() ([]byte, error) {
	type alias SecureShellKeyPair
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *SecureShellKeyPair) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SecureShellKeyPair
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := SecureShellKeyPair(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated key pair with a new identity. An empty description is
// treated as not present.
func New(algorithm sshalgorithm.SecureShellKeyAlgorithm, publicKey string, privateKey string, desc string) (SecureShellKeyPair, error) {
	return Create(id.Random(), algorithm, publicKey, privateKey, desc)
}

// Create returns a validated key pair with the given identity.
func Create(identifier id.ID, algorithm sshalgorithm.SecureShellKeyAlgorithm, publicKey string, privateKey string, desc string) (SecureShellKeyPair, error) {
	value := SecureShellKeyPair{
		Id:          identifier,
		Algorithm:   algorithm,
		PublicKey:   strings.TrimSpace(publicKey),
		PrivateKey:  privateKey,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return SecureShellKeyPair{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the key pair is invalid.
func MustNew(algorithm sshalgorithm.SecureShellKeyAlgorithm, publicKey string, privateKey string, desc string) SecureShellKeyPair {
	value, err := New(algorithm, publicKey, privateKey, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the key pair is invalid.
func MustCreate(identifier id.ID, algorithm sshalgorithm.SecureShellKeyAlgorithm, publicKey string, privateKey string, desc string) SecureShellKeyPair {
	value, err := Create(identifier, algorithm, publicKey, privateKey, desc)

	if err != nil {
		panic(err)
	}

	return value
}

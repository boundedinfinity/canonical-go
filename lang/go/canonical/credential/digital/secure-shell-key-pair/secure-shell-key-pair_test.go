package secure_shell_key_pair_test

import (
	"encoding/json"
	"testing"

	sshalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	sshkeypair "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	publicKey  = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExample user@host"
	privateKey = "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----"
)

func algorithm(t *testing.T, code string) sshalgorithm.SecureShellKeyAlgorithm {
	t.Helper()
	value, ok := sshalgorithm.ByCode(code)
	require.True(t, ok)
	return value
}

func Test_SecureShellKeyPair_Validate(t *testing.T) {
	alg := algorithm(t, "ssh-ed25519")
	pair := sshkeypair.MustNew(alg, publicKey, privateKey, "build host")
	assert.NoError(t, pair.Validate())

	// A different key type than the algorithm's code is rejected.
	rsa := algorithm(t, "ssh-rsa")
	value := sshkeypair.SecureShellKeyPair{Id: pair.Id, Algorithm: rsa, PublicKey: publicKey, PrivateKey: privateKey}
	assert.ErrorIs(t, value.Validate(), sshkeypair.ErrKeyType)

	bad := []sshkeypair.SecureShellKeyPair{
		{Id: pair.Id, Algorithm: alg, PublicKey: "not a key", PrivateKey: privateKey},
		{Id: pair.Id, Algorithm: alg, PublicKey: publicKey, PrivateKey: "  "},
	}

	for _, value := range bad {
		assert.Error(t, value.Validate())
	}

	assert.ErrorIs(t, sshkeypair.SecureShellKeyPair{
		Id: pair.Id, Algorithm: alg, PublicKey: publicKey, PrivateKey: "",
	}.Validate(), sshkeypair.ErrPrivateKey)
}

func Test_SecureShellKeyPair_JSON_and_DTO(t *testing.T) {
	alg := algorithm(t, "ssh-ed25519")
	pair := sshkeypair.MustNew(alg, publicKey, privateKey, "")

	dto := pair.ToDto()
	assert.Equal(t, alg.Id, dto.Algorithm)
	assert.NoError(t, dto.Validate())

	resolver := resolve.Func[id.ID, sshalgorithm.SecureShellKeyAlgorithm](
		func(key id.ID) (sshalgorithm.SecureShellKeyAlgorithm, error) {
			if key == alg.Id {
				return alg, nil
			}
			return sshalgorithm.SecureShellKeyAlgorithm{}, resolve.ErrResolve
		},
	)

	model, err := dto.ToModel(resolver)
	require.NoError(t, err)
	assert.Equal(t, pair, model)

	_, err = dto.ToModel(nil)
	assert.ErrorIs(t, err, resolve.ErrResolve)

	raw, err := json.Marshal(pair)
	require.NoError(t, err)

	var decoded sshkeypair.SecureShellKeyPair
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, pair, decoded)
}

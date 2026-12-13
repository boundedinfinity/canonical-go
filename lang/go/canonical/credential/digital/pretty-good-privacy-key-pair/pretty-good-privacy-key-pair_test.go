package pretty_good_privacy_key_pair_test

import (
	"encoding/json"
	"testing"

	pgpalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	pgpkeypair "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	publicBlock  = "-----BEGIN PGP PUBLIC KEY BLOCK-----\n\nAAAA\n-----END PGP PUBLIC KEY BLOCK-----"
	privateBlock = "-----BEGIN PGP PRIVATE KEY BLOCK-----\n\nBBBB\n-----END PGP PRIVATE KEY BLOCK-----"
)

func algorithm(t *testing.T) pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm {
	t.Helper()
	value, ok := pgpalgorithm.ByCode("27")
	require.True(t, ok)
	return value
}

func Test_KeyPair_Validate(t *testing.T) {
	alg := algorithm(t)

	pair := pgpkeypair.MustNew(alg, publicBlock, privateBlock, "release signing")
	assert.NoError(t, pair.Validate())

	// A trailing newline, as in a file read off disk, is accepted.
	withNewline := pgpkeypair.MustNew(alg, publicBlock+"\n", privateBlock+"\n", "")
	assert.NoError(t, withNewline.Validate())
	assert.Equal(t, publicBlock+"\n", withNewline.PublicKey)

	bad := []pgpkeypair.PrettyGoodPrivacyKeyPair{
		{Id: pair.Id, Algorithm: alg, PublicKey: "not a key", PrivateKey: privateBlock},
		{Id: pair.Id, Algorithm: alg, PublicKey: publicBlock, PrivateKey: "not a key"},
	}

	for _, value := range bad {
		assert.Error(t, value.Validate())
	}

	assert.ErrorIs(t, pgpkeypair.PrettyGoodPrivacyKeyPair{
		Id: pair.Id, Algorithm: alg, PublicKey: publicBlock, PrivateKey: "not a key",
	}.Validate(), pgpkeypair.ErrPrivateKey)
}

func Test_KeyPair_JSON_and_DTO(t *testing.T) {
	alg := algorithm(t)
	pair := pgpkeypair.MustNew(alg, publicBlock, privateBlock, "")

	dto := pair.ToDto()
	assert.Equal(t, alg.Id, dto.Algorithm)
	assert.NoError(t, dto.Validate())

	resolver := resolve.Func[id.ID, pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm](
		func(key id.ID) (pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm, error) {
			if key == alg.Id {
				return alg, nil
			}
			return pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm{}, resolve.ErrResolve
		},
	)

	model, err := dto.ToModel(resolver)
	require.NoError(t, err)
	assert.Equal(t, pair, model)

	_, err = dto.ToModel(nil)
	assert.ErrorIs(t, err, resolve.ErrResolve)

	raw, err := json.Marshal(pair)
	require.NoError(t, err)

	var decoded pgpkeypair.PrettyGoodPrivacyKeyPair
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, pair, decoded)
}

package pretty_good_privacy_key_algorithm_test

import (
	"encoding/json"
	"testing"

	pgpalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_PrettyGoodPrivacyKeyAlgorithm_Validate(t *testing.T) {
	algorithm := pgpalgorithm.MustNew("1", "RSA", "RSA encryption and signatures.")
	assert.NoError(t, algorithm.Validate())

	assert.ErrorIs(t, pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm{Id: algorithm.Id, Code: "4"}.Validate(), pgpalgorithm.ErrCode)
}

func Test_PrettyGoodPrivacyKeyAlgorithm_invalid_fields(t *testing.T) {
	identifier := pgpalgorithm.MustNew("22", "EdDSA", "").Id

	bad := []pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm{
		{Id: identifier, Code: ""},
		{Id: identifier, Code: "99"},
	}

	for _, value := range bad {
		assert.ErrorIs(t, value.Validate(), pgpalgorithm.ErrCode)
	}
}

func Test_PrettyGoodPrivacyKeyAlgorithm_data_and_JSON(t *testing.T) {
	require.NotEmpty(t, pgpalgorithm.PrettyGoodPrivacyKeyAlgorithms)

	seenCode := map[string]int{}
	seenId := map[string]int{}

	for i, algorithm := range pgpalgorithm.PrettyGoodPrivacyKeyAlgorithms {
		assert.NoError(t, algorithm.Validate())

		if j, ok := seenCode[algorithm.Code]; ok {
			t.Fatalf("code %q repeats [%d]", algorithm.Code, j)
		}
		seenCode[algorithm.Code] = i

		if j, ok := seenId[algorithm.Id.String()]; ok {
			t.Fatalf("id %q repeats [%d]", algorithm.Id, j)
		}
		seenId[algorithm.Id.String()] = i
	}

	actual := pgpalgorithm.PrettyGoodPrivacyKeyAlgorithms[0]

	found, ok := pgpalgorithm.ByCode(actual.Code)
	require.True(t, ok)
	assert.Equal(t, actual, found)

	_, ok = pgpalgorithm.ByCode("4")
	assert.False(t, ok)

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var decoded pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}

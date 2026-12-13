package secure_shell_key_algorithm_test

import (
	"encoding/json"
	"testing"

	sshalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_SecureShellKeyAlgorithm_Validate(t *testing.T) {
	algorithm := sshalgorithm.MustNew("ssh-ed25519", "Ed25519", "")
	assert.NoError(t, algorithm.Validate())

	bad := []string{"", "rsa", "ssh-", "ecdsa-sha2-nistp12", "sk-foo", "SSH-ED25519"}

	for _, code := range bad {
		value := sshalgorithm.SecureShellKeyAlgorithm{Id: algorithm.Id, Code: code}
		assert.ErrorIs(t, value.Validate(), sshalgorithm.ErrCode, code)
	}

	assert.NoError(t, sshalgorithm.MustNew("sk-ssh-ed25519@openssh.com", "", "").Validate())
	assert.NoError(t, sshalgorithm.MustNew("ecdsa-sha2-nistp521", "", "").Validate())
}

func Test_SecureShellKeyAlgorithm_data_and_JSON(t *testing.T) {
	require.NotEmpty(t, sshalgorithm.SecureShellKeyAlgorithms)

	seenCode := map[string]int{}

	for i, algorithm := range sshalgorithm.SecureShellKeyAlgorithms {
		assert.NoError(t, algorithm.Validate())

		if j, ok := seenCode[algorithm.Code]; ok {
			t.Fatalf("code %q repeats [%d]", algorithm.Code, j)
		}
		seenCode[algorithm.Code] = i
	}

	actual := sshalgorithm.SecureShellKeyAlgorithms[0]

	found, ok := sshalgorithm.ByCode(actual.Code)
	require.True(t, ok)
	assert.Equal(t, actual, found)

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var decoded sshalgorithm.SecureShellKeyAlgorithm
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	require.NoError(t, err)
	assert.Equal(t, actual, model)
}

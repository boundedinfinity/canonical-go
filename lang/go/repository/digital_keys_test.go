package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	pgpPublicBlock  = "-----BEGIN PGP PUBLIC KEY BLOCK-----\n\nAAAA\n-----END PGP PUBLIC KEY BLOCK-----"
	pgpPrivateBlock = "-----BEGIN PGP PRIVATE KEY BLOCK-----\n\nBBBB\n-----END PGP PRIVATE KEY BLOCK-----"
	sshPublicKey    = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExample user@host"
	sshPrivateKey   = "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAA\n-----END OPENSSH PRIVATE KEY-----"
)

func Test_DigitalKeys_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)
			digital := repo.Credential().Digital()

			// The data sets load with their fixed IDs, so every algorithm is
			// readable afterwards.
			require.NoError(t, digital.PrettyGoodPrivacyKeyAlgorithm().Load(ctx))
			require.NoError(t, digital.SecureShellKeyAlgorithm().Load(ctx))

			loaded, err := digital.PrettyGoodPrivacyKeyAlgorithm().Get(ctx, pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithms[0].Id)
			require.NoError(t, err)
			assert.Equal(t, "1", loaded.Code)

			sshAlgorithm, err := digital.SecureShellKeyAlgorithm().Get(ctx, secure_shell_key_algorithm.SecureShellKeyAlgorithms[3].Id)
			require.NoError(t, err)
			assert.Equal(t, "ssh-ed25519", sshAlgorithm.Code)

			// A key pair saves, reads back resolved, and deletes.
			pgpPair, err := pretty_good_privacy_key_pair.New(loaded, pgpPublicBlock, pgpPrivateBlock, "release signing")
			require.NoError(t, err)

			savedPair, err := digital.PrettyGoodPrivacyKeyPair().Save(ctx, pgpPair)
			require.NoError(t, err)

			readPair, err := digital.PrettyGoodPrivacyKeyPair().Get(ctx, savedPair.Id)
			require.NoError(t, err)
			assert.Equal(t, loaded, readPair.Algorithm)
			assert.Equal(t, pgpPublicBlock, readPair.PublicKey)
			assert.Equal(t, pgpPrivateBlock, readPair.PrivateKey)

			require.NoError(t, digital.PrettyGoodPrivacyKeyPair().Delete(ctx, savedPair.Id))

			_, err = digital.PrettyGoodPrivacyKeyPair().Get(ctx, savedPair.Id)
			assert.Error(t, err)

			sshPair, err := secure_shell_key_pair.New(sshAlgorithm, sshPublicKey, sshPrivateKey, "")
			require.NoError(t, err)

			savedSSH, err := digital.SecureShellKeyPair().Save(ctx, sshPair)
			require.NoError(t, err)

			readSSH, err := digital.SecureShellKeyPair().Get(ctx, savedSSH.Id)
			require.NoError(t, err)
			assert.Equal(t, sshAlgorithm, readSSH.Algorithm)
			assert.Equal(t, sshPublicKey, readSSH.PublicKey)

			// A key pair whose algorithm is not stored is refused.
			missing := sshPair
			missing.Id = id.Random()
			missing.Algorithm = secure_shell_key_algorithm.MustCreate(id.Random(), "ssh-ed25519", "", "")

			_, err = digital.SecureShellKeyPair().Save(ctx, missing)
			assert.Error(t, err)
		})
	}
}

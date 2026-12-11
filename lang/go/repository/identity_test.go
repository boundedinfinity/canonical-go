package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_IdentityProvider_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			value := identity_provider.MustNew(
				"Example",
				optioner.Some(id.MustParseURI("https://example.com")),
				[]string{"OAuth 2.0", "OIDC"},
				optioner.Some(url.MustParse("https://example.com/.well-known/openid-configuration")),
			)

			saved, err := repo.Identity().IdentityProvider().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Identity().IdentityProvider().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved.Name, read.Name)
			assert.Equal(t, saved.Issuer, read.Issuer)
			assert.Equal(t, saved.MetadataURL, read.MetadataURL)
			assert.Equal(t, optioner.Some([]string{"OAuth 2.0", "OIDC"}), read.Protocols)

			// Dropping the issuer and metadata URL keeps the protocols.
			updated := read
			updated.Issuer = optioner.None[id.URI]()
			updated.MetadataURL = optioner.None[url.URL]()

			_, err = repo.Identity().IdentityProvider().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Identity().IdentityProvider().Get(ctx, updated.Id)
			require.NoError(t, err)
			assert.False(t, read.Issuer.Defined())
			assert.False(t, read.MetadataURL.Defined())
			assert.Equal(t, optioner.Some([]string{"OAuth 2.0", "OIDC"}), read.Protocols)

			// The embedded data set loads through Save, so it can be read back.
			require.NoError(t, repo.Identity().IdentityProvider().Load(ctx))

			for _, provider := range identity_provider.IdentityProviders {
				read, err := repo.Identity().IdentityProvider().Get(ctx, provider.Id)
				require.NoError(t, err)
				assert.Equal(t, provider.Name, read.Name)
			}

			require.NoError(t, repo.Identity().IdentityProvider().Delete(ctx, saved.Id))
			_, err = repo.Identity().IdentityProvider().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

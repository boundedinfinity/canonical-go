package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Credential_Tokens_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			work, err := repo.Label().Save(ctx, sampleLabel("Work"))
			require.NoError(t, err)

			issued := optioner.Some(modeltime.MustParseDateTime("2024-01-01T00:00:00Z"))
			expires := optioner.Some(modeltime.MustParseDateTime("2024-01-01T01:00:00Z"))

			access := accesstoken.MustNew("ya29.token", issued, expires, []string{"read", "write"}, optioner.None[url.URL](), "", []label.Label{work})

			saved, err := repo.Credential().Digital().AccessToken().Save(ctx, access)
			require.NoError(t, err)

			read, err := repo.Credential().Digital().AccessToken().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, issued, read.IssuedAt)
			assert.Equal(t, expires, read.ExpiresAt)
			assert.Equal(t, optioner.Some([]string{"read", "write"}), read.Scopes)
			require.True(t, read.Labels.Defined())
			assert.Equal(t, work.Id, read.Labels.Get()[0].Id)

			bearer, err := repo.Credential().Digital().BearerToken().Save(ctx, bearertoken.MustNew("bearer.token", issued, optioner.None[modeltime.DateTime](), optioner.None[url.URL](), "", []label.Label{work}))
			require.NoError(t, err)

			readBearer, err := repo.Credential().Digital().BearerToken().Get(ctx, bearer.Id)
			require.NoError(t, err)
			assert.Equal(t, issued, readBearer.IssuedAt)
			assert.False(t, readBearer.ExpiresAt.Defined())
			require.True(t, readBearer.Labels.Defined())

			refresh, err := repo.Credential().Digital().RefreshToken().Save(ctx, refreshtoken.MustNew("refresh.token", optioner.None[modeltime.DateTime](), optioner.None[modeltime.DateTime](), optioner.None[url.URL](), "", nil))
			require.NoError(t, err)

			readRefresh, err := repo.Credential().Digital().RefreshToken().Get(ctx, refresh.Id)
			require.NoError(t, err)
			assert.False(t, readRefresh.IssuedAt.Defined())
			assert.False(t, readRefresh.Labels.Defined())

			require.NoError(t, repo.Credential().Digital().AccessToken().Delete(ctx, saved.Id))
			_, err = repo.Credential().Digital().AccessToken().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

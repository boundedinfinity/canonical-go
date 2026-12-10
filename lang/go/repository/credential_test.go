package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-data"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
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

func Test_Challenge_And_UsernamePassword_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			first := challengequestion.MustNew("Where were you born?", "Boston")
			second := challengequestion.MustNew("What is your pet's name?", "Rex")

			challenge, err := repo.Credential().Digital().ChallengeData().Save(ctx, challengedata.ChallengeData{Questions: []challengequestion.ChallengeQuestion{first, second}})
			require.NoError(t, err)

			readChallenge, err := repo.Credential().Digital().ChallengeData().Get(ctx, challenge.Id)
			require.NoError(t, err)
			require.Len(t, readChallenge.Questions, 2)
			assert.Equal(t, first.Question, readChallenge.Questions[0].Question)
			assert.Equal(t, second.Question, readChallenge.Questions[1].Question)
			assert.Equal(t, first.Answer, readChallenge.Questions[0].Answer)
			assert.False(t, readChallenge.Description.Defined())

			email, err := repo.Address().EmailAddress().Save(ctx, emailaddress.EmailAddress{Address: "owner@example.com"})
			require.NoError(t, err)

			credential, err := repo.Credential().Digital().UsernamePassword().Save(ctx, usernamepassword.UsernamePassword{
				Username:      "ada",
				Password:      "  s3cret  ",
				ChallengeData: optioner.Some(readChallenge),
				BackupEmail:   optioner.Some(email),
			})
			require.NoError(t, err)

			readCredential, err := repo.Credential().Digital().UsernamePassword().Get(ctx, credential.Id)
			require.NoError(t, err)
			assert.Equal(t, "ada", readCredential.Username)
			assert.Equal(t, "  s3cret  ", readCredential.Password)
			require.True(t, readCredential.ChallengeData.Defined())
			assert.Equal(t, challenge.Id, readCredential.ChallengeData.Get().Id)
			require.True(t, readCredential.BackupEmail.Defined())
			assert.Equal(t, email.Id, readCredential.BackupEmail.Get().Id)

			// Dropping the references leaves the credential readable.
			withoutRefs := readCredential
			withoutRefs.ChallengeData = optioner.None[challengedata.ChallengeData]()
			withoutRefs.BackupEmail = optioner.None[emailaddress.EmailAddress]()

			_, err = repo.Credential().Digital().UsernamePassword().Save(ctx, withoutRefs)
			require.NoError(t, err)

			readCredential, err = repo.Credential().Digital().UsernamePassword().Get(ctx, withoutRefs.Id)
			require.NoError(t, err)
			assert.False(t, readCredential.ChallengeData.Defined())
			assert.False(t, readCredential.BackupEmail.Defined())
			assert.Equal(t, "  s3cret  ", readCredential.Password)
		})
	}
}

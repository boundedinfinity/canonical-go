package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/faceprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/fingerprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// savePerson stores one Person with a single legal name, so a biometric can
// reference it.
func savePerson(t *testing.T, ctx context.Context, repo *repository.Repository) person.Person {
	t.Helper()

	require.NoError(t, repo.Person().Name().NameCategory().Load(ctx))

	n, err := name.New(nil, "Ada", nil, "Lovelace", nil, nil)
	require.NoError(t, err)

	savedName, err := repo.Person().Name().Name().Save(ctx, n)
	require.NoError(t, err)

	categorized, err := name.NewCategorizedName(savedName, name.NameCategories[0], optioner.None[modeltime.DateTimeRange]())
	require.NoError(t, err)

	savedCategorized, err := repo.Person().Name().CategorizedName().Save(ctx, categorized)
	require.NoError(t, err)

	value, err := person.New(
		[]name.CategorizedName{savedCategorized},
		optioner.None[int](),
		optioner.None[person.Sex](),
		optioner.None[person.Ethnicity](),
		optioner.None[[]modeltime.CategorizedDate](),
		optioner.None[person.BodyMeasurement](),
		optioner.None[[]language.Language](),
		optioner.None[int](),
		optioner.None[[]email_address.EmailAddress](),
		optioner.None[int](),
		optioner.None[[]mailing_address.MailingAddress](),
		optioner.None[int](),
		optioner.None[description.Description](),
		optioner.None[[]label.Label](),
	)
	require.NoError(t, err)

	saved, err := repo.Person().Person().Save(ctx, value)
	require.NoError(t, err)

	return saved
}

func Test_Biometric_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			home, err := repo.Label().Save(ctx, sampleLabel("Home"))
			require.NoError(t, err)

			savedPerson := savePerson(t, ctx, repo)

			value := faceprint.Faceprint{
				Template:    "ZmFjZS10ZW1wbGF0ZQ==",
				Person:      optioner.Some(savedPerson),
				Description: optioner.Some(description.Description("Recorded at enrolment.")),
				Labels:      optioner.Some([]label.Label{home}),
			}

			saved, err := repo.Credential().Biometric().Faceprint().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Credential().Biometric().Faceprint().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved.Template, read.Template)
			assert.Equal(t, saved.Description, read.Description)
			require.True(t, read.Person.Defined())
			assert.Equal(t, savedPerson.Id, read.Person.Get().Id)
			require.True(t, read.Labels.Defined())
			assert.Equal(t, home.Id, read.Labels.Get()[0].Id)

			// Dropping the Person and Description leaves the labels.
			updated := read
			updated.Person = optioner.None[person.Person]()
			updated.Description = optioner.None[description.Description]()
			updated.Template = "ZmFjZS10ZW1wbGF0ZS0y"

			_, err = repo.Credential().Biometric().Faceprint().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Credential().Biometric().Faceprint().Get(ctx, updated.Id)
			require.NoError(t, err)
			assert.Equal(t, "ZmFjZS10ZW1wbGF0ZS0y", read.Template)
			assert.False(t, read.Person.Defined())
			assert.False(t, read.Description.Defined())
			require.True(t, read.Labels.Defined())

			fingerprintValue := fingerprint.Fingerprint{
				Template: "ZmluZ2VycHJpbnQtdGVtcGxhdGU=",
				Labels:   optioner.Some([]label.Label{home}),
			}

			savedFingerprint, err := repo.Credential().Biometric().Fingerprint().Save(ctx, fingerprintValue)
			require.NoError(t, err)

			readFingerprint, err := repo.Credential().Biometric().Fingerprint().Get(ctx, savedFingerprint.Id)
			require.NoError(t, err)
			assert.Equal(t, savedFingerprint.Template, readFingerprint.Template)
			assert.False(t, readFingerprint.Person.Defined())
			require.True(t, readFingerprint.Labels.Defined())
			assert.Equal(t, home.Id, readFingerprint.Labels.Get()[0].Id)

			// A reference to a row that isn't stored is reported, not written.
			orphan := savedPerson
			orphan.Id = id.Random()

			missing := faceprint.Faceprint{
				Template: "ZmFjZS10ZW1wbGF0ZQ==",
				Person:   optioner.Some(orphan),
			}

			_, err = repo.Credential().Biometric().Faceprint().Save(ctx, missing)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			require.NoError(t, repo.Credential().Biometric().Faceprint().Delete(ctx, saved.Id))
			_, err = repo.Credential().Biometric().Faceprint().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

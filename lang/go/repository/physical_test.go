package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Physical_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			issuing, err := repo.Location().Country().Save(ctx, country.Country{Name: optioner.Some("Canada")})
			require.NoError(t, err)

			license, err := driver_license.New(
				"S99900001234",
				issuing,
				optioner.Some(time.MustParseDate("2019-03-01")),
				optioner.Some(time.MustParseDate("2029-03-01")),
			)
			require.NoError(t, err)

			savedLicense, err := repo.Credential().Physical().DriverLicense().Save(ctx, license)
			require.NoError(t, err)

			readLicense, err := repo.Credential().Physical().DriverLicense().Get(ctx, savedLicense.Id)
			require.NoError(t, err)
			assert.Equal(t, savedLicense.Number, readLicense.Number)
			assert.Equal(t, issuing.Id, readLicense.IssuingCountry.Id)
			assert.Equal(t, optioner.Some(time.MustParseDate("2019-03-01")), readLicense.IssuedDate)
			assert.Equal(t, optioner.Some(time.MustParseDate("2029-03-01")), readLicense.ExpiryDate)

			// Dropping both dates leaves the number and the country intact.
			updatedLicense := readLicense
			updatedLicense.IssuedDate = optioner.None[time.Date]()
			updatedLicense.ExpiryDate = optioner.None[time.Date]()

			_, err = repo.Credential().Physical().DriverLicense().Save(ctx, updatedLicense)
			require.NoError(t, err)

			readLicense, err = repo.Credential().Physical().DriverLicense().Get(ctx, savedLicense.Id)
			require.NoError(t, err)
			assert.False(t, readLicense.IssuedDate.Defined())
			assert.False(t, readLicense.ExpiryDate.Defined())
			assert.Equal(t, issuing.Id, readLicense.IssuingCountry.Id)

			// A license whose expiry precedes its issue date is refused, and
			// nothing is written.
			invalid := savedLicense
			invalid.Id = idpkg.Zero()
			invalid.IssuedDate = optioner.Some(time.MustParseDate("2030-01-01"))
			invalid.ExpiryDate = optioner.Some(time.MustParseDate("2029-01-01"))

			_, err = repo.Credential().Physical().DriverLicense().Save(ctx, invalid)
			assert.ErrorIs(t, err, driver_license.ErrDates)

			pass, err := passport.New(
				"X1234567",
				issuing,
				optioner.None[time.Date](),
				optioner.None[time.Date](),
			)
			require.NoError(t, err)

			savedPassport, err := repo.Credential().Physical().Passport().Save(ctx, pass)
			require.NoError(t, err)

			readPassport, err := repo.Credential().Physical().Passport().Get(ctx, savedPassport.Id)
			require.NoError(t, err)
			assert.Equal(t, savedPassport.Number, readPassport.Number)
			assert.Equal(t, issuing.Id, readPassport.IssuingCountry.Id)
			assert.False(t, readPassport.IssuedDate.Defined())

			require.NoError(t, repo.Credential().Physical().Passport().Delete(ctx, savedPassport.Id))
			_, err = repo.Credential().Physical().Passport().Get(ctx, savedPassport.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			require.NoError(t, repo.Credential().Physical().DriverLicense().Delete(ctx, savedLicense.Id))
			_, err = repo.Credential().Physical().DriverLicense().Get(ctx, savedLicense.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

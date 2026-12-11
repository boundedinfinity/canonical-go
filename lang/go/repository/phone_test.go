package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/phone-number"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_PhoneNumber_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			region, err := repo.Specification().ISO().ISO3166().Save(ctx, iso_3166.ISO3166{
				Id:          id.Random(),
				Alpha2Code:  "US",
				Alpha3Code:  "USA",
				NumericCode: "840",
				ShortName:   "United States",
				Independent: true,
			})
			require.NoError(t, err)

			number, err := phone_number.New(1, "4155552671", region, "204")
			require.NoError(t, err)

			saved, err := repo.Phone().PhoneNumber().Save(ctx, number)
			require.NoError(t, err)
			assert.False(t, saved.Id.IsZero())

			read, err := repo.Phone().PhoneNumber().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)
			assert.Equal(t, 1, read.CountryCode)
			assert.Equal(t, "4155552671", read.NationalSignificantNumber)
			assert.Equal(t, "+14155552671", read.E164)
			assert.Equal(t, region.Id, read.Region.Id)
			assert.Equal(t, optioner.Some("204"), read.Extension)

			// Dropping the extension leaves the number intact.
			updated := read
			updated.Extension = optioner.None[string]()

			_, err = repo.Phone().PhoneNumber().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Phone().PhoneNumber().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.False(t, read.Extension.Defined())
			assert.Equal(t, "+14155552671", read.E164)
			assert.Equal(t, region.Id, read.Region.Id)

			// An invalid model is refused and nothing is written.
			invalid := updated
			invalid.CountryCode = 0

			_, err = repo.Phone().PhoneNumber().Save(ctx, invalid)
			assert.ErrorIs(t, err, phone_number.ErrCountryCode)

			read, err = repo.Phone().PhoneNumber().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, 1, read.CountryCode)

			// A region that is not stored is refused.
			missingRegion := iso_3166.MustNew("GB", "GBR", "826", "United Kingdom", "", true)
			missing, err := phone_number.New(1, "4155550000", missingRegion, "")
			require.NoError(t, err)

			_, err = repo.Phone().PhoneNumber().Save(ctx, missing)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			// E.164 is unique across the data set.
			duplicate, err := phone_number.New(1, "4155552671", region, "")
			require.NoError(t, err)

			_, err = repo.Phone().PhoneNumber().Save(ctx, duplicate)
			assert.Error(t, err)

			require.NoError(t, repo.Phone().PhoneNumber().Delete(ctx, saved.Id))

			_, err = repo.Phone().PhoneNumber().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

package repository_test

import (
	"context"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Specification_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			value := iso_639.ISO639Languages[0]
			value.Id = id.Random()

			saved, err := repo.Specification().ISO().ISO639().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Specification().ISO().ISO639().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)

			updated := read
			updated.Name = "Updated"
			_, err = repo.Specification().ISO().ISO639().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Specification().ISO().ISO639().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, updated, read)

			require.NoError(t, repo.Specification().ISO().ISO639().Delete(ctx, saved.Id))

			_, err = repo.Specification().ISO().ISO639().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

func Test_ISO31662_References(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			countryRow := iso_3166.ISO3166{
				Id:          id.Random(),
				Alpha2Code:  "US",
				Alpha3Code:  "USA",
				NumericCode: "840",
				ShortName:   "United States",
				Independent: true,
			}

			savedCountry, err := repo.Specification().ISO().ISO3166().Save(ctx, countryRow)
			require.NoError(t, err)

			parent := iso_3166_2.ISO31662{
				Id:      id.Random(),
				Code:    "US-CA",
				Country: savedCountry,
				Name:    "California",
			}

			savedChild, err := repo.Specification().ISO().ISO31662().Save(ctx, parent)
			require.NoError(t, err)

			read, err := repo.Specification().ISO().ISO31662().Get(ctx, savedChild.Id)
			require.NoError(t, err)
			assert.Equal(t, savedChild, read)
		})
	}
}

func Test_MeasurementUnits_References(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			lengthUnit := length.LengthUnit{Name: optioner.Some("metre")}
			savedLengthUnit, err := repo.Measurement().Length().LengthUnit().Save(ctx, lengthUnit)
			require.NoError(t, err)

			readLengthUnit, err := repo.Measurement().Length().LengthUnit().Get(ctx, savedLengthUnit.Id)
			require.NoError(t, err)
			assert.Equal(t, savedLengthUnit, readLengthUnit)

			massUnit := mass.MassUnit{Name: optioner.Some("kilogram")}
			savedMassUnit, err := repo.Measurement().Mass().MassUnit().Save(ctx, massUnit)
			require.NoError(t, err)

			readMassUnit, err := repo.Measurement().Mass().MassUnit().Get(ctx, savedMassUnit.Id)
			require.NoError(t, err)
			assert.Equal(t, savedMassUnit, readMassUnit)
		})
	}
}

func Test_DateCategory_And_CategorizedDate(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			category := modeltime.DateCategories[0]
			savedCategory, err := repo.Measurement().Time().DateCategory().Save(ctx, category)
			require.NoError(t, err)

			date, err := modeltime.NewCategorizedDate(modeltime.MustParseDate("1990-07-14"), savedCategory)
			require.NoError(t, err)

			savedDate, err := repo.Measurement().Time().CategorizedDate().Save(ctx, date)
			require.NoError(t, err)

			read, err := repo.Measurement().Time().CategorizedDate().Get(ctx, savedDate.Id)
			require.NoError(t, err)
			assert.Equal(t, savedDate, read)
		})
	}
}

func Test_EmailAddress_Join(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			customer, err := repo.Label().Save(ctx, sampleLabel("Customer"))
			require.NoError(t, err)

			value := email_address.EmailAddress{
				Address: "someone@example.com",
				Labels:  optioner.Some([]label.Label{customer}),
			}

			saved, err := repo.Address().EmailAddress().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Address().EmailAddress().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)
			assert.False(t, read.ActivePeriod.Defined())

			// The Active Period is a struct field stored in its own child
			// table; saving one writes the row, reading rebuilds the range.
			withPeriod := saved

			withPeriod.ActivePeriod = optioner.Some(modeltime.MustNewDateTimeRange(
				modeltime.MustParseDateTime("2018-01-01T00:00:00Z"),
				modeltime.MustParseDateTime("2024-12-31T23:59:59Z"),
			))

			updated, err := repo.Address().EmailAddress().Save(ctx, withPeriod)
			require.NoError(t, err)

			read, err = repo.Address().EmailAddress().Get(ctx, updated.Id)
			require.NoError(t, err)
			assert.Equal(t, withPeriod.ActivePeriod, read.ActivePeriod)
			assert.Equal(t, "2018-01-01T00:00:00Z/2024-12-31T23:59:59Z", read.ActivePeriod.Get().String())

			// Saving it again with no Active Period removes the child row.
			withoutPeriod := updated
			withoutPeriod.ActivePeriod = optioner.None[modeltime.DateTimeRange]()

			_, err = repo.Address().EmailAddress().Save(ctx, withoutPeriod)
			require.NoError(t, err)

			read, err = repo.Address().EmailAddress().Get(ctx, withoutPeriod.Id)
			require.NoError(t, err)
			assert.False(t, read.ActivePeriod.Defined())
		})
	}
}

func Test_Country_And_MailingAddress(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			countryValue := country.Country{Name: optioner.Some("United States")}
			savedCountry, err := repo.Location().Country().Save(ctx, countryValue)
			require.NoError(t, err)

			address := mailing_address.MailingAddress{
				AddressLines: []string{"1 Main St"},
				Country:      savedCountry,
			}

			saved, err := repo.Address().MailingAddress().Save(ctx, address)
			require.NoError(t, err)

			read, err := repo.Address().MailingAddress().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)
			assert.False(t, read.ActivePeriod.Defined())

			// Populate every child at once — lines, delivery instructions,
			// labels and the new Active Period — so a mis-ordered child write
			// would empty one of them instead of going unnoticed.
			customer, err := repo.Label().Save(ctx, sampleLabel("Billing"))
			require.NoError(t, err)

			full := saved
			full.AddressLines = []string{"1 Main St", "Suite 200"}
			full.DeliveryInstructions = optioner.Some([]string{"Leave at the side door"})
			full.Labels = optioner.Some([]label.Label{customer})
			full.ActivePeriod = optioner.Some(modeltime.MustNewDateTimeRange(
				modeltime.MustParseDateTime("2018-01-01T00:00:00Z"),
				modeltime.MustParseDateTime("2024-12-31T23:59:59Z"),
			))

			savedFull, err := repo.Address().MailingAddress().Save(ctx, full)
			require.NoError(t, err)

			readFull, err := repo.Address().MailingAddress().Get(ctx, savedFull.Id)
			require.NoError(t, err)
			assert.Equal(t, full.AddressLines, readFull.AddressLines)
			assert.Equal(t, full.DeliveryInstructions, readFull.DeliveryInstructions)
			require.True(t, readFull.Labels.Defined())
			assert.Equal(t, customer.Id, readFull.Labels.Get()[0].Id)
			assert.Equal(t, "2018-01-01T00:00:00Z/2024-12-31T23:59:59Z", readFull.ActivePeriod.Get().String())

			// Dropping the Active Period removes only its child row.
			withoutPeriod := readFull
			withoutPeriod.ActivePeriod = optioner.None[modeltime.DateTimeRange]()

			_, err = repo.Address().MailingAddress().Save(ctx, withoutPeriod)
			require.NoError(t, err)

			readFull, err = repo.Address().MailingAddress().Get(ctx, withoutPeriod.Id)
			require.NoError(t, err)
			assert.False(t, readFull.ActivePeriod.Defined())
			assert.Equal(t, full.AddressLines, readFull.AddressLines)
			assert.Equal(t, full.DeliveryInstructions, readFull.DeliveryInstructions)
			require.True(t, readFull.Labels.Defined())
			assert.Equal(t, customer.Id, readFull.Labels.Get()[0].Id)

			subdivision := country.CountrySubdivision{
				Country: savedCountry,
				Name:    optioner.Some("California"),
			}

			savedSubdivision, err := repo.Location().Country().CountrySubdivision().Save(ctx, subdivision)
			require.NoError(t, err)

			readSubdivision, err := repo.Location().Country().CountrySubdivision().Get(ctx, savedSubdivision.Id)
			require.NoError(t, err)
			assert.Equal(t, savedSubdivision, readSubdivision)
		})
	}
}

func Test_Affix_Load_And_Formatter(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			require.NoError(t, repo.Person().Affix().PrefixCategory().Load(ctx))
			require.NoError(t, repo.Person().Affix().SuffixCategory().Load(ctx))
			require.NoError(t, repo.Person().Affix().Prefix().Load(ctx))
			require.NoError(t, repo.Person().Affix().Suffix().Load(ctx))

			prefixes, errs := affix.LoadPrefixes(ctx, affix.PrefixJSON)
			var resolverIDs []id.ID

			resolver := resolve.Func[id.ID, affix.PrefixCategory](func(key id.ID) (affix.PrefixCategory, error) {
				return repo.Person().Affix().PrefixCategory().Resolve(key)
			})

			for dto := range prefixes {
				value, err := dto.ToModel(resolver)
				require.NoError(t, err)
				resolverIDs = append(resolverIDs, value.Id)
			}

			for err := range errs {
				require.NoError(t, err)
			}

			require.NotEmpty(t, resolverIDs)
		})
	}
}

func Test_Person_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			require.NoError(t, repo.Measurement().Time().DateCategory().Load(ctx))
			require.NoError(t, repo.Person().Name().NameCategory().Load(ctx))

			category, err := repo.Measurement().Time().DateCategory().Resolve(modeltime.DateCategories[0].Id)
			require.NoError(t, err)

			birth, err := modeltime.NewCategorizedDate(modeltime.MustParseDate("1990-07-14"), category)
			require.NoError(t, err)

			givenName, err := name.New(nil, "Ada", nil, "Lovelace", nil, nil)
			require.NoError(t, err)

			legal := name.NameCategories[0]
			categorizedName, err := name.NewCategorizedName(givenName, legal, optioner.None[modeltime.DateTimeRange]())
			require.NoError(t, err)

			savedSex, err := repo.Person().Sex().Save(ctx, person.Sex{Name: optioner.Some("Female")})
			require.NoError(t, err)

			savedEthnicity, err := repo.Person().Ethnicity().Save(ctx, person.Ethnicity{Name: optioner.Some("Mexican")})
			require.NoError(t, err)

			lengthUnit := length.LengthUnit{Name: optioner.Some("metre")}
			savedLengthUnit, err := repo.Measurement().Length().LengthUnit().Save(ctx, lengthUnit)
			require.NoError(t, err)

			massUnit := mass.MassUnit{Name: optioner.Some("kilogram")}
			savedMassUnit, err := repo.Measurement().Mass().MassUnit().Save(ctx, massUnit)
			require.NoError(t, err)

			height := length.Length{Amount: 1.75, Unit: savedLengthUnit}
			weight := mass.Mass{Amount: 70.5, Unit: savedMassUnit}

			body := person.BodyMeasurement{
				Height: optioner.Some(height),
				Weight: optioner.Some(weight),
			}

			value := person.Person{
				Names:           []name.CategorizedName{categorizedName},
				Sex:             optioner.Some(savedSex),
				Ethnicity:       optioner.Some(savedEthnicity),
				Dates:           optioner.Some([]modeltime.CategorizedDate{birth}),
				BodyMeasurement: optioner.Some(body),
			}

			saved, err := repo.Person().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Person().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved.Id, read.Id)
			assert.Len(t, read.Names, 1)
			require.True(t, read.BodyMeasurement.Defined())
			assert.Equal(t, 1.75, read.BodyMeasurement.Get().Height.Get().Amount)

			updated := read
			updated.Dates = optioner.None[[]modeltime.CategorizedDate]()
			updated.PreferredName = optioner.Some(0)

			_, err = repo.Person().Save(ctx, updated)
			require.NoError(t, err)

			read, err = repo.Person().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.False(t, read.Dates.Defined())
			assert.Equal(t, optioner.Some(0), read.PreferredName)

			_, err = repo.Measurement().Time().CategorizedDate().Get(ctx, birth.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			require.NoError(t, repo.Person().Delete(ctx, saved.Id))

			_, err = repo.Person().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			// The parts the person owned are gone as well.
			_, err = repo.Person().Name().CategorizedName().Get(ctx, categorizedName.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			_, err = repo.Measurement().Time().CategorizedDate().Get(ctx, birth.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)

			// Shared references stay.
			_, err = repo.Measurement().Length().LengthUnit().Get(ctx, savedLengthUnit.Id)
			assert.NoError(t, err)
		})
	}
}

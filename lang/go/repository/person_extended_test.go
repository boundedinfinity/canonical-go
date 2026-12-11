package repository_test

import (
	"context"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Language_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			value := language.Language{Name: optioner.Some("English")}
			saved, err := repo.Language().Language().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Language().Language().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)
		})
	}
}

func readPrefixCategoryForTest(repo *repository.Repository, key id.ID) (affix.PrefixCategory, error) {
	return repo.Person().Affix().PrefixCategory().Resolve(key)
}

func Test_Name_And_CategorizedName(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			require.NoError(t, repo.Person().Affix().PrefixCategory().Load(ctx))
			require.NoError(t, repo.Person().Affix().Prefix().Load(ctx))

			prefixValues, prefixErrs := affix.LoadPrefixes(ctx, affix.PrefixJSON)
			prefixResolver := resolve.Func[id.ID, affix.PrefixCategory](func(key id.ID) (affix.PrefixCategory, error) {
				return readPrefixCategoryForTest(repo, key)
			})

			var prefixes []affix.Prefix

			for dto := range prefixValues {
				value, err := dto.ToModel(prefixResolver)
				require.NoError(t, err)
				prefixes = append(prefixes, value)
			}

			for err := range prefixErrs {
				require.NoError(t, err)
			}

			require.NotEmpty(t, prefixes)

			given, err := name.New([]affix.Prefix{prefixes[0]}, "Ada", []string{"Jane"}, "Lovelace", nil, nil)
			require.NoError(t, err)

			savedName, err := repo.Person().Name().Name().Save(ctx, given)
			require.NoError(t, err)

			readName, err := repo.Person().Name().Name().Get(ctx, savedName.Id)
			require.NoError(t, err)
			assert.Equal(t, savedName, readName)

			require.NoError(t, repo.Person().Name().NameCategory().Load(ctx))

			category := name.NameCategories[0]
			categorized, err := name.NewCategorizedName(given, category, optioner.None[modeltime.DateTimeRange]())
			require.NoError(t, err)

			savedCategorized, err := repo.Person().Name().CategorizedName().Save(ctx, categorized)
			require.NoError(t, err)

			readCategorized, err := repo.Person().Name().CategorizedName().Get(ctx, savedCategorized.Id)
			require.NoError(t, err)
			assert.Equal(t, savedCategorized, readCategorized)
			assert.False(t, readCategorized.ActivePeriod.Defined())

			// The Active Period is a struct field, so it lives in its own
			// child table. Saving one writes the row; reading it back rebuilds
			// the range.
			withPeriod := savedCategorized

			withPeriod.ActivePeriod = optioner.Some(modeltime.MustNewDateTimeRange(
				modeltime.MustParseDateTime("1939-01-01T00:00:00Z"),
				modeltime.MustParseDateTime("1966-12-31T23:59:59Z"),
			))

			updatedCategorized, err := repo.Person().Name().CategorizedName().Save(ctx, withPeriod)
			require.NoError(t, err)

			readCategorized, err = repo.Person().Name().CategorizedName().Get(ctx, updatedCategorized.Id)
			require.NoError(t, err)
			assert.Equal(t, withPeriod.ActivePeriod, readCategorized.ActivePeriod)
			assert.Equal(t, withPeriod.ActivePeriod.Get().String(), "1939-01-01T00:00:00Z/1966-12-31T23:59:59Z")

			// Saving it again with no Active Period removes the child row.
			withoutPeriod := updatedCategorized
			withoutPeriod.ActivePeriod = optioner.None[modeltime.DateTimeRange]()

			_, err = repo.Person().Name().CategorizedName().Save(ctx, withoutPeriod)
			require.NoError(t, err)

			readCategorized, err = repo.Person().Name().CategorizedName().Get(ctx, withoutPeriod.Id)
			require.NoError(t, err)
			assert.False(t, readCategorized.ActivePeriod.Defined())
		})
	}
}

func Test_AffixFormatter_CRUD(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			require.NoError(t, repo.Person().Affix().PrefixCategory().Load(ctx))

			values, errs := affix.LoadPrefixCategories(ctx, affix.PrefixCategoryJSON)
			var category affix.PrefixCategory

			for dto := range values {
				value, err := dto.ToModel()
				require.NoError(t, err)
				category = value
			}

			for err := range errs {
				require.NoError(t, err)
			}

			formatter, err := affix.NewAffixFormatter(affix.KindPrefix, "Common", "", true, []affix.AffixCategory{category}, " ")
			require.NoError(t, err)

			saved, err := repo.Person().Affix().AffixFormatter().Save(ctx, formatter)
			require.NoError(t, err)

			read, err := repo.Person().Affix().AffixFormatter().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)

			require.NoError(t, repo.Person().Affix().AffixFormatter().Delete(ctx, saved.Id))

			_, err = repo.Person().Affix().AffixFormatter().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

func Test_Repository_Hierarchy(t *testing.T) {
	repo := dbtest.Repository(t, "sqlite")

	assert.NotNil(t, repo.Address().EmailAddress())
	assert.NotNil(t, repo.Address().MailingAddress())
	assert.NotNil(t, repo.Label().Label())
	assert.NotNil(t, repo.Label().LabelGroup())
	assert.NotNil(t, repo.Language().Language())
	assert.NotNil(t, repo.Location().Country())
	assert.NotNil(t, repo.Location().Country().CountrySubdivision())
	assert.NotNil(t, repo.Measurement().Length().LengthUnit())
	assert.NotNil(t, repo.Measurement().Mass().MassUnit())
	assert.NotNil(t, repo.Measurement().Time().DateCategory())
	assert.NotNil(t, repo.Measurement().Time().CategorizedDate())
	assert.NotNil(t, repo.Person().Sex())
	assert.NotNil(t, repo.Person().Ethnicity())
	assert.NotNil(t, repo.Person().Affix().Prefix())
	assert.NotNil(t, repo.Person().Affix().Suffix())
	assert.NotNil(t, repo.Person().Affix().AffixFormatter())
	assert.NotNil(t, repo.Person().Name().Name())
	assert.NotNil(t, repo.Person().Name().CategorizedName())
	assert.NotNil(t, repo.Person().Name().NameFormatter())
	assert.NotNil(t, repo.Specification().CDC().CDCRaceAndEthnicity())
	assert.NotNil(t, repo.Specification().CommonwealthSport().CountryCode())
	assert.NotNil(t, repo.Specification().HL7().HL7Language())
	assert.NotNil(t, repo.Specification().IEEE().IEEE2601())
	assert.NotNil(t, repo.Specification().ISO().ISO3166())
	assert.NotNil(t, repo.Specification().ISO().ISO31662())
	assert.NotNil(t, repo.Specification().ISO().ISO639())
	assert.NotNil(t, repo.Specification().ISO().ISOIEC5218())
	assert.NotNil(t, repo.Specification().NIST().NISTHandbook44())
	assert.NotNil(t, repo.Specification().OMB().OMBSPD15())
	assert.NotNil(t, repo.Specification().UCUM().UCUM())
	assert.NotNil(t, repo.Specification().UK().ONSEthnicGroup2021())
	assert.NotNil(t, repo.Specification().UK().UKWeightsAndMeasuresAct1985())
}

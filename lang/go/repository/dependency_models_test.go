package repository_test

import (
	"context"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	ons_ethnic_group_2021 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/canonical-go/lang/go/database/dbtest"
	"github.com/boundedinfinity/canonical-go/lang/go/repository"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dependencyCase drives the shared CRUD checks for one model.
type dependencyCase struct {
	name    string
	setup   func(context.Context, *repository.Repository) error
	sample  func() any
	updated func(id.ID) any
	save    func(context.Context, *repository.Repository, any) (any, error)
	get     func(context.Context, *repository.Repository, id.ID) (any, error)
	delete  func(context.Context, *repository.Repository, id.ID) error
	idOf    func(any) id.ID
}

func runDependencyCRUD(t *testing.T, cases []dependencyCase) {
	t.Helper()

	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					ctx := context.Background()
					repo := dbtest.Repository(t, dialect)

					if c.setup != nil {
						require.NoError(t, c.setup(ctx, repo))
					}

					saved, err := c.save(ctx, repo, c.sample())
					require.NoError(t, err)

					key := c.idOf(saved)
					require.False(t, key.IsZero())

					read, err := c.get(ctx, repo, key)
					require.NoError(t, err)
					assert.Equal(t, saved, read)

					updated, err := c.save(ctx, repo, c.updated(key))
					require.NoError(t, err)

					read, err = c.get(ctx, repo, key)
					require.NoError(t, err)
					assert.Equal(t, updated, read)

					require.NoError(t, c.delete(ctx, repo, key))

					_, err = c.get(ctx, repo, key)
					assert.ErrorIs(t, err, repository.ErrNotFound)

					err = c.delete(ctx, repo, key)
					assert.ErrorIs(t, err, repository.ErrNotFound)
				})
			}
		})
	}
}

func Test_Dependency_CodeSets(t *testing.T) {
	require.GreaterOrEqual(t, len(hl7_administrative_gender.HL7AdministrativeGenders), 2)
	require.GreaterOrEqual(t, len(hl7_language.HL7Languages), 2)
	require.GreaterOrEqual(t, len(iso_iec_5218.ISOIEC5218s), 2)
	require.GreaterOrEqual(t, len(iso_639.ISO639Languages), 2)
	require.GreaterOrEqual(t, len(iso_3166.ISO3166s), 2)
	require.GreaterOrEqual(t, len(omb_spd_15.OMBSPD15s), 2)
	require.GreaterOrEqual(t, len(cdc_race_and_ethnicity.CDCRaceAndEthnicities), 2)
	require.GreaterOrEqual(t, len(ons_ethnic_group_2021.ONSEthnicGroup2021s), 2)
	require.GreaterOrEqual(t, len(country_code.CountryCodes), 2)
	require.GreaterOrEqual(t, len(nist_handbook_44.NISTHandbook44s), 2)
	require.GreaterOrEqual(t, len(ucum.UCUMs), 2)
	require.GreaterOrEqual(t, len(uk.UKWeightsAndMeasuresAct1985s), 2)

	cases := []dependencyCase{
		{
			name:   "HL7AdministrativeGender",
			sample: func() any { return hl7_administrative_gender.HL7AdministrativeGenders[0] },
			updated: func(key id.ID) any {
				value := hl7_administrative_gender.HL7AdministrativeGenders[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().HL7().HL7AdministrativeGender().Save(ctx, v.(hl7_administrative_gender.HL7AdministrativeGender))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().HL7().HL7AdministrativeGender().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().HL7().HL7AdministrativeGender().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(hl7_administrative_gender.HL7AdministrativeGender).Id },
		},
		{
			name:   "HL7Language",
			sample: func() any { return hl7_language.HL7Languages[0] },
			updated: func(key id.ID) any {
				value := hl7_language.HL7Languages[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().HL7().HL7Language().Save(ctx, v.(hl7_language.HL7Language))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().HL7().HL7Language().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().HL7().HL7Language().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(hl7_language.HL7Language).Id },
		},
		{
			name:   "ISOIEC5218",
			sample: func() any { return iso_iec_5218.ISOIEC5218s[0] },
			updated: func(key id.ID) any {
				value := iso_iec_5218.ISOIEC5218s[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().ISO().ISOIEC5218().Save(ctx, v.(iso_iec_5218.ISOIEC5218))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().ISO().ISOIEC5218().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().ISO().ISOIEC5218().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(iso_iec_5218.ISOIEC5218).Id },
		},
		{
			name:   "ISO639",
			sample: func() any { return iso_639.ISO639Languages[0] },
			updated: func(key id.ID) any {
				value := iso_639.ISO639Languages[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().ISO().ISO639().Save(ctx, v.(iso_639.ISO639))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().ISO().ISO639().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().ISO().ISO639().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(iso_639.ISO639).Id },
		},
		{
			name:   "ISO3166",
			sample: func() any { return iso_3166.ISO3166s[0] },
			updated: func(key id.ID) any {
				value := iso_3166.ISO3166s[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().ISO().ISO3166().Save(ctx, v.(iso_3166.ISO3166))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().ISO().ISO3166().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().ISO().ISO3166().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(iso_3166.ISO3166).Id },
		},
		{
			name:   "OMBSPD15",
			sample: func() any { return omb_spd_15.OMBSPD15s[0] },
			updated: func(key id.ID) any {
				value := omb_spd_15.OMBSPD15s[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().OMB().OMBSPD15().Save(ctx, v.(omb_spd_15.OMBSPD15))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().OMB().OMBSPD15().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().OMB().OMBSPD15().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(omb_spd_15.OMBSPD15).Id },
		},
		{
			name:   "CDCRaceAndEthnicity",
			sample: func() any { return cdc_race_and_ethnicity.CDCRaceAndEthnicities[0] },
			updated: func(key id.ID) any {
				value := cdc_race_and_ethnicity.CDCRaceAndEthnicities[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().CDC().CDCRaceAndEthnicity().Save(ctx, v.(cdc_race_and_ethnicity.CDCRaceAndEthnicity))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().CDC().CDCRaceAndEthnicity().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().CDC().CDCRaceAndEthnicity().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(cdc_race_and_ethnicity.CDCRaceAndEthnicity).Id },
		},
		{
			name:   "ONSEthnicGroup2021",
			sample: func() any { return onsEthnicGroup2021Value(0) },
			updated: func(key id.ID) any {
				value := onsEthnicGroup2021Value(1)
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().UK().ONSEthnicGroup2021().Save(ctx, v.(ons_ethnic_group_2021.ONSEthnicGroup2021))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().UK().ONSEthnicGroup2021().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().UK().ONSEthnicGroup2021().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(ons_ethnic_group_2021.ONSEthnicGroup2021).Id },
		},
		{
			name:   "CountryCode",
			sample: func() any { return country_code.CountryCodes[0] },
			updated: func(key id.ID) any {
				value := country_code.CountryCodes[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().CommonwealthSport().CountryCode().Save(ctx, v.(country_code.CountryCode))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().CommonwealthSport().CountryCode().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().CommonwealthSport().CountryCode().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(country_code.CountryCode).Id },
		},
		{
			name:   "NISTHandbook44",
			sample: func() any { return nist_handbook_44.NISTHandbook44s[0] },
			updated: func(key id.ID) any {
				value := nist_handbook_44.NISTHandbook44s[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().NIST().NISTHandbook44().Save(ctx, v.(nist_handbook_44.NISTHandbook44))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().NIST().NISTHandbook44().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().NIST().NISTHandbook44().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(nist_handbook_44.NISTHandbook44).Id },
		},
		{
			name:   "UCUM",
			sample: func() any { return ucum.UCUMs[0] },
			updated: func(key id.ID) any {
				value := ucum.UCUMs[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().UCUM().UCUM().Save(ctx, v.(ucum.UCUM))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().UCUM().UCUM().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().UCUM().UCUM().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(ucum.UCUM).Id },
		},
		{
			name:   "UKWeightsAndMeasuresAct1985",
			sample: func() any { return uk.UKWeightsAndMeasuresAct1985s[0] },
			updated: func(key id.ID) any {
				value := uk.UKWeightsAndMeasuresAct1985s[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().UK().UKWeightsAndMeasuresAct1985().Save(ctx, v.(uk.UKWeightsAndMeasuresAct1985))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().UK().UKWeightsAndMeasuresAct1985().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().UK().UKWeightsAndMeasuresAct1985().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(uk.UKWeightsAndMeasuresAct1985).Id },
		},
		{
			name: "IEEE2601",
			sample: func() any {
				return ieee_260_1.IEEE2601{Name: "metre", Symbol: "m", Quantity: "length"}
			},
			updated: func(key id.ID) any {
				return ieee_260_1.IEEE2601{Id: key, Name: "kilogram", Symbol: "kg", Quantity: "mass"}
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Specification().IEEE().IEEE2601().Save(ctx, v.(ieee_260_1.IEEE2601))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Specification().IEEE().IEEE2601().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Specification().IEEE().IEEE2601().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(ieee_260_1.IEEE2601).Id },
		},
	}

	runDependencyCRUD(t, cases)
}

func Test_Dependency_MeasurementAndAddress(t *testing.T) {
	require.GreaterOrEqual(t, len(modeltime.DateCategories), 2)

	cases := []dependencyCase{
		{
			name:   "LengthUnit",
			sample: func() any { return length.LengthUnit{Name: optioner.Some("metre")} },
			updated: func(key id.ID) any {
				return length.LengthUnit{Id: key, Name: optioner.Some("centimetre")}
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Measurement().Length().LengthUnit().Save(ctx, v.(length.LengthUnit))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Measurement().Length().LengthUnit().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Measurement().Length().LengthUnit().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(length.LengthUnit).Id },
		},
		{
			name:   "MassUnit",
			sample: func() any { return mass.MassUnit{Name: optioner.Some("kilogram")} },
			updated: func(key id.ID) any {
				return mass.MassUnit{Id: key, Name: optioner.Some("gram")}
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Measurement().Mass().MassUnit().Save(ctx, v.(mass.MassUnit))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Measurement().Mass().MassUnit().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Measurement().Mass().MassUnit().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(mass.MassUnit).Id },
		},
		{
			name:   "DateCategory",
			sample: func() any { return modeltime.DateCategories[0] },
			updated: func(key id.ID) any {
				value := modeltime.DateCategories[1]
				value.Id = key
				return value
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Measurement().Time().DateCategory().Save(ctx, v.(modeltime.DateCategory))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Measurement().Time().DateCategory().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Measurement().Time().DateCategory().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(modeltime.DateCategory).Id },
		},
		{
			name:   "Language",
			sample: func() any { return language.Language{Name: optioner.Some("English")} },
			updated: func(key id.ID) any {
				return language.Language{Id: key, Name: optioner.Some("German")}
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Language().Language().Save(ctx, v.(language.Language))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Language().Language().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Language().Language().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(language.Language).Id },
		},
		{
			name:   "Country",
			sample: func() any { return country.Country{Name: optioner.Some("United States")} },
			updated: func(key id.ID) any {
				return country.Country{Id: key, Name: optioner.Some("Canada")}
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Location().Country().Save(ctx, v.(country.Country))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Location().Country().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Location().Country().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(country.Country).Id },
		},
		{
			name:   "EmailAddress",
			sample: func() any { return email_address.EmailAddress{Address: "first@example.com"} },
			updated: func(key id.ID) any {
				return email_address.EmailAddress{Id: key, Address: "second@example.com"}
			},
			save: func(ctx context.Context, r *repository.Repository, v any) (any, error) {
				return r.Address().EmailAddress().Save(ctx, v.(email_address.EmailAddress))
			},
			get: func(ctx context.Context, r *repository.Repository, key id.ID) (any, error) {
				return r.Address().EmailAddress().Get(ctx, key)
			},
			delete: func(ctx context.Context, r *repository.Repository, key id.ID) error {
				return r.Address().EmailAddress().Delete(ctx, key)
			},
			idOf: func(v any) id.ID { return v.(email_address.EmailAddress).Id },
		},
	}

	runDependencyCRUD(t, cases)
}

func Test_Dependency_CategorizedDate(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			category, err := repo.Measurement().Time().DateCategory().Save(ctx, modeltime.DateCategories[0])
			require.NoError(t, err)

			value, err := modeltime.NewCategorizedDate(modeltime.MustParseDate("1990-07-14"), category)
			require.NoError(t, err)

			saved, err := repo.Measurement().Time().CategorizedDate().Save(ctx, value)
			require.NoError(t, err)

			updated := saved
			updated.Date = modeltime.MustParseDate("1990-07-15")

			saved, err = repo.Measurement().Time().CategorizedDate().Save(ctx, updated)
			require.NoError(t, err)

			read, err := repo.Measurement().Time().CategorizedDate().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)

			require.NoError(t, repo.Measurement().Time().CategorizedDate().Delete(ctx, saved.Id))

			_, err = repo.Measurement().Time().CategorizedDate().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

func Test_Dependency_CountrySubdivision_And_MailingAddress(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			savedCountry, err := repo.Location().Country().Save(ctx, country.Country{Name: optioner.Some("United States")})
			require.NoError(t, err)

			subdivision, err := repo.Location().Country().CountrySubdivision().Save(ctx, country.CountrySubdivision{
				Name:    optioner.Some("California"),
				Country: savedCountry,
			})
			require.NoError(t, err)

			readSubdivision, err := repo.Location().Country().CountrySubdivision().Get(ctx, subdivision.Id)
			require.NoError(t, err)
			assert.Equal(t, subdivision, readSubdivision)

			subdivision.Name = optioner.Some("Nevada")
			updatedSubdivision, err := repo.Location().Country().CountrySubdivision().Save(ctx, subdivision)
			require.NoError(t, err)

			readSubdivision, err = repo.Location().Country().CountrySubdivision().Get(ctx, updatedSubdivision.Id)
			require.NoError(t, err)
			assert.Equal(t, updatedSubdivision, readSubdivision)

			address, err := repo.Address().MailingAddress().Save(ctx, mailing_address.MailingAddress{
				AddressLines: []string{"1 Main St"},
				Country:      savedCountry,
			})
			require.NoError(t, err)

			address.AddressLines = []string{"2 Main St", "Suite 3"}
			updatedAddress, err := repo.Address().MailingAddress().Save(ctx, address)
			require.NoError(t, err)

			readAddress, err := repo.Address().MailingAddress().Get(ctx, updatedAddress.Id)
			require.NoError(t, err)
			assert.Equal(t, updatedAddress, readAddress)

			// The country is still referenced, so deleting it must fail.
			assert.Error(t, repo.Location().Country().Delete(ctx, savedCountry.Id))

			require.NoError(t, repo.Address().MailingAddress().Delete(ctx, updatedAddress.Id))
			require.NoError(t, repo.Location().Country().CountrySubdivision().Delete(ctx, updatedSubdivision.Id))
			require.NoError(t, repo.Location().Country().Delete(ctx, savedCountry.Id))
		})
	}
}

func Test_Dependency_ISO31662(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			var entry iso_3166_2.ISO31662

			for _, candidate := range iso_3166_2.ISOs.All() {
				if candidate.Parent.Empty() {
					entry = candidate
					break
				}
			}

			require.False(t, entry.Id.IsZero())

			savedISO, err := repo.Specification().ISO().ISO3166().Save(ctx, entry.Country)
			require.NoError(t, err)

			value := entry
			value.Country = savedISO

			saved, err := repo.Specification().ISO().ISO31662().Save(ctx, value)
			require.NoError(t, err)

			read, err := repo.Specification().ISO().ISO31662().Get(ctx, saved.Id)
			require.NoError(t, err)
			assert.Equal(t, saved, read)

			require.NoError(t, repo.Specification().ISO().ISO31662().Delete(ctx, saved.Id))

			_, err = repo.Specification().ISO().ISO31662().Get(ctx, saved.Id)
			assert.ErrorIs(t, err, repository.ErrNotFound)
		})
	}
}

func Test_Dependency_Affix(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			prefixCategory, err := repo.Person().Affix().PrefixCategory().Save(ctx, affix.PrefixCategory{Name: "Test Prefix"})
			require.NoError(t, err)

			readCategory, err := repo.Person().Affix().PrefixCategory().Get(ctx, prefixCategory.Id)
			require.NoError(t, err)
			assert.Equal(t, prefixCategory, readCategory)

			prefix, err := repo.Person().Affix().Prefix().Save(ctx, affix.Prefix{
				Name:          "Doctor",
				Abbreviations: optioner.Some([]string{"Dr."}),
				Category:      prefixCategory,
			})
			require.NoError(t, err)

			readPrefix, err := repo.Person().Affix().Prefix().Get(ctx, prefix.Id)
			require.NoError(t, err)
			assert.Equal(t, prefix, readPrefix)

			prefix.Abbreviations = optioner.Some([]string{"Dr", "Doc"})
			updatedPrefix, err := repo.Person().Affix().Prefix().Save(ctx, prefix)
			require.NoError(t, err)

			readPrefix, err = repo.Person().Affix().Prefix().Get(ctx, updatedPrefix.Id)
			require.NoError(t, err)
			assert.Equal(t, updatedPrefix, readPrefix)

			suffixCategory, err := repo.Person().Affix().SuffixCategory().Save(ctx, affix.SuffixCategory{Name: "Test Suffix"})
			require.NoError(t, err)

			suffix, err := repo.Person().Affix().Suffix().Save(ctx, affix.Suffix{
				Name:          "Junior",
				Abbreviations: optioner.Some([]string{"Jr."}),
				Category:      suffixCategory,
			})
			require.NoError(t, err)

			readSuffix, err := repo.Person().Affix().Suffix().Get(ctx, suffix.Id)
			require.NoError(t, err)
			assert.Equal(t, suffix, readSuffix)

			formatter, err := affix.NewAffixFormatter(affix.KindPrefix, "Common", "", true, []affix.AffixCategory{prefixCategory}, " ")
			require.NoError(t, err)

			savedFormatter, err := repo.Person().Affix().AffixFormatter().Save(ctx, formatter)
			require.NoError(t, err)

			readFormatter, err := repo.Person().Affix().AffixFormatter().Get(ctx, savedFormatter.Id)
			require.NoError(t, err)
			assert.Equal(t, savedFormatter, readFormatter)

			require.NoError(t, repo.Person().Affix().AffixFormatter().Delete(ctx, savedFormatter.Id))
			require.NoError(t, repo.Person().Affix().Suffix().Delete(ctx, suffix.Id))
			require.NoError(t, repo.Person().Affix().Prefix().Delete(ctx, prefix.Id))
			require.NoError(t, repo.Person().Affix().SuffixCategory().Delete(ctx, suffixCategory.Id))
			require.NoError(t, repo.Person().Affix().PrefixCategory().Delete(ctx, prefixCategory.Id))
		})
	}
}

func Test_Dependency_Names(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			category, err := repo.Person().Name().NameCategory().Save(ctx, name.NameCategory{Name: "Test"})
			require.NoError(t, err)

			readCategory, err := repo.Person().Name().NameCategory().Get(ctx, category.Id)
			require.NoError(t, err)
			assert.Equal(t, category, readCategory)

			value, err := name.New(nil, "Ada", []string{"Jane"}, "Lovelace", nil, nil)
			require.NoError(t, err)

			savedName, err := repo.Person().Name().Name().Save(ctx, value)
			require.NoError(t, err)

			readName, err := repo.Person().Name().Name().Get(ctx, savedName.Id)
			require.NoError(t, err)
			assert.Equal(t, savedName, readName)

			value.GivenName = optioner.Some("Augusta")
			updatedName, err := repo.Person().Name().Name().Save(ctx, value)
			require.NoError(t, err)

			readName, err = repo.Person().Name().Name().Get(ctx, updatedName.Id)
			require.NoError(t, err)
			assert.Equal(t, updatedName, readName)

			categorized, err := name.NewCategorizedName(updatedName, category, optioner.None[modeltime.DateTimeRange]())
			require.NoError(t, err)

			savedCategorized, err := repo.Person().Name().CategorizedName().Save(ctx, categorized)
			require.NoError(t, err)

			readCategorized, err := repo.Person().Name().CategorizedName().Get(ctx, savedCategorized.Id)
			require.NoError(t, err)
			assert.Equal(t, savedCategorized, readCategorized)

			formatter, err := name.NewNameFormatter("Western", "", "{given} {family}")
			require.NoError(t, err)

			savedFormatter, err := repo.Person().Name().NameFormatter().Save(ctx, formatter)
			require.NoError(t, err)

			readFormatter, err := repo.Person().Name().NameFormatter().Get(ctx, savedFormatter.Id)
			require.NoError(t, err)
			assert.Equal(t, savedFormatter, readFormatter)

			require.NoError(t, repo.Person().Name().NameFormatter().Delete(ctx, savedFormatter.Id))
			require.NoError(t, repo.Person().Name().CategorizedName().Delete(ctx, savedCategorized.Id))
			require.NoError(t, repo.Person().Name().Name().Delete(ctx, updatedName.Id))
			require.NoError(t, repo.Person().Name().NameCategory().Delete(ctx, category.Id))
		})
	}
}

func Test_Dependency_Sex_And_Ethnicity(t *testing.T) {
	for _, dialect := range dbtest.Dialects(t) {
		t.Run(string(dialect), func(t *testing.T) {
			ctx := context.Background()
			repo := dbtest.Repository(t, dialect)

			sex, err := repo.Person().Sex().Save(ctx, person.Sex{Name: optioner.Some("Female")})
			require.NoError(t, err)

			readSex, err := repo.Person().Sex().Get(ctx, sex.Id)
			require.NoError(t, err)
			assert.Equal(t, sex, readSex)

			sex.Name = optioner.Some("Male")
			updatedSex, err := repo.Person().Sex().Save(ctx, sex)
			require.NoError(t, err)

			readSex, err = repo.Person().Sex().Get(ctx, updatedSex.Id)
			require.NoError(t, err)
			assert.Equal(t, updatedSex, readSex)

			ethnicity, err := repo.Person().Ethnicity().Save(ctx, person.Ethnicity{Name: optioner.Some("Mexican")})
			require.NoError(t, err)

			readEthnicity, err := repo.Person().Ethnicity().Get(ctx, ethnicity.Id)
			require.NoError(t, err)
			assert.Equal(t, ethnicity, readEthnicity)

			ethnicity.Name = optioner.Some("Hispanic or Latino")
			updatedEthnicity, err := repo.Person().Ethnicity().Save(ctx, ethnicity)
			require.NoError(t, err)

			readEthnicity, err = repo.Person().Ethnicity().Get(ctx, updatedEthnicity.Id)
			require.NoError(t, err)
			assert.Equal(t, updatedEthnicity, readEthnicity)

			require.NoError(t, repo.Person().Sex().Delete(ctx, updatedSex.Id))
			require.NoError(t, repo.Person().Ethnicity().Delete(ctx, updatedEthnicity.Id))
		})
	}
}

// onsEthnicGroup2021Value returns a data-set entry by index.
func onsEthnicGroup2021Value(index int) ons_ethnic_group_2021.ONSEthnicGroup2021 {
	return ons_ethnic_group_2021.ONSEthnicGroup2021s[index]
}

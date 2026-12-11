package physical_credential_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/physical-credential"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleCountry() country.Country {
	return country.Country{
		Id:   id.MustParse("6f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f"),
		Name: optioner.Some("Canada"),
	}
}

func sampleLicense() driver_license.DriverLicense {
	return driver_license.MustNew(
		"S99900001234",
		sampleCountry(),
		optioner.Some(time.MustParseDate("2019-03-01")),
		optioner.Some(time.MustParseDate("2029-03-01")),
	)
}

func samplePassport() passport.Passport {
	return passport.MustNew(
		"X1234567",
		sampleCountry(),
		optioner.Some(time.MustParseDate("2021-06-01")),
		optioner.Some(time.MustParseDate("2031-06-01")),
	)
}

func Test_PhysicalCredential_Constructors(t *testing.T) {
	byPassport, err := physical_credential.NewPassport(samplePassport())
	require.NoError(t, err)
	assert.Equal(t, physical_credential.VariantPassport, byPassport.Variant())
	_, isPassport := byPassport.(physical_credential.PassportVariant)
	assert.True(t, isPassport)

	byLicense, err := physical_credential.NewDriverLicense(sampleLicense())
	require.NoError(t, err)
	assert.Equal(t, physical_credential.VariantDriverLicense, byLicense.Variant())
	_, isLicense := byLicense.(physical_credential.DriverLicenseVariant)
	assert.True(t, isLicense)

	// The payload is validated, and the failure names the variant.
	invalid := sampleLicense()
	invalid.Number = ""

	_, err = physical_credential.NewDriverLicense(invalid)
	assert.ErrorIs(t, err, physical_credential.ErrVariant)
	assert.ErrorIs(t, err, driver_license.ErrNumber)

	assert.Panics(t, func() {
		physical_credential.MustNewPassport(passport.Passport{})
	})
}

func Test_PhysicalCredential_JSON(t *testing.T) {
	actual := physical_credential.MustNewPassport(samplePassport())

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "variant")
	assert.Contains(t, fields, "passport")
	assert.NotContains(t, fields, "driver-license")
	assert.NotContains(t, fields, "value")
	assert.JSONEq(t, `"passport"`, string(fields["variant"]))

	decoded, err := physical_credential.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, actual.Variant(), decoded.Variant())
	assert.Equal(t, actual.ToDto(), decoded.ToDto())

	// The payload travels under its own key and keeps its fields.
	var passportFields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(fields["passport"], &passportFields))
	assert.Contains(t, passportFields, "number")
	assert.Contains(t, passportFields, "issuing-country")
}

// Test_PhysicalCredential_Parse covers the four invalid examples the spec requires plus
// the valid case for each variant.
func Test_PhysicalCredential_Parse(t *testing.T) {
	license, err := json.Marshal(sampleLicense())
	require.NoError(t, err)

	pass, err := json.Marshal(samplePassport())
	require.NoError(t, err)

	passportWire := `{"variant":"passport","passport":` + string(pass) + `}`
	licenseWire := `{"variant":"driver-license","driver-license":` + string(license) + `}`

	tcs := []struct {
		name string
		wire string
		errs []error
	}{
		{name: "passport variant", wire: passportWire},
		{name: "driver license variant", wire: licenseWire},
		{name: "no variant present", wire: `{"variant":"passport"}`, errs: []error{physical_credential.ErrVariant}},
		{name: "discriminator absent", wire: `{"passport":` + string(pass) + `}`, errs: []error{physical_credential.ErrVariant}},
		{name: "discriminator null", wire: `{"variant":null,"passport":` + string(pass) + `}`, errs: []error{physical_credential.ErrVariant}},
		{name: "two variants present", wire: `{"variant":"passport","passport":` + string(pass) + `,"driver-license":` + string(license) + `}`, errs: []error{physical_credential.ErrVariant}},
		{name: "discriminator disagrees with payload", wire: `{"variant":"driver-license","passport":` + string(pass) + `}`, errs: []error{physical_credential.ErrVariant}},
		{name: "unknown variant", wire: `{"variant":"id-card","passport":` + string(pass) + `}`, errs: []error{physical_credential.ErrVariant}},
		{name: "null", wire: `null`, errs: []error{physical_credential.ErrVariant}},
		{name: "payload null", wire: `{"variant":"passport","passport":null}`, errs: []error{physical_credential.ErrVariant}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := physical_credential.Parse([]byte(tc.wire))

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, physical_credential.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				assert.Nil(tt, actual)
				return
			}

			assert.NoError(tt, err)
			assert.NotNil(tt, actual)
		})
	}

	// A payload that fails its own model rules is refused on the way in.
	invalid := sampleLicense()
	invalid.Number = ""
	raw, err := json.Marshal(invalid)
	require.NoError(t, err)

	_, err = physical_credential.Parse([]byte(`{"variant":"driver-license","driver-license":` + string(raw) + `}`))
	assert.ErrorIs(t, err, driver_license.ErrNumber)

	// An unknown variant key names itself rather than being silently dropped and
	// reported as a miscounted payload.
	_, err = physical_credential.Parse([]byte(`{"variant":"id-card","id-card":{"number":"A1"}}`))
	assert.ErrorIs(t, err, physical_credential.ErrVariant)
	assert.Contains(t, err.Error(), "id-card")
	assert.NotContains(t, err.Error(), "found 0")

	// A stray variant key beside a valid one is refused too.
	_, err = physical_credential.Parse([]byte(`{"variant":"passport","passport":` + string(pass) + `,"id-card":{}}`))
	assert.ErrorIs(t, err, physical_credential.ErrVariant)
	assert.Contains(t, err.Error(), "id-card")

	// A non-string discriminator is a decode failure, not a silent absence.
	_, err = physical_credential.Parse([]byte(`{"variant":1,"passport":` + string(pass) + `}`))
	assert.ErrorIs(t, err, physical_credential.ErrVariant)

	// ParseVariant reads a bare variant object.
	decoded, err := physical_credential.ParseVariant(physical_credential.VariantPassport, pass)
	require.NoError(t, err)
	assert.Equal(t, physical_credential.VariantPassport, decoded.Variant())

	_, err = physical_credential.ParseVariant("id-card", pass)
	assert.ErrorIs(t, err, physical_credential.ErrVariant)
}

func Test_PhysicalCredential_DTO(t *testing.T) {
	actual := physical_credential.MustNewPassport(samplePassport())

	dto := actual.ToDto()
	assert.Equal(t, physical_credential.VariantPassport, dto.Variant)
	require.True(t, dto.Passport.Defined())
	assert.Equal(t, actual.(physical_credential.PassportVariant).Passport.Id, dto.Passport.Get())
	assert.False(t, dto.DriverLicense.Defined())

	model, err := dto.ToModel(resolvers())
	require.NoError(t, err)
	assert.Equal(t, actual.ToDto(), model.ToDto())

	// A variant with no registered resolver fails as a missing resolver, not as a
	// panic or a zero value.
	_, err = dto.ToModel(physical_credential.NewResolvers())
	assert.ErrorIs(t, err, resolve.ErrNoResolver)

	// The DTO is the wire shape and keeps the discriminator rule.
	raw, err := json.Marshal(dto)
	require.NoError(t, err)

	var decoded physical_credential.PhysicalCredentialDto
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, dto, decoded)

	var rejected physical_credential.PhysicalCredentialDto
	err = json.Unmarshal([]byte(`{"variant":"driver-license","passport":"0eb3d1f5-4e2b-4b7e-9d6a-1a3c5e7f9b0d"}`), &rejected)
	assert.ErrorIs(t, err, physical_credential.ErrVariant)
}

// resolvers registers one entry per variant by name: the shape a union with N
// variants uses is N entries and one map argument, not N parameters.
func resolvers() physical_credential.Resolvers {
	licenses := resolve.Func[id.ID, driver_license.DriverLicense](func(key id.ID) (driver_license.DriverLicense, error) {
		value := sampleLicense()
		value.Id = key
		return value, nil
	})

	passports := resolve.Func[id.ID, passport.Passport](func(key id.ID) (passport.Passport, error) {
		value := samplePassport()
		value.Id = key
		return value, nil
	})

	return physical_credential.NewResolvers().
		Add(physical_credential.VariantDriverLicense, licenses).
		Add(physical_credential.VariantPassport, passports)
}

// Test_Registry_Complete guards every variant arm: a registry entry that is
// missing its decode, key reader or resolver would otherwise ship untested.
func Test_Registry_Complete(t *testing.T) {
	seen := map[string]bool{}

	for _, variant := range physical_credential.Variants {
		assert.NotEmpty(t, variant.Name)
		assert.NotNil(t, variant.Decode, variant.Name)
		assert.NotNil(t, variant.Key, variant.Name)
		assert.NotNil(t, variant.Resolve, variant.Name)
		assert.False(t, seen[variant.Name], "%s is declared twice", variant.Name)
		seen[variant.Name] = true
	}

	assert.Len(t, physical_credential.Variants, 2)
}

// Test_Resolvers_Scale proves the DTO contract is a name-keyed map rather than
// one parameter per variant: entries may hold different types, so adding a third
// variant adds an entry and does not change the ToModel signature.
func Test_Resolvers_Scale(t *testing.T) {
	set := physical_credential.NewResolvers()

	set.Add(physical_credential.VariantPassport, resolve.Func[id.ID, passport.Passport](
		func(key id.ID) (passport.Passport, error) { return samplePassport(), nil },
	))

	set.Add("some-future-variant", resolve.Func[id.ID, label.Label](
		func(key id.ID) (label.Label, error) { return label.Label{Id: key, Name: "x"}, nil },
	))

	assert.Len(t, set, 2)

	// A variant with no entry is a missing resolver, not a zero value.
	missing := physical_credential.PhysicalCredentialDto{
		Variant:  physical_credential.VariantPassport,
		Passport: optioner.Some(id.Random()),
	}

	_, err := missing.ToModel(physical_credential.NewResolvers())
	assert.ErrorIs(t, err, resolve.ErrNoResolver)
}

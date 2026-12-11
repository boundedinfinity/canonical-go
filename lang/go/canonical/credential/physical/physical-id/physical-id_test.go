package physicalid_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/physical-id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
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

func sampleLicense() driverlicense.DriverLicense {
	return driverlicense.MustNew(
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

func Test_PhysicalID_Constructors(t *testing.T) {
	byPassport, err := physicalid.NewPassport(samplePassport())
	require.NoError(t, err)
	assert.Equal(t, physicalid.VariantPassport, byPassport.Variant())
	_, isPassport := byPassport.(physicalid.PassportVariant)
	assert.True(t, isPassport)

	byLicense, err := physicalid.NewDriverLicense(sampleLicense())
	require.NoError(t, err)
	assert.Equal(t, physicalid.VariantDriverLicense, byLicense.Variant())
	_, isLicense := byLicense.(physicalid.DriverLicenseVariant)
	assert.True(t, isLicense)

	// The payload is validated, and the failure names the variant.
	invalid := sampleLicense()
	invalid.Number = ""

	_, err = physicalid.NewDriverLicense(invalid)
	assert.ErrorIs(t, err, physicalid.ErrVariant)
	assert.ErrorIs(t, err, driverlicense.ErrNumber)

	assert.Panics(t, func() {
		physicalid.MustNewPassport(passport.Passport{})
	})
}

func Test_PhysicalID_JSON(t *testing.T) {
	actual := physicalid.MustNewPassport(samplePassport())

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "variant")
	assert.Contains(t, fields, "passport")
	assert.NotContains(t, fields, "driver-license")
	assert.NotContains(t, fields, "value")
	assert.JSONEq(t, `"passport"`, string(fields["variant"]))

	decoded, err := physicalid.Parse(raw)
	require.NoError(t, err)
	assert.Equal(t, actual.Variant(), decoded.Variant())
	assert.Equal(t, actual.ToDto(), decoded.ToDto())

	// The payload travels under its own key and keeps its fields.
	var passportFields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(fields["passport"], &passportFields))
	assert.Contains(t, passportFields, "number")
	assert.Contains(t, passportFields, "issuing-country")
}

// Test_PhysicalID_Parse covers the four invalid examples the spec requires plus
// the valid case for each variant.
func Test_PhysicalID_Parse(t *testing.T) {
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
		{name: "no variant present", wire: `{"variant":"passport"}`, errs: []error{physicalid.ErrVariant}},
		{name: "discriminator absent", wire: `{"passport":` + string(pass) + `}`, errs: []error{physicalid.ErrVariant}},
		{name: "discriminator null", wire: `{"variant":null,"passport":` + string(pass) + `}`, errs: []error{physicalid.ErrVariant}},
		{name: "two variants present", wire: `{"variant":"passport","passport":` + string(pass) + `,"driver-license":` + string(license) + `}`, errs: []error{physicalid.ErrVariant}},
		{name: "discriminator disagrees with payload", wire: `{"variant":"driver-license","passport":` + string(pass) + `}`, errs: []error{physicalid.ErrVariant}},
		{name: "unknown variant", wire: `{"variant":"id-card","passport":` + string(pass) + `}`, errs: []error{physicalid.ErrVariant}},
		{name: "null", wire: `null`, errs: []error{physicalid.ErrVariant}},
		{name: "payload null", wire: `{"variant":"passport","passport":null}`, errs: []error{physicalid.ErrVariant}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := physicalid.Parse([]byte(tc.wire))

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, physicalid.ErrInvalid)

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

	_, err = physicalid.Parse([]byte(`{"variant":"driver-license","driver-license":` + string(raw) + `}`))
	assert.ErrorIs(t, err, driverlicense.ErrNumber)

	// An unknown variant key names itself rather than being silently dropped and
	// reported as a miscounted payload.
	_, err = physicalid.Parse([]byte(`{"variant":"id-card","id-card":{"number":"A1"}}`))
	assert.ErrorIs(t, err, physicalid.ErrVariant)
	assert.Contains(t, err.Error(), "id-card")
	assert.NotContains(t, err.Error(), "found 0")

	// A stray variant key beside a valid one is refused too.
	_, err = physicalid.Parse([]byte(`{"variant":"passport","passport":` + string(pass) + `,"id-card":{}}`))
	assert.ErrorIs(t, err, physicalid.ErrVariant)
	assert.Contains(t, err.Error(), "id-card")

	// A non-string discriminator is a decode failure, not a silent absence.
	_, err = physicalid.Parse([]byte(`{"variant":1,"passport":` + string(pass) + `}`))
	assert.ErrorIs(t, err, physicalid.ErrVariant)

	// ParseVariant reads a bare variant object.
	decoded, err := physicalid.ParseVariant(physicalid.VariantPassport, pass)
	require.NoError(t, err)
	assert.Equal(t, physicalid.VariantPassport, decoded.Variant())

	_, err = physicalid.ParseVariant("id-card", pass)
	assert.ErrorIs(t, err, physicalid.ErrVariant)
}

func Test_PhysicalID_DTO(t *testing.T) {
	actual := physicalid.MustNewPassport(samplePassport())

	dto := actual.ToDto()
	assert.Equal(t, physicalid.VariantPassport, dto.Variant)
	require.True(t, dto.Passport.Defined())
	assert.Equal(t, actual.(physicalid.PassportVariant).Passport.Id, dto.Passport.Get())
	assert.False(t, dto.DriverLicense.Defined())

	model, err := dto.ToModel(licenseResolver(), passportResolver())
	require.NoError(t, err)
	assert.Equal(t, actual.ToDto(), model.ToDto())

	// The DTO is the wire shape and keeps the discriminator rule.
	raw, err := json.Marshal(dto)
	require.NoError(t, err)

	var decoded physicalid.PhysicalIDDto
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, dto, decoded)

	var rejected physicalid.PhysicalIDDto
	err = json.Unmarshal([]byte(`{"variant":"driver-license","passport":"0eb3d1f5-4e2b-4b7e-9d6a-1a3c5e7f9b0d"}`), &rejected)
	assert.ErrorIs(t, err, physicalid.ErrVariant)
}

func licenseResolver() resolve.Resolver[id.ID, driverlicense.DriverLicense] {
	return resolve.Func[id.ID, driverlicense.DriverLicense](func(key id.ID) (driverlicense.DriverLicense, error) {
		value := sampleLicense()
		value.Id = key
		return value, nil
	})
}

func passportResolver() resolve.Resolver[id.ID, passport.Passport] {
	return resolve.Func[id.ID, passport.Passport](func(key id.ID) (passport.Passport, error) {
		value := samplePassport()
		value.Id = key
		return value, nil
	})
}

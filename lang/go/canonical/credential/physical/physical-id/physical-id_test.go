package physicalid_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/physical-id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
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
	assert.NoError(t, err)
	assert.Equal(t, physicalid.VariantPassport, byPassport.Variant)
	assert.True(t, byPassport.Passport.Defined())
	assert.False(t, byPassport.DriverLicense.Defined())

	byLicense, err := physicalid.NewDriverLicense(sampleLicense())
	assert.NoError(t, err)
	assert.Equal(t, physicalid.VariantDriverLicense, byLicense.Variant)
	assert.True(t, byLicense.DriverLicense.Defined())
	assert.False(t, byLicense.Passport.Defined())

	assert.Panics(t, func() {
		physicalid.MustNewPassport(passport.Passport{})
	})
}

// Test_PhysicalID_Validate covers the four invalid examples the spec requires
// plus the valid case for each variant.
func Test_PhysicalID_Validate(t *testing.T) {
	both := physicalid.MustNewPassport(samplePassport())
	both.DriverLicense = optioner.Some(sampleLicense())

	mismatch := physicalid.MustNewPassport(samplePassport())
	mismatch.Variant = physicalid.VariantDriverLicense

	unknown := physicalid.MustNewPassport(samplePassport())
	unknown.Variant = "id-card"

	tcs := []struct {
		name  string
		input physicalid.PhysicalID
		errs  []error
	}{
		{name: "passport variant", input: physicalid.MustNewPassport(samplePassport())},
		{name: "driver license variant", input: physicalid.MustNewDriverLicense(sampleLicense())},
		{name: "no variant present", input: physicalid.PhysicalID{Variant: physicalid.VariantPassport}, errs: []error{physicalid.ErrVariant}},
		{name: "discriminator absent", input: physicalid.PhysicalID{}, errs: []error{physicalid.ErrVariant}},
		{name: "two variants present", input: both, errs: []error{physicalid.ErrVariant}},
		{name: "discriminator disagrees with payload", input: mismatch, errs: []error{physicalid.ErrVariant}},
		{name: "unknown variant", input: unknown, errs: []error{physicalid.ErrVariant}},
		{name: "invalid licence payload", input: func() physicalid.PhysicalID {
			value := physicalid.MustNewDriverLicense(sampleLicense())
			invalid := sampleLicense()
			invalid.Number = ""
			value.DriverLicense = optioner.Some(invalid)
			return value
		}(), errs: []error{physicalid.ErrVariant, driverlicense.ErrNumber}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, physicalid.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_PhysicalID_JSON(t *testing.T) {
	actual := physicalid.MustNewPassport(samplePassport())

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "variant")
	assert.Contains(t, fields, "passport")
	assert.NotContains(t, fields, "driver-license")
	assert.NotContains(t, fields, "value")
	assert.JSONEq(t, `"passport"`, string(fields["variant"]))

	var decoded physicalid.PhysicalID
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// The discriminator and the payload must agree on decode: the typed
	// constructors make this unrepresentable, JSON does not.
	var rejected physicalid.PhysicalID
	err = json.Unmarshal([]byte(`{"variant":"driver-license","passport":{"id":"0eb3d1f5-4e2b-4b7e-9d6a-1a3c5e7f9b0d","number":"X1","issuing-country":{"id":"6f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f","name":"Canada"}}}`), &rejected)
	assert.ErrorIs(t, err, physicalid.ErrVariant)
	assert.True(t, rejected.Passport.Defined() == false, "receiver unchanged on error")

	var missing physicalid.PhysicalID
	err = json.Unmarshal([]byte(`{"passport":{"id":"0f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f","number":"X1234567","issuing-country":{"id":"6f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f","name":"Canada"}}}`), &missing)
	assert.ErrorIs(t, err, physicalid.ErrVariant)

	var unknown physicalid.PhysicalID
	err = json.Unmarshal([]byte(`{"variant":"id-card","passport":{"id":"0f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f","number":"X1234567","issuing-country":{"id":"6f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f","name":"Canada"}}}`), &unknown)
	assert.ErrorIs(t, err, physicalid.ErrVariant)
}

func Test_PhysicalID_DTO(t *testing.T) {
	actual := physicalid.MustNewPassport(samplePassport())

	dto := actual.ToDto()
	require.True(t, dto.Passport.Defined())
	assert.Equal(t, actual.Passport.Get().Id, dto.Passport.Get())
	assert.False(t, dto.DriverLicense.Defined())

	model, err := dto.ToModel(licenseResolver(), passportResolver())
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var viaJSON physicalid.PhysicalID
	assert.NoError(t, json.Unmarshal(raw, &viaJSON))
	assert.Equal(t, actual, viaJSON)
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

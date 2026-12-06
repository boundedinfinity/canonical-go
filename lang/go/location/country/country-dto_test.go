package country_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validDto() country.CountryDto {
	return country.CountryDto{
		Id:      id.MustParse("b12e7628-35b0-4ae5-b2d9-0f34f4828229"),
		Name:    "Republic of Korea",
		Aliases: optioner.Some([]string{"South Korea"}),
		Iso3166: "KR",
	}
}

func Test_CountryDto_Validate(t *testing.T) {
	tcs := []struct {
		name   string
		mutate func(*country.CountryDto)
		errs   []error
	}{
		{name: "valid", mutate: func(*country.CountryDto) {}},
		{name: "no aliases", mutate: func(d *country.CountryDto) { d.Aliases = optioner.None[[]string]() }},
		{name: "zero id", mutate: func(d *country.CountryDto) { d.Id = id.ID{} }, errs: []error{country.ErrId}},
		{name: "name empty", mutate: func(d *country.CountryDto) { d.Name = "" }, errs: []error{country.ErrName}},
		{name: "present but empty aliases", mutate: func(d *country.CountryDto) { d.Aliases = optioner.Some([]string{}) }, errs: []error{country.ErrAliases}},
		{name: "iso-3166 empty", mutate: func(d *country.CountryDto) { d.Iso3166 = "" }, errs: []error{country.ErrIso3166}},
		{name: "iso-3166 lowercase", mutate: func(d *country.CountryDto) { d.Iso3166 = "kr" }, errs: []error{country.ErrIso3166}},
		{name: "iso-3166 alpha-3", mutate: func(d *country.CountryDto) { d.Iso3166 = "KOR" }, errs: []error{country.ErrIso3166}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			dto := validDto()
			tc.mutate(&dto)
			err := dto.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			assert.ErrorIs(tt, err, country.ErrInvalid)

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_CountryDto_ToModel(t *testing.T) {
	errMissing := errors.New("missing")
	none := resolver.Func[string, iso3166.CountryCode](func(string) (iso3166.CountryCode, error) {
		return iso3166.CountryCode{}, errMissing
	})
	invalidCode := resolver.Func[string, iso3166.CountryCode](func(string) (iso3166.CountryCode, error) {
		return iso3166.CountryCode{Alpha2: "KR"}, nil
	})

	t.Run("resolves", func(tt *testing.T) {
		actual, err := validDto().ToModel(iso3166.CountryCodes)
		require.NoError(tt, err)
		assert.Equal(tt, korea(tt), actual.Iso3166)
		assert.Equal(tt, validDto(), actual.ToDto(), "round-trips through ToDto")
	})

	t.Run("unknown code", func(tt *testing.T) {
		dto := validDto()
		dto.Iso3166 = "ZZ"
		_, err := dto.ToModel(iso3166.CountryCodes)
		assert.ErrorIs(tt, err, resolver.ErrResolve)
		assert.ErrorIs(tt, err, iso3166.ErrNotFound)
	})

	t.Run("resolver error", func(tt *testing.T) {
		_, err := validDto().ToModel(none)
		assert.ErrorIs(tt, err, resolver.ErrResolve)
		assert.ErrorIs(tt, err, errMissing)
	})

	t.Run("nil resolver", func(tt *testing.T) {
		_, err := validDto().ToModel(nil)
		assert.ErrorIs(tt, err, resolver.ErrNoResolver)
	})

	t.Run("invalid dto", func(tt *testing.T) {
		dto := validDto()
		dto.Name = ""
		_, err := dto.ToModel(iso3166.CountryCodes)
		assert.ErrorIs(tt, err, country.ErrName)
	})

	t.Run("invalid resolved code", func(tt *testing.T) {
		_, err := validDto().ToModel(invalidCode)
		assert.ErrorIs(tt, err, country.ErrIso3166)
	})
}

func Test_CountryDto_JSON(t *testing.T) {
	original := validDto()

	data, err := json.Marshal(original)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Republic of Korea","aliases":["South Korea"],"iso-3166":"KR"}`, string(data))

	var decoded country.CountryDto
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original, decoded)

	t.Run("null is a no-op", func(tt *testing.T) {
		kept := original
		require.NoError(tt, json.Unmarshal([]byte("null"), &kept))
		assert.Equal(tt, original, kept)
	})

	t.Run("invalid leaves the receiver untouched", func(tt *testing.T) {
		kept := original
		err := json.Unmarshal([]byte(`{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"n","iso-3166":"kr"}`), &kept)
		assert.ErrorIs(tt, err, country.ErrIso3166)
		assert.Equal(tt, original, kept)
	})

	t.Run("malformed", func(tt *testing.T) {
		var d country.CountryDto
		assert.Error(tt, json.Unmarshal([]byte(`{"name":1}`), &d))
	})
}

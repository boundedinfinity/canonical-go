package iso_3166_2_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ISO31662Dto_Validate(t *testing.T) {
	tcs := []struct {
		name   string
		modify func(iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto
		errs   []error
	}{
		{
			name:   "valid",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { return dto },
		},
		{
			name: "valid with every optional field",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.Category = optioner.Some("state")
				dto.Parent = optioner.Some("US-AK")
				dto.AlternateCode = optioner.Some("USAL")
				dto.PreviousCode = optioner.Some("US-A1")
				return dto
			},
		},
		{
			name:   "code empty",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Code = ""; return dto },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "code missing a hyphen",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Code = "USAL"; return dto },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "code not in the data",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Code = "US-ZZ"; return dto },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "country lowercase",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Country = "us"; return dto },
			errs:   []error{iso_3166_2.ErrCountry, iso_3166_2.ErrCountryMismatch},
		},
		{
			name:   "country is not the code's prefix",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Country = "CA"; return dto },
			errs:   []error{iso_3166_2.ErrCountryMismatch},
		},
		{
			name:   "name empty",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Name = ""; return dto },
			errs:   []error{iso_3166_2.ErrName},
		},
		{
			name:   "name is not the data name",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto { dto.Name = "Alaska"; return dto },
			errs:   []error{iso_3166_2.ErrName},
		},
		{
			name: "category empty",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.Category = optioner.Some("")
				return dto
			},
			errs: []error{iso_3166_2.ErrCategory},
		},
		{
			name: "parent without a hyphen",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.Parent = optioner.Some("USAK")
				return dto
			},
			errs: []error{iso_3166_2.ErrParent},
		},
		{
			name: "parent in a different country",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.Parent = optioner.Some("CA-ON")
				return dto
			},
			errs: []error{iso_3166_2.ErrParentCountry},
		},
		{
			name: "parent is itself",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.Parent = optioner.Some("US-AL")
				return dto
			},
			errs: []error{iso_3166_2.ErrParentSelf},
		},
		{
			name: "alternate code longer than 10",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.AlternateCode = optioner.Some("US-ALABAMA1")
				return dto
			},
			errs: []error{iso_3166_2.ErrAlternateCode},
		},
		{
			name: "previous code lowercase",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.PreviousCode = optioner.Some("us-al")
				return dto
			},
			errs: []error{iso_3166_2.ErrPreviousCode},
		},
		{
			name: "reports every failure",
			modify: func(dto iso_3166_2.ISO31662Dto) iso_3166_2.ISO31662Dto {
				dto.Code = ""
				dto.Country = ""
				dto.Name = ""
				dto.Category = optioner.Some("")
				dto.Parent = optioner.Some("nope")
				dto.AlternateCode = optioner.Some("")
				dto.PreviousCode = optioner.Some("nope")
				return dto
			},
			errs: []error{
				iso_3166_2.ErrCode,
				iso_3166_2.ErrCountry,
				iso_3166_2.ErrCountryMismatch,
				iso_3166_2.ErrName,
				iso_3166_2.ErrCategory,
				iso_3166_2.ErrParent,
				iso_3166_2.ErrParentCountry,
				iso_3166_2.ErrAlternateCode,
				iso_3166_2.ErrPreviousCode,
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.modify(validDto()).Validate()

			if len(tc.errs) > 0 {
				require.Error(tt, actual)
				assert.ErrorIs(tt, actual, iso_3166_2.ErrInvalidISO31662)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, actual, e)
				}

				return
			}

			assert.NoError(tt, actual)
		})
	}
}

func Test_ISO31662Dto_JSON(t *testing.T) {
	dto := validDto()
	dto.Category = optioner.Some("state")
	dto.Parent = optioner.Some("US-AK")

	encoded, err := json.Marshal(dto)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "`+dto.Id.String()+`",
		"code": "US-AL",
		"country": "US",
		"name": "Alabama",
		"category": "state",
		"parent": "US-AK"
	}`, string(encoded))

	var decoded iso_3166_2.ISO31662Dto
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.Equal(t, dto, decoded)
}

func Test_ISO31662Dto_UnmarshalJSON(t *testing.T) {
	t.Run("null leaves the receiver unchanged", func(tt *testing.T) {
		dto := validDto()
		before := dto
		require.NoError(tt, json.Unmarshal([]byte("null"), &dto))
		assert.Equal(tt, before, dto)
	})

	t.Run("invalid leaves the receiver unchanged", func(tt *testing.T) {
		dto := validDto()
		before := dto
		err := json.Unmarshal([]byte(`{"code":"US-ZZ","country":"US","name":"Alabama"}`), &dto)
		assert.ErrorIs(tt, err, iso_3166_2.ErrCode)
		assert.Equal(tt, before, dto)
	})

	t.Run("valid replaces the receiver", func(tt *testing.T) {
		dto := validDto()
		next := iso_3166_2.ISO31662Dto{Id: id.Random(), Code: "US-AK", Country: "US", Name: "Alaska"}
		encoded, err := json.Marshal(next)
		require.NoError(tt, err)
		require.NoError(tt, json.Unmarshal(encoded, &dto))
		assert.Equal(tt, next, dto)
	})
}

func Test_ISO31662_ToDto(t *testing.T) {
	iso := alabama(t)
	iso.Category = optioner.Some("state")
	iso.Parent = optioner.Some(iso_3166_2.ISO31662{
		Id:      id.Random(),
		Code:    "US-AK",
		Country: country(t, "US"),
		Name:    "Alaska",
	})
	iso.AlternateCode = optioner.Some("USAL")
	iso.PreviousCode = optioner.Some("US-A1")

	dto := iso.ToDto()

	assert.Equal(t, iso.Id, dto.Id)
	assert.Equal(t, "US-AL", dto.Code)
	assert.Equal(t, "US", dto.Country)
	assert.Equal(t, "Alabama", dto.Name)
	assert.Equal(t, optioner.Some("state"), dto.Category)
	assert.Equal(t, optioner.Some("US-AK"), dto.Parent)
	assert.Equal(t, optioner.Some("USAL"), dto.AlternateCode)
	assert.Equal(t, optioner.Some("US-A1"), dto.PreviousCode)
	assert.NoError(t, dto.Validate())
}

func Test_ISO31662Dto_ToModel(t *testing.T) {
	dto := validDto()
	dto.Category = optioner.Some("state")

	actual, err := dto.ToModel(iso_3166.CountryCodes, iso_3166_2.ISOs)
	require.NoError(t, err)

	assert.Equal(t, dto.Id, actual.Id)
	assert.Equal(t, "US-AL", actual.Code)
	assert.Equal(t, "United States of America", actual.Country.ShortName)
	assert.Equal(t, "Alabama", actual.Name)
	assert.Equal(t, optioner.Some("state"), actual.Category)
	assert.False(t, actual.Parent.Defined())
	assert.NoError(t, actual.Validate())
}

func Test_ISO31662Dto_ToModel_with_parent(t *testing.T) {
	dto := validDto()
	dto.Parent = optioner.Some("US-AK")

	actual, err := dto.ToModel(iso_3166.CountryCodes, iso_3166_2.ISOs)
	require.NoError(t, err)

	require.True(t, actual.Parent.Defined())
	assert.Equal(t, "US-AK", actual.Parent.Get().Code)
	assert.Equal(t, "Alaska", actual.Parent.Get().Name)
	assert.NoError(t, actual.Validate())

	roundTripped, err := actual.ToDto().ToModel(iso_3166.CountryCodes, iso_3166_2.ISOs)
	require.NoError(t, err)
	assert.Equal(t, actual, roundTripped)
}

func Test_ISO31662Dto_ToModel_invalid_dto(t *testing.T) {
	dto := validDto()
	dto.Code = "US-ZZ"

	_, err := dto.ToModel(iso_3166.CountryCodes, iso_3166_2.ISOs)
	assert.ErrorIs(t, err, iso_3166_2.ErrCode)
}

func Test_ISO31662Dto_ToModel_resolve_failures(t *testing.T) {
	errNotFound := errors.New("not found")

	failingCountries := resolve.Func[string, iso_3166.ISO3166](func(string) (iso_3166.ISO3166, error) {
		return iso_3166.ISO3166{}, errNotFound
	})

	failingSubdivisions := resolve.Func[string, iso_3166_2.ISO31662](func(string) (iso_3166_2.ISO31662, error) {
		return iso_3166_2.ISO31662{}, errNotFound
	})

	t.Run("country not found", func(tt *testing.T) {
		_, err := validDto().ToModel(failingCountries, iso_3166_2.ISOs)
		require.Error(tt, err)
		assert.ErrorIs(tt, err, resolve.ErrResolve)
		assert.ErrorIs(tt, err, errNotFound)
	})

	t.Run("nil countries resolver", func(tt *testing.T) {
		_, err := validDto().ToModel(nil, iso_3166_2.ISOs)
		require.Error(tt, err)
		assert.ErrorIs(tt, err, resolve.ErrResolve)
		assert.ErrorIs(tt, err, resolve.ErrNoResolver)
	})

	t.Run("parent not found", func(tt *testing.T) {
		dto := validDto()
		dto.Parent = optioner.Some("US-ZZ")

		_, err := dto.ToModel(iso_3166.CountryCodes, failingSubdivisions)
		require.Error(tt, err)
		assert.ErrorIs(tt, err, resolve.ErrResolve)
		assert.ErrorIs(tt, err, errNotFound)
	})

	t.Run("parent with a nil subdivisions resolver", func(tt *testing.T) {
		dto := validDto()
		dto.Parent = optioner.Some("US-AK")

		_, err := dto.ToModel(iso_3166.CountryCodes, nil)
		require.Error(tt, err)
		assert.ErrorIs(tt, err, resolve.ErrResolve)
		assert.ErrorIs(tt, err, resolve.ErrNoResolver)
	})

	t.Run("no parent needs no subdivisions resolver", func(tt *testing.T) {
		_, err := validDto().ToModel(iso_3166.CountryCodes, nil)
		assert.NoError(tt, err)
	})
}

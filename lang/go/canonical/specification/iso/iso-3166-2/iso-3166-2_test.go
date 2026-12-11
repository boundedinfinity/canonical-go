package iso_3166_2_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_NewISO31662(t *testing.T) {
	tcs := []struct {
		name    string
		code    string
		country string
		cname   string
		errs    []error
	}{
		{name: "valid", code: "US-AL", country: "US", cname: "Alabama"},
		{name: "valid with digits", code: "AD-02", country: "AD", cname: "Canillo"},
		{name: "code empty", code: "", country: "US", cname: "Alabama", errs: []error{iso_3166_2.ErrCode}},
		{name: "code without hyphen", code: "USAL", country: "US", cname: "Alabama", errs: []error{iso_3166_2.ErrCode}},
		{name: "code lowercase", code: "us-al", country: "US", cname: "Alabama", errs: []error{iso_3166_2.ErrCode}},
		{name: "code too long", code: "US-ABCD", country: "US", cname: "Alabama", errs: []error{iso_3166_2.ErrCode}},
		{name: "code not in data", code: "US-ZZ", country: "US", cname: "Alabama", errs: []error{iso_3166_2.ErrCode}},
		{name: "country zero", code: "US-AL", cname: "Alabama", errs: []error{iso_3166_2.ErrCountry}},
		{name: "name empty", code: "US-AL", country: "US", errs: []error{iso_3166_2.ErrName}},
		{name: "name not the data name", code: "US-AL", country: "US", cname: "Alaska", errs: []error{iso_3166_2.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			var c iso_3166.ISO3166

			if tc.country != "" {
				c = country(tt, tc.country)
			}

			actual, err := iso_3166_2.NewISO31662(tc.code, c, tc.cname)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, iso_3166_2.ErrInvalidISO31662)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				assert.Equal(tt, iso_3166_2.ISO31662{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.code, actual.Code)
			assert.Equal(tt, tc.cname, actual.Name)
			assert.False(tt, actual.Id.IsZero())
		})
	}
}

func Test_MustNewISO31662_panics(t *testing.T) {
	assert.Panics(t, func() {
		iso_3166_2.MustNewISO31662("US-ZZ", country(t, "US"), "Alabama")
	})
}

func Test_ISO31662_Validate(t *testing.T) {
	us := country(t, "US")
	ca := country(t, "CA")

	tcs := []struct {
		name   string
		modify func(iso_3166_2.ISO31662) iso_3166_2.ISO31662
		errs   []error
	}{
		{
			name:   "valid",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { return iso },
		},
		{
			name: "valid with every optional field",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Category = optioner.Some("state")
				iso.Parent = optioner.Some(iso_3166_2.ISO31662{Id: id.Random(), Code: "US-AK", Country: us, Name: "Alaska"})
				iso.AlternateCode = optioner.Some("USAL")
				iso.PreviousCode = optioner.Some("US-A1")
				return iso
			},
		},
		{
			name:   "code empty",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Code = ""; return iso },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "code lowercase",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Code = "us-al"; return iso },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "code without hyphen",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Code = "USAL"; return iso },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "code four characters after the hyphen",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Code = "US-ABCD"; return iso },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "code not in iso-3166-2.json",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Code = "US-ZZ"; return iso },
			errs:   []error{iso_3166_2.ErrCode},
		},
		{
			name:   "country empty",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Country = iso_3166.ISO3166{}; return iso },
			errs:   []error{iso_3166_2.ErrCountry, iso_3166_2.ErrCountryMismatch},
		},
		{
			name:   "code does not start with the country",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Country = ca; return iso },
			errs:   []error{iso_3166_2.ErrCountryMismatch},
		},
		{
			name:   "name empty",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Name = ""; return iso },
			errs:   []error{iso_3166_2.ErrName},
		},
		{
			name: "name longer than 100",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Name = "Alaska" + strings.Repeat("x", 100)
				return iso
			},
			errs: []error{iso_3166_2.ErrName},
		},
		{
			name:   "name is not the entry's name",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 { iso.Name = "Alaska"; return iso },
			errs:   []error{iso_3166_2.ErrName},
		},
		{
			name: "category empty",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Category = optioner.Some("")
				return iso
			},
			errs: []error{iso_3166_2.ErrCategory},
		},
		{
			name: "category longer than 50",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Category = optioner.Some(strings.Repeat("é", 51))
				return iso
			},
			errs: []error{iso_3166_2.ErrCategory},
		},
		{
			name: "category of 50 runes",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Category = optioner.Some(strings.Repeat("é", 50))
				return iso
			},
		},
		{
			name: "alternate code empty",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.AlternateCode = optioner.Some("")
				return iso
			},
			errs: []error{iso_3166_2.ErrAlternateCode},
		},
		{
			name: "alternate code longer than 10",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.AlternateCode = optioner.Some("US-ALABAMA1")
				return iso
			},
			errs: []error{iso_3166_2.ErrAlternateCode},
		},
		{
			name: "alternate code of 10 runes",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.AlternateCode = optioner.Some(strings.Repeat("é", 10))
				return iso
			},
		},
		{
			name: "previous code without a hyphen",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.PreviousCode = optioner.Some("USAL")
				return iso
			},
			errs: []error{iso_3166_2.ErrPreviousCode},
		},
		{
			name: "previous code lowercase",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.PreviousCode = optioner.Some("us-al")
				return iso
			},
			errs: []error{iso_3166_2.ErrPreviousCode},
		},
		{
			name: "parent in a different country",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Parent = optioner.Some(iso_3166_2.ISO31662{Id: id.Random(), Code: "CA-ON", Country: ca, Name: "Ontario"})
				return iso
			},
			errs: []error{iso_3166_2.ErrParentCountry},
		},
		{
			name: "parent is itself",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				self := iso
				iso.Parent = optioner.Some(self)
				return iso
			},
			errs: []error{iso_3166_2.ErrParentSelf},
		},
		{
			name: "parent chain cycles",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				alaska := iso_3166_2.ISO31662{Id: id.Random(), Code: "US-AK", Country: us, Name: "Alaska"}
				alaska.Parent = optioner.Some(iso)
				iso.Parent = optioner.Some(alaska)
				return iso
			},
			errs: []error{iso_3166_2.ErrParentCycle},
		},
		{
			name: "reports every failure",
			modify: func(iso iso_3166_2.ISO31662) iso_3166_2.ISO31662 {
				iso.Code = ""
				iso.Country = iso_3166.ISO3166{}
				iso.Name = ""
				iso.Category = optioner.Some("")
				iso.AlternateCode = optioner.Some("")
				iso.PreviousCode = optioner.Some("nope")
				return iso
			},
			errs: []error{
				iso_3166_2.ErrCode,
				iso_3166_2.ErrCountry,
				iso_3166_2.ErrCountryMismatch,
				iso_3166_2.ErrName,
				iso_3166_2.ErrCategory,
				iso_3166_2.ErrAlternateCode,
				iso_3166_2.ErrPreviousCode,
			},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.modify(alabama(tt)).Validate()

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

func Test_ISO31662_JSON(t *testing.T) {
	us := country(t, "US")

	iso := iso_3166_2.ISO31662{
		Id:      id.Random(),
		Code:    "US-AL",
		Country: us,
		Name:    "Alabama",
	}

	encoded, err := json.Marshal(iso)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "`+iso.Id.String()+`",
		"code": "US-AL",
		"country": {
			"id": "`+us.Id.String()+`",
			"alpha-2-code": "US",
			"alpha-3-code": "USA",
			"numeric-code": "840",
			"short-name": "United States of America",
			"independent": true
		},
		"name": "Alabama"
	}`, string(encoded))

	iso.Category = optioner.Some("state")
	iso.Parent = optioner.Some(iso_3166_2.ISO31662{Id: id.Random(), Code: "US-AK", Country: us, Name: "Alaska"})
	iso.AlternateCode = optioner.Some("USAL")
	iso.PreviousCode = optioner.Some("US-A1")

	encoded, err = json.Marshal(iso)
	require.NoError(t, err)

	var decoded iso_3166_2.ISO31662
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	assert.Equal(t, iso, decoded)

	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &keys))
	assert.Contains(t, keys, "alternate-code")
	assert.Contains(t, keys, "previous-code")
	assert.Contains(t, keys, "parent")
	assert.NotContains(t, keys, "alternatecode")
}

func Test_ISO31662_UnmarshalJSON(t *testing.T) {
	us := country(t, "US")

	t.Run("null leaves the receiver unchanged", func(tt *testing.T) {
		iso := alabama(tt)
		before := iso
		require.NoError(tt, json.Unmarshal([]byte("null"), &iso))
		assert.Equal(tt, before, iso)
	})

	t.Run("invalid leaves the receiver unchanged", func(tt *testing.T) {
		iso := alabama(tt)
		before := iso
		err := json.Unmarshal([]byte(`{"code":"US-ZZ","country":{"alpha-2-code":"US","alpha-3-code":"USA","numeric-code":"840","short-name":"United States of America","independent":true},"name":"Alabama"}`), &iso)
		assert.ErrorIs(tt, err, iso_3166_2.ErrCode)
		assert.Equal(tt, before, iso)
	})

	t.Run("valid replaces the receiver", func(tt *testing.T) {
		iso := alabama(tt)
		alaska := iso_3166_2.ISO31662{
			Id:      id.Random(),
			Code:    "US-AK",
			Country: us,
			Name:    "Alaska",
		}
		encoded, err := json.Marshal(alaska)
		require.NoError(tt, err)
		require.NoError(tt, json.Unmarshal(encoded, &iso))
		assert.Equal(tt, alaska, iso)
	})

	t.Run("not json", func(tt *testing.T) {
		var iso iso_3166_2.ISO31662
		assert.Error(tt, json.Unmarshal([]byte("nope"), &iso))
	})
}

func Test_data_loads(t *testing.T) {
	all := iso_3166_2.ISOs.All()
	require.Len(t, all, 3379)

	assert.Equal(t, "AD-02", all[0].Code)
	assert.Equal(t, "ZW-MW", all[len(all)-1].Code)

	var source []struct {
		Code   string `json:"code"`
		Parent string `json:"parent"`
	}

	raw, err := os.ReadFile("iso-3166-2.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &source))
	require.Len(t, source, len(all))

	seenCodes := map[string]bool{}
	seenIds := map[id.ID]bool{}

	for i, iso := range all {
		assert.Equal(t, source[i].Code, iso.Code, "file order is kept")

		assert.False(t, seenCodes[iso.Code], "repeated code %q", iso.Code)
		seenCodes[iso.Code] = true

		assert.False(t, iso.Id.IsZero(), "%q has no id", iso.Code)
		assert.False(t, seenIds[iso.Id], "repeated id %s", iso.Id)
		seenIds[iso.Id] = true

		country, err := iso_3166.CountryCodes.Resolve(iso.Country.Alpha2Code)
		require.NoError(t, err, iso.Code)
		assert.Equal(t, country, iso.Country, iso.Code)

		if iso.Parent.Defined() {
			parent := iso.Parent.Get()

			assert.Equal(t, iso.Code, parent.Code, "a parent is never the entry itself")
			assert.Equal(t, iso.Country.Alpha2Code, parent.Country.Alpha2Code, "a parent is in the same country")

			found, ok := iso_3166_2.ISOs.ByCode(parent.Code)
			assert.True(t, ok, "parent %q resolves", parent.Code)
			assert.Equal(t, found.Code, parent.Code)
		}
	}
}

func Test_ISOs_ByCode(t *testing.T) {
	tcs := []struct {
		term     string
		expected string
	}{
		{term: "US-AL", expected: "US-AL"},
		{term: "us-al", expected: "US-AL"},
		{term: "USAL", expected: "US-AL"},
		{term: "usal", expected: "US-AL"},
		{term: "AD-02", expected: "AD-02"},
		{term: "ad02", expected: "AD-02"},
		{term: "US-ZZ"},
		{term: "Alabama"},
		{term: ""},
	}

	for _, tc := range tcs {
		t.Run(tc.term, func(tt *testing.T) {
			actual, ok := iso_3166_2.ISOs.ByCode(tc.term)

			if tc.expected == "" {
				assert.False(tt, ok)
				assert.Equal(tt, iso_3166_2.ISO31662{}, actual)
				return
			}

			assert.True(tt, ok)
			assert.Equal(tt, tc.expected, actual.Code)
		})
	}
}

func Test_ISOs_All_returns_a_copy(t *testing.T) {
	all := iso_3166_2.ISOs.All()
	all[0].Name = "changed"

	assert.Equal(t, "Canillo", iso_3166_2.ISOs.All()[0].Name)
}

func Test_ISOs_Resolve(t *testing.T) {
	actual, err := iso_3166_2.ISOs.Resolve("US-AL")
	require.NoError(t, err)
	assert.Equal(t, "Alabama", actual.Name)

	_, err = iso_3166_2.ISOs.Resolve("US-ZZ")
	assert.ErrorIs(t, err, iso_3166_2.ErrNotFound)
}

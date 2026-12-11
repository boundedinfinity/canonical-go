package ieee_260_1_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	ieee_260_1 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_NewIEEE2601(t *testing.T) {
	tcs := []struct {
		label    string
		uname    string
		symbol   string
		quantity string
		errs     []error
	}{
		{label: "valid", uname: "pound", symbol: "lb", quantity: "mass"},
		{label: "another quantity", uname: "volt", symbol: "V", quantity: "voltage"},
		{label: "name max", uname: strings.Repeat("a", 50), symbol: "lb", quantity: "mass"},
		{label: "name max runes", uname: strings.Repeat("é", 50), symbol: "lb", quantity: "mass"},
		{label: "symbol max", uname: "pound", symbol: strings.Repeat("a", 10), quantity: "mass"},
		{label: "name empty", uname: "", symbol: "lb", quantity: "mass", errs: []error{ieee_260_1.ErrName}},
		{label: "name too long", uname: strings.Repeat("a", 51), symbol: "lb", quantity: "mass", errs: []error{ieee_260_1.ErrName}},
		{label: "symbol empty", uname: "ounce", symbol: "", quantity: "mass", errs: []error{ieee_260_1.ErrSymbol}},
		{label: "symbol too long", uname: "pound", symbol: strings.Repeat("a", 11), quantity: "mass", errs: []error{ieee_260_1.ErrSymbol}},
		{label: "quantity empty", uname: "pound", symbol: "lb", quantity: "", errs: []error{ieee_260_1.ErrQuantity}},
		{label: "quantity unknown", uname: "pound", symbol: "lb", quantity: "time", errs: []error{ieee_260_1.ErrQuantity}},
		{
			label: "reports every failure",
			errs:  []error{ieee_260_1.ErrName, ieee_260_1.ErrSymbol, ieee_260_1.ErrQuantity},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.label, func(tt *testing.T) {
			actual, err := ieee_260_1.NewIEEE2601(tc.uname, tc.symbol, tc.quantity)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, ieee_260_1.ErrInvalidIEEE2601)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, ieee_260_1.IEEE2601{}, actual)
				return
			}

			require.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.uname, actual.Name)
			assert.Equal(tt, tc.symbol, actual.Symbol)
			assert.Equal(tt, tc.quantity, actual.Quantity)
		})
	}
}

func Test_IEEE2601_JSON(t *testing.T) {
	input := ieee_260_1.IEEE2601{
		Id:       id.Random(),
		Name:     "pound",
		Symbol:   "lb",
		Quantity: "mass",
	}

	data, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+input.Id.String()+`","name":"pound","symbol":"lb","quantity":"mass"}`, string(data))

	var actual ieee_260_1.IEEE2601
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_IEEE2601_UnmarshalJSON_invalid(t *testing.T) {
	tcs := []struct {
		label string
		input string
		errs  []error
	}{
		{
			label: "bad quantity",
			input: `{"id":"f47ac10b-58cc-4372-a567-0e02b2c3d479","name":"pound","symbol":"lb","quantity":"time"}`,
			errs:  []error{ieee_260_1.ErrQuantity},
		},
		{
			label: "not an object",
			input: `[]`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.label, func(tt *testing.T) {
			var actual ieee_260_1.IEEE2601
			err := json.Unmarshal([]byte(tc.input), &actual)

			if len(tc.errs) == 0 {
				assert.Error(tt, err)
				return
			}

			assert.ErrorIs(tt, err, ieee_260_1.ErrInvalidIEEE2601)
			for _, e := range tc.errs {
				assert.ErrorIs(tt, err, e)
			}
			assert.Equal(tt, ieee_260_1.IEEE2601{}, actual)
		})
	}
}

func Test_IEEE2601_UnmarshalJSON_null(t *testing.T) {
	unit := ieee_260_1.MustNewIEEE2601("pound", "lb", "mass")

	require.NoError(t, json.Unmarshal([]byte(`null`), &unit))
	assert.Equal(t, "pound", unit.Name)
}

func Test_IEEE2601Dto(t *testing.T) {
	unit := ieee_260_1.MustNewIEEE2601("pound", "lb", "mass")
	dto := unit.ToDto()

	assert.Equal(t, unit.Id, dto.Id)
	require.NoError(t, dto.Validate())

	model, err := dto.ToModel()
	require.NoError(t, err)
	assert.Equal(t, unit, model)

	bad := dto
	bad.Quantity = "time"
	err = bad.Validate()
	assert.ErrorIs(t, err, ieee_260_1.ErrInvalidIEEE2601)
	assert.ErrorIs(t, err, ieee_260_1.ErrQuantity)
}

func Test_IEEE2601Dto_JSON(t *testing.T) {
	dto := ieee_260_1.MustNewIEEE2601("pound", "lb", "mass").ToDto()

	data, err := json.Marshal(dto)
	require.NoError(t, err)

	var actual ieee_260_1.IEEE2601Dto
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	var invalid ieee_260_1.IEEE2601Dto
	assert.Error(t, json.Unmarshal([]byte(`{"name":"pound","symbol":"lb","quantity":"time"}`), &invalid))
}

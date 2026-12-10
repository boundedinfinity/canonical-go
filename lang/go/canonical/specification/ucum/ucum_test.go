package ucum_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T {
	return &v
}

// pound is the valid "[lb_av]" entry of the data set.
func pound() ucum.UCUM {
	return ucum.MustNewUCUM("[lb_av]", "[LB_AV]", "pound", nil, "lb", "mass", "avoirdupois", false, ptr(0.45359237), "", nil)
}

// degree is the valid "deg" entry of the data set.
func degree() ucum.UCUM {
	return ucum.MustNewUCUM("deg", "DEG", "degree", nil, "°", "angle", "iso1000", false, nil, "1/180", ptr(true))
}

func Test_NewUCUM(t *testing.T) {
	tcs := []struct {
		label               string
		code                string
		caseInsensitiveCode string
		name                string
		aliases             []string
		printSymbol         string
		quantity            string
		class               string
		metric              bool
		siValue             *float64
		siRatio             string
		piMultiple          *bool
		errs                []error
	}{
		{
			label: "si value", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
		},
		{
			label: "si ratio", code: "[ft_us]", caseInsensitiveCode: "[FT_US]", name: "foot",
			quantity: "length", class: "us-lengths", siRatio: "1200/3937",
		},
		{
			label: "pi multiple", code: "deg", caseInsensitiveCode: "DEG", name: "degree",
			printSymbol: "°", quantity: "angle", class: "iso1000", siRatio: "1/180", piMultiple: ptr(true),
		},
		{
			label: "code empty", caseInsensitiveCode: "X", name: "n", quantity: "mass", class: "si",
			siValue: ptr(1.0), errs: []error{ucum.ErrCode},
		},
		{
			label: "code too long", code: strings.Repeat("a", 21), caseInsensitiveCode: "X", name: "n",
			quantity: "mass", class: "si", siValue: ptr(1.0), errs: []error{ucum.ErrCode},
		},
		{
			label: "code is case-sensitive", code: "[LB_AV]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrCode},
		},
		{
			label: "case-insensitive code too long", code: "[lb_av]", caseInsensitiveCode: strings.Repeat("A", 21),
			name: "pound", printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrCaseInsensitiveCode},
		},
		{
			label: "case-insensitive code does not match", code: "[lb_av]", caseInsensitiveCode: "[lb_av]",
			name: "pound", printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrCaseInsensitiveCode},
		},
		{
			label: "name too long", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: strings.Repeat("a", 51),
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrName},
		},
		{
			label: "name does not match", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound mass",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrName},
		},
		{
			label: "aliases do not match", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			aliases: []string{"pound av"}, printSymbol: "lb", quantity: "mass", class: "avoirdupois",
			siValue: ptr(0.45359237), errs: []error{ucum.ErrAliases},
		},
		{
			label: "alias too long", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			aliases: []string{strings.Repeat("a", 51)}, printSymbol: "lb", quantity: "mass", class: "avoirdupois",
			siValue: ptr(0.45359237), errs: []error{ucum.ErrAliases},
		},
		{
			label: "print symbol too long", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: strings.Repeat("a", 11), quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrPrintSymbol},
		},
		{
			label: "print symbol does not match", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lbs", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrPrintSymbol},
		},
		{
			label: "quantity not one of", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "time", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrQuantity},
		},
		{
			label: "quantity does not match", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "length", class: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrQuantity},
		},
		{
			label: "class not one of", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "imperial", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrClass},
		},
		{
			label: "class does not match", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "troy", siValue: ptr(0.45359237),
			errs: []error{ucum.ErrClass},
		},
		{
			label: "metric does not match", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", metric: true, siValue: ptr(0.45359237),
			errs: []error{ucum.ErrMetric},
		},
		{
			label: "si value negative", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(-1.0),
			errs: []error{ucum.ErrSIValue},
		},
		{
			label: "si ratio malformed", code: "[ft_us]", caseInsensitiveCode: "[FT_US]", name: "foot",
			quantity: "length", class: "us-lengths", siRatio: "1200/0", errs: []error{ucum.ErrSIRatio},
		},
		{
			label: "pi multiple does not match", code: "deg", caseInsensitiveCode: "DEG", name: "degree",
			printSymbol: "°", quantity: "angle", class: "iso1000", siRatio: "1/180", errs: []error{ucum.ErrPiMultiple},
		},
		{
			label: "both si equivalents", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois", siValue: ptr(0.45359237), siRatio: "1200/3937",
			errs: []error{ucum.ErrSIRatio, ucum.ErrSIEquivalent},
		},
		{
			label: "neither si equivalent", code: "[lb_av]", caseInsensitiveCode: "[LB_AV]", name: "pound",
			printSymbol: "lb", quantity: "mass", class: "avoirdupois",
			errs: []error{ucum.ErrSIValue, ucum.ErrSIEquivalent},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.label, func(tt *testing.T) {
			actual, err := ucum.NewUCUM(tc.code, tc.caseInsensitiveCode, tc.name, tc.aliases, tc.printSymbol, tc.quantity, tc.class, tc.metric, tc.siValue, tc.siRatio, tc.piMultiple)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, ucum.ErrInvalidUCUM)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, ucum.UCUM{}, actual)
				return
			}

			require.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.code, actual.Code)
			assert.Equal(tt, tc.caseInsensitiveCode, actual.CaseInsensitiveCode)
			assert.Equal(tt, tc.name, actual.Name)
			assert.Equal(tt, optioner.OfSlice(tc.aliases), actual.Aliases)
			assert.Equal(tt, optioner.OfZero(tc.printSymbol), actual.PrintSymbol)
			assert.Equal(tt, tc.quantity, actual.Quantity)
			assert.Equal(tt, tc.class, actual.Class)
			assert.Equal(tt, tc.metric, actual.Metric)
			assert.Equal(tt, optioner.OfPtr(tc.siValue), actual.SIValue)
			assert.Equal(tt, optioner.OfZero(tc.siRatio), actual.SIRatio)
			assert.Equal(tt, optioner.OfPtr(tc.piMultiple), actual.PiMultiple)
		})
	}
}

func Test_UCUM_empty_aliases_is_invalid(t *testing.T) {
	unit := pound()
	unit.Aliases = optioner.Some([]string{})

	err := unit.Validate()
	assert.ErrorIs(t, err, ucum.ErrInvalidUCUM)
	assert.ErrorIs(t, err, ucum.ErrAliases)
}

func Test_UCUM_JSON(t *testing.T) {
	input := degree()

	data, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(t,
		`{"id":"`+input.Id.String()+`","code":"deg","case-insensitive-code":"DEG","name":"degree",`+
			`"print-symbol":"°","quantity":"angle","class":"iso1000","metric":false,"si-ratio":"1/180","pi-multiple":true}`,
		string(data))

	var actual ucum.UCUM
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_UCUM_UnmarshalJSON_null(t *testing.T) {
	unit := pound()

	require.NoError(t, json.Unmarshal([]byte(`null`), &unit))
	assert.Equal(t, "[lb_av]", unit.Code)
}

func Test_UCUM_UnmarshalJSON_invalid(t *testing.T) {
	tcs := []struct {
		label string
		input string
		errs  []error
	}{
		{
			label: "lowercase code",
			input: `{"code":"[LB_AV]","case-insensitive-code":"[LB_AV]","name":"pound","quantity":"mass","class":"avoirdupois","metric":false,"si-value":0.45359237}`,
			errs:  []error{ucum.ErrCode},
		},
		{
			label: "bad si ratio",
			input: `{"code":"[ft_us]","case-insensitive-code":"[FT_US]","name":"foot","quantity":"length","class":"us-lengths","metric":false,"si-ratio":"1200/0"}`,
			errs:  []error{ucum.ErrSIRatio},
		},
		{
			label: "empty aliases",
			input: `{"code":"[lb_av]","case-insensitive-code":"[LB_AV]","name":"pound","aliases":[],"print-symbol":"lb","quantity":"mass","class":"avoirdupois","metric":false,"si-value":0.45359237}`,
			errs:  []error{ucum.ErrAliases},
		},
		{
			label: "si value as string",
			input: `{"code":"[lb_av]","case-insensitive-code":"[LB_AV]","name":"pound","quantity":"mass","class":"avoirdupois","metric":false,"si-value":"0.45359237"}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.label, func(tt *testing.T) {
			var actual ucum.UCUM
			err := json.Unmarshal([]byte(tc.input), &actual)

			if len(tc.errs) == 0 {
				assert.Error(tt, err)
				return
			}

			assert.ErrorIs(tt, err, ucum.ErrInvalidUCUM)
			for _, e := range tc.errs {
				assert.ErrorIs(tt, err, e)
			}
			assert.Equal(tt, ucum.UCUM{}, actual)
		})
	}
}

func Test_UCUMDto(t *testing.T) {
	unit := pound()
	dto := unit.ToDto()

	assert.Equal(t, unit.Id, dto.Id)
	assert.Equal(t, unit.Code, dto.Code)
	require.NoError(t, dto.Validate())

	model, err := dto.ToModel()
	require.NoError(t, err)
	assert.Equal(t, unit, model)

	bad := dto
	bad.Code = "[LB_AV]"
	err = bad.Validate()
	assert.ErrorIs(t, err, ucum.ErrCode)
}

func Test_UCUMDto_JSON(t *testing.T) {
	dto := pound().ToDto()

	data, err := json.Marshal(dto)
	require.NoError(t, err)

	var actual ucum.UCUMDto
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	var invalid ucum.UCUMDto
	assert.Error(t, json.Unmarshal([]byte(`{"code":"[lb_av]","case-insensitive-code":"[LB_AV]","name":"pound","quantity":"mass","class":"avoirdupois","metric":false}`), &invalid))
}

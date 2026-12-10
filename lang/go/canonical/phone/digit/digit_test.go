package digit_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/digit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseDigit(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected digit.Digit
		err      error
	}{
		{name: "zero", input: "0", expected: digit.Digit("0")},
		{name: "seven", input: "7", expected: digit.Digit("7")},
		{name: "nine", input: "9", expected: digit.Digit("9")},
		{name: "lowercase mnemonic", input: "q", expected: digit.Digit("7")},
		{name: "uppercase mnemonic", input: "Q", expected: digit.Digit("7")},
		{name: "first mnemonic", input: "a", expected: digit.Digit("2")},
		{name: "mnemonic z", input: "z", expected: digit.Digit("9")},
		{name: "empty", input: "", err: digit.ErrInvalid},
		{name: "whitespace", input: " ", err: digit.ErrInvalid},
		{name: "two numerals", input: "23", err: digit.ErrInvalid},
		{name: "keypad symbol", input: "#", err: digit.ErrInvalid},
		{name: "star", input: "*", err: digit.ErrInvalid},
		{name: "non-ascii numeral", input: "７", err: digit.ErrInvalid},
		{name: "digit word", input: "seven", err: digit.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := digit.ParseDigit(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
			assert.NoError(tt, actual.Validate())
		})
	}
}

func Test_MustParseDigit(t *testing.T) {
	assert.Equal(t, digit.Digit("7"), digit.MustParseDigit("q"))
	assert.Panics(t, func() { digit.MustParseDigit("") })
}

func Test_Digit_Validate(t *testing.T) {
	for _, d := range digit.Digits {
		assert.NoError(t, d.Validate(), d.String())
	}

	assert.ErrorIs(t, digit.Digit("").Validate(), digit.ErrInvalid)
	assert.ErrorIs(t, digit.Digit("10").Validate(), digit.ErrInvalid)
	assert.ErrorIs(t, digit.Digit("Q").Validate(), digit.ErrInvalid)
}

func Test_Digit_IsZero(t *testing.T) {
	assert.True(t, digit.Digit("").IsZero())
	assert.False(t, digit.Digit("0").IsZero())
}

func Test_Digit_Mnemonics(t *testing.T) {
	assert.Empty(t, digit.Digit("0").Mnemonics())
	assert.Empty(t, digit.Digit("1").Mnemonics())
	assert.Equal(t, []string{"P", "Q", "R", "S"}, digit.Digit("7").Mnemonics())
	assert.Nil(t, digit.Digit("Q").Mnemonics())
}

func Test_Digit_JSON(t *testing.T) {
	data, err := digit.Digit("7").MarshalJSON()
	assert.NoError(t, err)
	assert.Equal(t, `"7"`, string(data))

	var decoded digit.Digit
	assert.NoError(t, decoded.UnmarshalJSON(data))
	assert.Equal(t, digit.Digit("7"), decoded)

	var unchanged digit.Digit = "3"
	assert.NoError(t, unchanged.UnmarshalJSON([]byte("null")))
	assert.Equal(t, digit.Digit("3"), unchanged)

	assert.ErrorIs(t, decoded.UnmarshalJSON([]byte(`"Q"`)), digit.ErrInvalid)
	assert.ErrorIs(t, decoded.UnmarshalJSON([]byte(`"10"`)), digit.ErrInvalid)
	assert.ErrorIs(t, decoded.UnmarshalJSON([]byte(`7`)), digit.ErrInvalid)
}

func Test_Digit_Text(t *testing.T) {
	data, err := digit.Digit("4").MarshalText()
	assert.NoError(t, err)
	assert.Equal(t, "4", string(data))

	var decoded digit.Digit
	assert.NoError(t, decoded.UnmarshalText([]byte("4")))
	assert.Equal(t, digit.Digit("4"), decoded)
	assert.ErrorIs(t, decoded.UnmarshalText([]byte("G")), digit.ErrInvalid)

	_, err = digit.Digit("").MarshalText()
	assert.ErrorIs(t, err, digit.ErrInvalid)
}

func Test_Digit_SQL(t *testing.T) {
	value, err := digit.Digit("5").Value()
	assert.NoError(t, err)
	assert.Equal(t, "5", value)

	var decoded digit.Digit
	assert.NoError(t, decoded.Scan("q"))
	assert.Equal(t, digit.Digit("7"), decoded)
	assert.NoError(t, decoded.Scan([]byte("8")))
	assert.Equal(t, digit.Digit("8"), decoded)
	assert.ErrorIs(t, decoded.Scan(8), digit.ErrInvalid)
	assert.ErrorIs(t, decoded.Scan("xy"), digit.ErrInvalid)
}

func Test_data_loads(t *testing.T) {
	require.Len(t, digit.Digits, 10)

	seen := map[digit.Digit]bool{}

	for i, d := range digit.Digits {
		assert.Equal(t, digit.Digit(string(rune('0'+i))), d)
		assert.NoError(t, d.Validate())
		assert.False(t, seen[d], "duplicate digit %q", d)
		seen[d] = true
	}

	assert.Empty(t, digit.Digits[0].Mnemonics())
	assert.Empty(t, digit.Digits[1].Mnemonics())
	assert.Equal(t, []string{"W", "X", "Y", "Z"}, digit.Digits[9].Mnemonics())
}

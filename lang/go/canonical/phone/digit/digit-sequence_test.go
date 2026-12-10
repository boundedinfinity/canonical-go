package digit_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/digit"
	"github.com/stretchr/testify/assert"
)

func Test_Parse(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
		err      error
	}{
		{name: "empty is allowed", input: "", expected: ""},
		{name: "one digit", input: "0", expected: "0"},
		{name: "keeps leading zeroes", input: "007", expected: "007"},
		{name: "keeps repeats", input: "5555", expected: "5555"},
		{name: "full number", input: "5550100", expected: "5550100"},
		{name: "letters are not digits", input: "12A3", err: digit.ErrInvalid},
		{name: "whitespace", input: "1 2", err: digit.ErrInvalid},
		{name: "keypad symbol", input: "12#", err: digit.ErrInvalid},
		{name: "non-ascii numeral", input: "１２", err: digit.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := digit.Parse(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual.String())
			assert.NoError(tt, actual.Validate())
		})
	}
}

func Test_NewDigitSequence(t *testing.T) {
	sequence, err := digit.NewDigitSequence([]digit.Digit{"1", "2"})
	assert.NoError(t, err)
	assert.Equal(t, "12", sequence.String())

	_, err = digit.NewDigitSequence([]digit.Digit{"1", "x"})
	assert.ErrorIs(t, err, digit.ErrInvalid)

	empty, err := digit.NewDigitSequence(nil)
	assert.NoError(t, err)
	assert.True(t, empty.IsZero())
}

func Test_DigitSequence_Validate(t *testing.T) {
	assert.NoError(t, digit.DigitSequence{}.Validate())
	assert.NoError(t, digit.MustParse("555").Validate())
	assert.ErrorIs(t, digit.DigitSequence{Digits: []digit.Digit{"5", ""}}.Validate(), digit.ErrInvalid)
	assert.ErrorIs(t, digit.DigitSequence{Digits: []digit.Digit{"Q"}}.Validate(), digit.ErrInvalid)
}

func Test_DigitSequence_Text(t *testing.T) {
	data, err := digit.MustParse("0123").MarshalText()
	assert.NoError(t, err)
	assert.Equal(t, "0123", string(data))

	var decoded digit.DigitSequence
	assert.NoError(t, decoded.UnmarshalText([]byte("0123")))
	assert.Equal(t, "0123", decoded.String())

	assert.ErrorIs(t, decoded.UnmarshalText([]byte("01x3")), digit.ErrInvalid)
}

func Test_DigitSequence_JSON(t *testing.T) {
	sequence := digit.MustParse("5550100")

	data, err := json.Marshal(sequence)
	assert.NoError(t, err)
	assert.Equal(t, `"5550100"`, string(data))

	var decoded digit.DigitSequence
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, "5550100", decoded.String())
	assert.Equal(t, sequence.Digits, decoded.Digits)

	var unchanged = digit.MustParse("12")
	assert.NoError(t, json.Unmarshal([]byte("null"), &unchanged))
	assert.Equal(t, "12", unchanged.String())

	assert.Error(t, json.Unmarshal([]byte(`"12a3"`), &decoded))
	assert.Error(t, json.Unmarshal([]byte(`12`), &decoded))
}

package time_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_Age_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.Age
		errs  []error
	}{
		{name: "closed", input: time.Age{Name: "Bronze Age", Range: years(year(-3000), year(-1200))}},
		{name: "no start", input: time.Age{Name: "Prehistoric", Range: years(nil, year(-2500000))}},
		{name: "no end", input: time.Age{Name: "Contemporary Era", Range: years(year(1900), nil)}},
		{
			name:  "empty name",
			input: time.Age{Range: years(year(1), year(2))},
			errs:  []error{time.ErrInvalidAge, time.ErrName},
		},
		{
			name:  "name too long",
			input: time.Age{Name: strings.Repeat("a", 101), Range: years(year(1), year(2))},
			errs:  []error{time.ErrInvalidAge, time.ErrName},
		},
		{
			name:  "invalid range",
			input: time.Age{Name: "Backwards", Range: years(year(2), year(1))},
			errs:  []error{time.ErrInvalidAge, time.ErrRange, time.ErrInvalidYearRange, time.ErrOrder},
		},
		{
			name:  "neither end",
			input: time.Age{Name: "Forever", Range: time.YearRange{}},
			errs:  []error{time.ErrInvalidAge, time.ErrRange, time.ErrUnbounded},
		},
		{
			name:  "every failure is reported",
			input: time.Age{},
			errs:  []error{time.ErrName, time.ErrUnbounded},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_NewAge(t *testing.T) {
	actual, err := time.NewAge("Space Age", years(year(1957), nil))
	assert.NoError(t, err)
	assert.Equal(t, "Space Age", actual.Name)

	_, err = time.NewAge("Space Age", time.YearRange{})
	assert.ErrorIs(t, err, time.ErrUnbounded)

	assert.Panics(t, func() { time.MustNewAge("", years(year(1), year(2))) })
}

func Test_Age_JSON(t *testing.T) {
	expected := time.Age{Name: "Contemporary Era", Range: years(year(1900), nil)}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"name":"Contemporary Era","range":{"start":1900}}`, string(data))

	var actual time.Age
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Forever","range":{}}`), &actual), time.ErrUnbounded)
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Forever"}`), &actual), time.ErrUnbounded, "missing range")
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"","range":{"start":1}}`), &actual), time.ErrName)
	assert.Equal(t, expected, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the value unchanged")
}

func Test_AgeDto(t *testing.T) {
	model := time.Age{Name: "Iron Age", Range: years(year(-1200), year(500))}
	dto := model.ToDto()

	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"name":"Iron Age","range":{"start":-1200,"end":500}}`, string(data))

	var decoded time.AgeDto
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, dto, decoded)

	dto.Name = ""
	assert.ErrorIs(t, dto.Validate(), time.ErrName)

	_, err = dto.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidAge)
}

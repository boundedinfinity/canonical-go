package time_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

var namedDateId = id.MustParse("b12e7628-35b0-4ae5-b2d9-0f34f4828229")

func validNamedDate() time.NamedDate {
	return time.NamedDate{
		Id:           namedDateId,
		Name:         "Date of Birth",
		Abbreviation: optioner.Some("DOB"),
		Date:         time.MustParseDate("2026-11-07"),
	}
}

func Test_NamedDate_Validate(t *testing.T) {
	tcs := []struct {
		name   string
		modify func(*time.NamedDate)
		errs   []error
	}{
		{name: "valid", modify: func(*time.NamedDate) {}},
		{name: "one character name", modify: func(n *time.NamedDate) { n.Name = "X" }},
		{name: "longest name", modify: func(n *time.NamedDate) { n.Name = strings.Repeat("a", 100) }},
		{name: "multibyte name counts runes", modify: func(n *time.NamedDate) { n.Name = strings.Repeat("é", 100) }},
		{name: "no abbreviation", modify: func(n *time.NamedDate) { n.Abbreviation = optioner.None[string]() }},
		{name: "shortest abbreviation", modify: func(n *time.NamedDate) { n.Abbreviation = optioner.Some("BD") }},
		{name: "longest abbreviation", modify: func(n *time.NamedDate) { n.Abbreviation = optioner.Some(strings.Repeat("A", 10)) }},
		{
			name:   "zero id",
			modify: func(n *time.NamedDate) { n.Id = id.Zero },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrId},
		},
		{
			name:   "empty name",
			modify: func(n *time.NamedDate) { n.Name = "" },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrName},
		},
		{
			name:   "name too long",
			modify: func(n *time.NamedDate) { n.Name = strings.Repeat("a", 101) },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrName},
		},
		{
			name:   "abbreviation too short",
			modify: func(n *time.NamedDate) { n.Abbreviation = optioner.Some("D") },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrAbbreviation},
		},
		{
			name:   "abbreviation too long",
			modify: func(n *time.NamedDate) { n.Abbreviation = optioner.Some(strings.Repeat("A", 11)) },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrAbbreviation},
		},
		{
			name:   "present but empty abbreviation",
			modify: func(n *time.NamedDate) { n.Abbreviation = optioner.Some("") },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrAbbreviation},
		},
		{
			name:   "missing date",
			modify: func(n *time.NamedDate) { n.Date = time.ZeroDate },
			errs:   []error{time.ErrInvalidNamedDate, time.ErrDate, time.ErrInvalidDate},
		},
		{
			name:   "every failure is reported",
			modify: func(n *time.NamedDate) { *n = time.NamedDate{Abbreviation: optioner.Some("D")} },
			errs:   []error{time.ErrId, time.ErrName, time.ErrAbbreviation, time.ErrDate},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			namedDate := validNamedDate()
			tc.modify(&namedDate)
			err := namedDate.Validate()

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

func Test_NewNamedDate(t *testing.T) {
	launch := time.MustParseDate("2026-11-07")

	a, err := time.NewNamedDate("Product Launch", "PL", launch)
	assert.NoError(t, err)
	assert.False(t, a.Id.IsZero(), "gets a new ID")
	assert.Equal(t, "Product Launch", a.Name)
	assert.Equal(t, "PL", a.Abbreviation.Get())
	assert.Equal(t, launch, a.Date)

	b := time.MustNewNamedDate("Product Launch", "", launch)
	assert.NotEqual(t, a.Id, b.Id, "each named date gets its own ID")
	assert.False(t, b.Abbreviation.Defined(), "empty abbreviation is treated as not present")

	_, err = time.NewNamedDate("", "", launch)
	assert.ErrorIs(t, err, time.ErrName)

	_, err = time.NewNamedDate("Product Launch", "P", launch)
	assert.ErrorIs(t, err, time.ErrAbbreviation)

	_, err = time.NewNamedDate("Product Launch", "", time.ZeroDate)
	assert.ErrorIs(t, err, time.ErrDate)

	assert.Panics(t, func() { time.MustNewNamedDate("", "", launch) })
}

func Test_NamedDate_JSON(t *testing.T) {
	expected := validNamedDate()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Date of Birth","abbreviation":"DOB","date":"2026-11-07"}`, string(data))

	var actual time.NamedDate
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	expected.Abbreviation = optioner.None[string]()
	data, err = json.Marshal(expected)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "abbreviation", "absent abbreviation is omitted")
}

func Test_NamedDate_UnmarshalJSON(t *testing.T) {
	valid := validNamedDate()

	tcs := []struct {
		name     string
		input    string
		start    time.NamedDate
		expected time.NamedDate
		err      error
	}{
		{
			name:     "valid",
			input:    `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Date of Birth","abbreviation":"DOB","date":"2026-11-07"}`,
			expected: valid,
		},
		{
			name:     "abbreviation too long leaves value unchanged",
			input:    `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Date of Birth","abbreviation":"DATEOFBIRTH","date":"2026-11-07"}`,
			start:    valid,
			expected: valid,
			err:      time.ErrAbbreviation,
		},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid},
		{
			name:     "empty name leaves value unchanged",
			input:    `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"","date":"2026-11-07"}`,
			start:    valid,
			expected: valid,
			err:      time.ErrName,
		},
		{
			name:  "missing date",
			input: `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Product Launch"}`,
			err:   time.ErrDate,
		},
		{
			name:  "missing id",
			input: `{"name":"Product Launch","date":"2026-11-07"}`,
			err:   time.ErrId,
		},
		{
			name:  "invalid date",
			input: `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Product Launch","date":"2026-02-30"}`,
			err:   time.ErrInvalidDate,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.start
			err := actual.UnmarshalJSON([]byte(tc.input))

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
			} else {
				assert.NoError(tt, err)
			}

			assert.Equal(tt, tc.expected, actual)
		})
	}
}

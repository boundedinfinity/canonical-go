package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_HourOfDayRange(t *testing.T) {
	r := time.MustNewHourOfDayRange(time.HourOfDay{Hour: 9}, time.HourOfDay{Hour: 17})
	assert.False(t, r.Id.IsZero())

	assert.True(t, r.Contains(time.HourOfDay{Hour: 9}))
	assert.True(t, r.Contains(time.HourOfDay{Hour: 17}))
	assert.False(t, r.Contains(time.HourOfDay{Hour: 18}))
	assert.True(t, r.Before(time.HourOfDay{Hour: 8}))
	assert.True(t, r.After(time.HourOfDay{Hour: 18}))

	assert.True(t, r.Overlaps(time.MustNewHourOfDayRange(time.HourOfDay{Hour: 17}, time.HourOfDay{Hour: 20})))
	assert.False(t, r.Overlaps(time.MustNewHourOfDayRange(time.HourOfDay{Hour: 18}, time.HourOfDay{Hour: 20})))

	_, err := time.NewHourOfDayRange(time.HourOfDay{Hour: 17}, time.HourOfDay{Hour: 9})
	assert.ErrorIs(t, err, time.ErrInvalidHourOfDayRange)

	_, err = time.NewHourOfDayRange(time.HourOfDay{Hour: 24}, time.HourOfDay{Hour: 9})
	assert.ErrorIs(t, err, time.ErrInvalidHourOfDayRange)

	data, err := json.Marshal(r)
	assert.NoError(t, err)

	var decoded time.HourOfDayRange
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.NoError(t, decoded.Validate())
	assert.Equal(t, r.Start, decoded.Start)
}

func Test_HourOfDayRange_JSON_Invalid(t *testing.T) {
	var decoded time.HourOfDayRange

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"00000000-0000-0000-0000-000000000000","start":{"hour":17},"end":{"hour":9}}`), &decoded), time.ErrInvalidHourOfDayRange)
}

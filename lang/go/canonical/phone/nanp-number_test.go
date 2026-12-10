package phone_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone"
	"github.com/stretchr/testify/assert"
)

func Test_NANPNumber_Validate(t *testing.T) {
	valid := phone.MustNewNANPNumber("416", "555", "1234")
	assert.NoError(t, valid.Validate())
	assert.Equal(t, "+14165551234", valid.String())
	assert.False(t, valid.IsFiction())

	fiction := phone.MustNewNANPNumber("416", "555", "0199")
	assert.True(t, fiction.IsFiction())

	assert.ErrorIs(t, phone.NANPNumber{CountryCode: "2", NumberingPlanArea: "416", CentralOfficeCode: "555", SubscriberNumber: "1234"}.Validate(), phone.ErrCountryCode)
	assert.ErrorIs(t, phone.NANPNumber{CountryCode: "1", NumberingPlanArea: "016", CentralOfficeCode: "555", SubscriberNumber: "1234"}.Validate(), phone.ErrNumberingPlanArea)
	assert.ErrorIs(t, phone.NANPNumber{CountryCode: "1", NumberingPlanArea: "416", CentralOfficeCode: "155", SubscriberNumber: "1234"}.Validate(), phone.ErrCentralOfficeCode)
	assert.ErrorIs(t, phone.NANPNumber{CountryCode: "1", NumberingPlanArea: "416", CentralOfficeCode: "555", SubscriberNumber: "123"}.Validate(), phone.ErrSubscriberNumber)
}

func Test_NANPNumber_Parse_JSON(t *testing.T) {
	actual, err := phone.ParseNANPNumber(" +14165551234 ")
	assert.NoError(t, err)
	assert.Equal(t, "416", actual.NumberingPlanArea)

	_, err = phone.ParseNANPNumber("416-555-1234")
	assert.ErrorIs(t, err, phone.ErrFormat)

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"+14165551234"`, string(raw))

	var decoded phone.NANPNumber
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"nope"`), &decoded), phone.ErrFormat)
}

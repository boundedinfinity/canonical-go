package person_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	cdc "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	omb "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	ons "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func hispanicOMB() omb.OMBSPD15 {
	for _, entry := range omb.OMBSPD15s {
		if entry.Name == "Hispanic or Latino" {
			return entry
		}
	}

	panic("Hispanic or Latino is missing from OMB SPD 15")
}

func mexicanCDC() cdc.CDCRaceAndEthnicity {
	for _, entry := range cdc.CDCRaceAndEthnicities {
		if entry.Code == "2148-5" {
			return entry
		}
	}

	panic("2148-5 is missing from CDC Race and Ethnicity")
}

func indianONS() ons.ONSEthnicGroup2021 {
	for _, entry := range ons.ONSEthnicGroup2021s {
		if entry.Code == 3 {
			return entry
		}
	}

	panic("code 3 is missing from ONS Ethnic Group 2021")
}

func Test_Ethnicity_Validate(t *testing.T) {
	valid := func(fn func(*person.Ethnicity)) person.Ethnicity {
		e := person.Ethnicity{Id: id.MustParse(testId), Name: optioner.Some("Mexican")}
		fn(&e)
		return e
	}

	tcs := []struct {
		name  string
		input person.Ethnicity
		errs  []error
	}{
		{name: "name only", input: valid(func(*person.Ethnicity) {})},
		{name: "all fields", input: valid(func(e *person.Ethnicity) {
			e.Description = optioner.Some(description.Description("Mexican."))
			e.OMBSPD15 = optioner.Some(hispanicOMB())
			e.CDCRaceAndEthnicity = optioner.Some(mexicanCDC())
			e.ONSEthnicGroup2021 = optioner.Some(indianONS())
		})},
		{name: "standard only", input: valid(func(e *person.Ethnicity) {
			e.Name = optioner.None[string]()
			e.OMBSPD15 = optioner.Some(hispanicOMB())
		})},
		{name: "empty", input: valid(func(e *person.Ethnicity) { e.Name = optioner.None[string]() }), errs: []error{person.ErrInvalidEthnicity, person.ErrEthnicityRequired}},
		{name: "name empty", input: valid(func(e *person.Ethnicity) { e.Name = optioner.Some("") }), errs: []error{person.ErrInvalidEthnicity, person.ErrEthnicityName}},
		{name: "name too long", input: valid(func(e *person.Ethnicity) { e.Name = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{person.ErrInvalidEthnicity, person.ErrEthnicityName}},
		{name: "description empty", input: valid(func(e *person.Ethnicity) { e.Description = optioner.Some(description.Description("")) }), errs: []error{person.ErrInvalidEthnicity, person.ErrEthnicityDescription, description.ErrInvalid}},
		{name: "omb invalid", input: valid(func(e *person.Ethnicity) { e.OMBSPD15 = optioner.Some(omb.OMBSPD15{Name: "Mexican"}) }), errs: []error{person.ErrInvalidEthnicity, person.ErrOMBSPD15, omb.ErrName}},
		{name: "cdc invalid", input: valid(func(e *person.Ethnicity) { e.CDCRaceAndEthnicity = optioner.Some(cdc.CDCRaceAndEthnicity{Code: "x"}) }), errs: []error{person.ErrInvalidEthnicity, person.ErrCDCRaceAndEthnicity, cdc.ErrCode}},
		{name: "ons invalid", input: valid(func(e *person.Ethnicity) { e.ONSEthnicGroup2021 = optioner.Some(ons.ONSEthnicGroup2021{Code: 99}) }), errs: []error{person.ErrInvalidEthnicity, person.ErrONSEthnicGroup2021, ons.ErrCode}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Ethnicity_JSON_and_DTO(t *testing.T) {
	actual := person.MustNewEthnicity(
		optioner.Some("Mexican"),
		optioner.None[description.Description](),
		optioner.Some(hispanicOMB()),
		optioner.Some(mexicanCDC()),
		optioner.Some(indianONS()),
	)

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded person.Ethnicity
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, optioner.Some(hispanicOMB().Id), dto.OMBSPD15)

	ombs := resolve.Func[id.ID, omb.OMBSPD15](func(id.ID) (omb.OMBSPD15, error) { return hispanicOMB(), nil })
	cdcs := resolve.Func[id.ID, cdc.CDCRaceAndEthnicity](func(id.ID) (cdc.CDCRaceAndEthnicity, error) { return mexicanCDC(), nil })
	oness := resolve.Func[id.ID, ons.ONSEthnicGroup2021](func(id.ID) (ons.ONSEthnicGroup2021, error) { return indianONS(), nil })

	model, err := dto.ToModel(ombs, cdcs, oness)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	_, err = dto.ToModel(nil, cdcs, oness)
	assert.Error(t, err)

	require.NotEmpty(t, omb.OMBSPD15s)
}

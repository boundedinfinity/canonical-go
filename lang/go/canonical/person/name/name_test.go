package name_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func testPrefix() affix.Prefix {
	return affix.MustNewPrefix("Mister", []string{"Mr."}, "", affix.MustNewPrefixCategory("Common", ""))
}

func testSuffix() affix.Suffix {
	return affix.MustNewSuffix("Junior", []string{"Jr."}, "", affix.MustNewSuffixCategory("Generational", ""))
}

func testLabel() label.Label {
	return label.MustNew("Legal", []string{"LG"}, "")
}

func validName(fn func(*name.Name)) name.Name {
	n := name.Name{
		Id:        id.MustParse(testId),
		GivenName: optioner.Some("Mary"),
	}
	fn(&n)
	return n
}

func Test_Name_Validate(t *testing.T) {
	prefix := testPrefix()
	suffix := testSuffix()
	l := testLabel()
	otherPrefix := affix.MustNewPrefix("Dame", nil, "", affix.MustNewPrefixCategory("Honorific", ""))
	otherLabel := label.MustNew("Customer", []string{"CU"}, "")

	tcs := []struct {
		name  string
		input name.Name
		errs  []error
	}{
		{name: "given only", input: validName(func(*name.Name) {})},
		{name: "family only", input: validName(func(n *name.Name) { n.GivenName = optioner.None[string](); n.FamilyName = optioner.Some("Smith") })},
		{name: "all fields", input: validName(func(n *name.Name) {
			n.Prefixes = optioner.Some([]affix.Prefix{prefix})
			n.MiddleNames = optioner.Some([]string{"Jane", "Ann"})
			n.FamilyName = optioner.Some("García Márquez")
			n.Suffixes = optioner.Some([]affix.Suffix{suffix})
			n.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "nil id is valid", input: validName(func(n *name.Name) { n.Id = id.Zero() })},
		{name: "given max counts runes", input: validName(func(n *name.Name) { n.GivenName = optioner.Some(strings.Repeat("é", 100)) })},
		{name: "neither given nor family", input: validName(func(n *name.Name) { n.GivenName = optioner.None[string]() }), errs: []error{name.ErrRequired}},
		{name: "given empty", input: validName(func(n *name.Name) { n.GivenName = optioner.Some("") }), errs: []error{name.ErrGivenName}},
		{name: "given too long", input: validName(func(n *name.Name) { n.GivenName = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{name.ErrGivenName}},
		{name: "middle names empty", input: validName(func(n *name.Name) { n.MiddleNames = optioner.Some([]string{}) }), errs: []error{name.ErrMiddleNames}},
		{name: "middle name empty", input: validName(func(n *name.Name) { n.MiddleNames = optioner.Some([]string{"Jane", ""}) }), errs: []error{name.ErrMiddleNames}},
		{name: "middle name too long", input: validName(func(n *name.Name) { n.MiddleNames = optioner.Some([]string{strings.Repeat("a", 101)}) }), errs: []error{name.ErrMiddleNames}},
		{name: "family too long", input: validName(func(n *name.Name) { n.FamilyName = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{name.ErrFamilyName}},
		{name: "prefixes empty", input: validName(func(n *name.Name) { n.Prefixes = optioner.Some([]affix.Prefix{}) }), errs: []error{name.ErrPrefixes}},
		{name: "prefix repeated", input: validName(func(n *name.Name) { n.Prefixes = optioner.Some([]affix.Prefix{prefix, otherPrefix, prefix}) }), errs: []error{name.ErrPrefixes}},
		{name: "prefix invalid", input: validName(func(n *name.Name) { n.Prefixes = optioner.Some([]affix.Prefix{{Id: id.Random()}}) }), errs: []error{name.ErrPrefixes, affix.ErrInvalidPrefix, affix.ErrName}},
		{name: "suffixes empty", input: validName(func(n *name.Name) { n.Suffixes = optioner.Some([]affix.Suffix{}) }), errs: []error{name.ErrSuffixes}},
		{name: "suffix repeated", input: validName(func(n *name.Name) { n.Suffixes = optioner.Some([]affix.Suffix{suffix, suffix}) }), errs: []error{name.ErrSuffixes}},
		{name: "labels empty", input: validName(func(n *name.Name) { n.Labels = optioner.Some([]label.Label{}) }), errs: []error{name.ErrLabels}},
		{name: "label repeated", input: validName(func(n *name.Name) { n.Labels = optioner.Some([]label.Label{l, otherLabel, l}) }), errs: []error{name.ErrLabels}},
		{name: "label invalid", input: validName(func(n *name.Name) { n.Labels = optioner.Some([]label.Label{{Id: id.Random()}}) }), errs: []error{name.ErrLabels, label.ErrInvalid, label.ErrName}},
		{name: "reports every failure", input: name.Name{MiddleNames: optioner.Some([]string{}), Labels: optioner.Some([]label.Label{})}, errs: []error{name.ErrRequired, name.ErrMiddleNames, name.ErrLabels}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, name.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewName(t *testing.T) {
	actual, err := name.New(nil, " Mary ", nil, "Smith", nil, nil)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(" Mary "), actual.GivenName)
	assert.Equal(t, optioner.Some("Smith"), actual.FamilyName)
	assert.False(t, actual.MiddleNames.Defined())

	invalid, err := name.New(nil, "", nil, "", nil, nil)
	assert.ErrorIs(t, err, name.ErrRequired)
	assert.Equal(t, name.Name{}, invalid)

	assert.Panics(t, func() { name.MustNew(nil, "", nil, "", nil, nil) })
}

func Test_Name_JSON(t *testing.T) {
	prefix := testPrefix()
	actual := name.Name{Id: id.MustParse(testId), GivenName: optioner.Some("Mary"), Prefixes: optioner.Some([]affix.Prefix{prefix})}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+testId+`","given-name":"Mary","prefixes":[`+mustJSON(t, prefix)+`]}`, string(raw))

	var decoded name.Name
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	var unchanged name.Name = actual
	assert.NoError(t, json.Unmarshal([]byte(`null`), &unchanged))
	assert.Equal(t, actual, unchanged)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`"}`), &decoded), name.ErrRequired)
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	assert.NoError(t, err)
	return string(raw)
}

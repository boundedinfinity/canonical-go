package label_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func validLabel(fn func(*label.Label)) label.Label {
	l := label.Label{Id: id.MustParse(testId), Name: "Customer"}
	fn(&l)
	return l
}

func Test_Label_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input label.Label
		errs  []error
	}{
		{name: "name only", input: validLabel(func(*label.Label) {})},
		{name: "all fields", input: validLabel(func(l *label.Label) {
			l.Acronyms = optioner.Some([]string{"CU", "CUST"})
			l.Description = optioner.Some(description.Description("A paying customer."))
		})},
		{name: "name max counts runes", input: validLabel(func(l *label.Label) { l.Name = strings.Repeat("é", 20) })},
		{name: "name empty", input: validLabel(func(l *label.Label) { l.Name = "" }), errs: []error{label.ErrName}},
		{name: "name too long", input: validLabel(func(l *label.Label) { l.Name = strings.Repeat("a", 21) }), errs: []error{label.ErrName}},
		{name: "acronyms empty", input: validLabel(func(l *label.Label) { l.Acronyms = optioner.Some([]string{}) }), errs: []error{label.ErrAcronyms}},
		{name: "acronym too short", input: validLabel(func(l *label.Label) { l.Acronyms = optioner.Some([]string{"C"}) }), errs: []error{label.ErrAcronyms}},
		{name: "acronym too long", input: validLabel(func(l *label.Label) { l.Acronyms = optioner.Some([]string{strings.Repeat("a", 11)}) }), errs: []error{label.ErrAcronyms}},
		{name: "acronym repeated", input: validLabel(func(l *label.Label) { l.Acronyms = optioner.Some([]string{"CU", "CU"}) }), errs: []error{label.ErrAcronyms}},
		{name: "description empty", input: validLabel(func(l *label.Label) { l.Description = optioner.Some(description.Description("")) }), errs: []error{label.ErrDescription, description.ErrInvalid}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, label.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Label_JSON_and_DTO(t *testing.T) {
	actual := label.MustNew("Customer", []string{"CU"}, " A paying customer. ")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded label.Label
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}

func Test_LabelGroup_Validate(t *testing.T) {
	dob := label.MustNew("Date of Birth", []string{"DOB"}, "")
	ssn := label.MustNew("Tax Identifier", []string{"TIN"}, "")

	valid := func(fn func(*label.LabelGroup)) label.LabelGroup {
		g := label.LabelGroup{Id: id.MustParse(testId), Name: "Personal"}
		fn(&g)
		return g
	}

	tcs := []struct {
		name  string
		input label.LabelGroup
		errs  []error
	}{
		{name: "name only", input: valid(func(*label.LabelGroup) {})},
		{name: "all fields", input: valid(func(g *label.LabelGroup) {
			g.Acronyms = optioner.Some([]string{"PI", "PERS"})
			g.Description = optioner.Some(description.Description("Personal information."))
			g.Labels = optioner.Some([]label.Label{dob, ssn})
		})},
		{name: "name empty", input: valid(func(g *label.LabelGroup) { g.Name = "" }), errs: []error{label.ErrName}},
		{name: "name too long", input: valid(func(g *label.LabelGroup) { g.Name = strings.Repeat("a", 21) }), errs: []error{label.ErrName}},
		{name: "acronyms empty", input: valid(func(g *label.LabelGroup) { g.Acronyms = optioner.Some([]string{}) }), errs: []error{label.ErrAcronyms}},
		{name: "acronym repeated", input: valid(func(g *label.LabelGroup) { g.Acronyms = optioner.Some([]string{"PI", "PI"}) }), errs: []error{label.ErrAcronyms}},
		{name: "description empty", input: valid(func(g *label.LabelGroup) { g.Description = optioner.Some(description.Description("")) }), errs: []error{label.ErrDescription, description.ErrInvalid}},
		{name: "labels empty", input: valid(func(g *label.LabelGroup) { g.Labels = optioner.Some([]label.Label{}) }), errs: []error{label.ErrLabels}},
		{name: "label repeated", input: valid(func(g *label.LabelGroup) { g.Labels = optioner.Some([]label.Label{dob, dob}) }), errs: []error{label.ErrLabels}},
		{name: "label invalid", input: valid(func(g *label.LabelGroup) { g.Labels = optioner.Some([]label.Label{{Id: id.Random()}}) }), errs: []error{label.ErrLabels, label.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, label.ErrInvalidLabelGroup)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_LabelGroup_JSON_and_DTO(t *testing.T) {
	dob := label.MustNew("Date of Birth", []string{"DOB"}, "")
	ssn := label.MustNew("Tax Identifier", []string{"TIN"}, "")
	actual := label.MustNewLabelGroup("Personal", []string{"PI"}, "", []label.Label{dob, ssn})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded label.LabelGroup
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, optioner.Some([]id.ID{dob.Id, ssn.Id}), dto.Labels)

	labels := resolve.Func[id.ID, label.Label](func(key id.ID) (label.Label, error) {
		if key == dob.Id {
			return dob, nil
		}
		return ssn, nil
	})

	model, err := dto.ToModel(labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
	assert.Equal(t, dto, model.ToDto())

	_, err = dto.ToModel(resolve.Func[id.ID, label.Label](func(id.ID) (label.Label, error) {
		return label.Label{}, assert.AnError
	}))
	assert.ErrorIs(t, err, resolve.ErrResolve)
}

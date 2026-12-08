package name_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_NameCategory_Validate(t *testing.T) {
	valid := func(fn func(*name.NameCategory)) name.NameCategory {
		c := name.NameCategory{Id: id.MustParse(testId), Name: "Legal"}
		fn(&c)
		return c
	}

	tcs := []struct {
		name  string
		input name.NameCategory
		errs  []error
	}{
		{name: "required only", input: valid(func(*name.NameCategory) {})},
		{name: "all fields", input: valid(func(c *name.NameCategory) { c.Description = optioner.Some(description.Description("A legal name.")) })},
		{name: "name max counts runes", input: valid(func(c *name.NameCategory) { c.Name = strings.Repeat("é", 30) })},
		{name: "name empty", input: valid(func(c *name.NameCategory) { c.Name = "" }), errs: []error{name.ErrName}},
		{name: "name too long", input: valid(func(c *name.NameCategory) { c.Name = strings.Repeat("a", 31) }), errs: []error{name.ErrName}},
		{name: "description empty", input: valid(func(c *name.NameCategory) { c.Description = optioner.Some(description.Description("")) }), errs: []error{name.ErrDescription, description.ErrInvalid}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, name.ErrInvalidNameCategory)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewNameCategory(t *testing.T) {
	actual, err := name.NewNameCategory("Legal", " A legal name. ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, optioner.Some(description.Description("A legal name.")), actual.Description)

	_, err = name.NewNameCategory("", "")
	assert.ErrorIs(t, err, name.ErrName)

	assert.Panics(t, func() { name.MustNewNameCategory("", "") })
}

func Test_NameCategory_JSON(t *testing.T) {
	actual := name.NameCategory{Id: id.MustParse(testId), Name: "Legal", Description: optioner.Some(description.Description("A legal name."))}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+testId+`","name":"Legal","description":"A legal name."}`, string(raw))

	var decoded name.NameCategory
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`","name":""}`), &decoded), name.ErrName)
}

func Test_CategorizedName_Validate(t *testing.T) {
	category := name.MustNewNameCategory("Legal", "")
	n := name.MustNew(nil, "Mary", nil, "Smith", nil, nil)

	valid := name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}

	assert.NoError(t, valid.Validate())
	assert.ErrorIs(t, name.CategorizedName{Id: id.MustParse(testId), Category: category}.Validate(), name.ErrCategorizedName)
	assert.ErrorIs(t, name.CategorizedName{Id: id.MustParse(testId), Name: n}.Validate(), name.ErrCategory)
}

func Test_CategorizedName_JSON(t *testing.T) {
	category := name.MustNewNameCategory("Legal", "")
	n := name.MustNew(nil, "Mary", nil, "Smith", nil, nil)
	actual := name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded name.CategorizedName
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`"}`), &decoded), name.ErrCategorizedName)
}

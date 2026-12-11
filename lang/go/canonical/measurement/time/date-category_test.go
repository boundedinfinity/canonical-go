package time_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"os"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const categoryId = "97c88b29-5645-4c1d-9ffd-f85dbf387066"

func Test_DateCategory_Validate(t *testing.T) {
	valid := func(fn func(*time.DateCategory)) time.DateCategory {
		c := time.DateCategory{Id: id.MustParse(categoryId), Name: "Birth"}
		fn(&c)
		return c
	}

	tcs := []struct {
		name  string
		input time.DateCategory
		errs  []error
	}{
		{name: "required only", input: valid(func(*time.DateCategory) {})},
		{name: "all fields", input: valid(func(c *time.DateCategory) {
			c.Description = optioner.Some(description.Description("The day a person was born."))
		})},
		{name: "name max counts runes", input: valid(func(c *time.DateCategory) { c.Name = strings.Repeat("é", 30) })},
		{name: "name empty", input: valid(func(c *time.DateCategory) { c.Name = "" }), errs: []error{time.ErrName}},
		{name: "name too long", input: valid(func(c *time.DateCategory) { c.Name = strings.Repeat("a", 31) }), errs: []error{time.ErrName}},
		{name: "description empty", input: valid(func(c *time.DateCategory) { c.Description = optioner.Some(description.Description("")) }), errs: []error{time.ErrDescription, description.ErrInvalid}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, time.ErrInvalidDateCategory)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_DateCategory_JSON(t *testing.T) {
	actual := time.DateCategory{Id: id.MustParse(categoryId), Name: "Birth"}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+categoryId+`","name":"Birth"}`, string(raw))

	var decoded time.DateCategory
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)
}

func Test_CategorizedDate_Validate(t *testing.T) {
	category := time.MustNewDateCategory("Birth", "")
	date := time.MustParseDate("1990-07-14")

	assert.NoError(t, time.MustNewCategorizedDate(date, category).Validate())
	assert.ErrorIs(t, time.CategorizedDate{Id: id.Random(), Category: category}.Validate(), time.ErrInvalidCategorizedDate)
	assert.ErrorIs(t, time.CategorizedDate{Id: id.Random(), Date: date}.Validate(), time.ErrCategory)
}

func Test_CategorizedDate_DTO(t *testing.T) {
	category := time.MustNewDateCategory("Birth", "")
	actual := time.MustNewCategorizedDate(time.MustParseDate("1990-07-14"), category)
	dto := actual.ToDto()
	assert.Equal(t, category.Id, dto.Category)

	categories := resolve.Func[id.ID, time.DateCategory](func(key id.ID) (time.DateCategory, error) { return category, nil })
	model, err := dto.ToModel(categories)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	missing := dto
	missing.Category = id.Random()
	_, err = missing.ToModel(resolve.Func[id.ID, time.DateCategory](func(id.ID) (time.DateCategory, error) {
		return time.DateCategory{}, os.ErrNotExist
	}))
	assert.ErrorIs(t, err, resolve.ErrResolve)
}

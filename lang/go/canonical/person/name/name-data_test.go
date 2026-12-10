package name_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_name_data_loads(t *testing.T) {
	require.NotEmpty(t, name.NameCategories)
	require.NotEmpty(t, name.NameFormatters)

	categories := map[string]int{}

	for i, category := range name.NameCategories {
		assert.NoError(t, category.Validate())
		if j, ok := categories[category.Name]; ok {
			t.Fatalf("name category %q repeats [%d]", category.Name, j)
		}
		categories[category.Name] = i
	}

	formatters := map[string]int{}

	for i, formatter := range name.NameFormatters {
		assert.NoError(t, formatter.Validate())
		if j, ok := formatters[formatter.Name]; ok {
			t.Fatalf("name formatter %q repeats [%d]", formatter.Name, j)
		}
		formatters[formatter.Name] = i
	}
}

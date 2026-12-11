package affix_test

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// collect reads every value, then the error, from a loader's channels.
func collect[T any](values <-chan T, errs <-chan error) ([]T, error) {
	var all []T

	for v := range values {
		all = append(all, v)
	}

	return all, <-errs
}

func loadAll(t *testing.T) ([]affix.PrefixCategory, []affix.SuffixCategory, []affix.Prefix, []affix.Suffix) {
	t.Helper()
	ctx := context.Background()

	prefixCategoryDtos, err := collect(affix.LoadPrefixCategories(ctx, affix.PrefixCategoryJSON))
	require.NoError(t, err)
	suffixCategoryDtos, err := collect(affix.LoadSuffixCategories(ctx, affix.SuffixCategoryJSON))
	require.NoError(t, err)
	prefixDtos, err := collect(affix.LoadPrefixes(ctx, affix.PrefixJSON))
	require.NoError(t, err)
	suffixDtos, err := collect(affix.LoadSuffixes(ctx, affix.SuffixJSON))
	require.NoError(t, err)

	prefixCategoryById := map[id.ID]affix.PrefixCategory{}
	var prefixCategories []affix.PrefixCategory

	for _, dto := range prefixCategoryDtos {
		c, err := dto.ToModel()
		require.NoError(t, err)
		prefixCategories = append(prefixCategories, c)
		prefixCategoryById[c.Id] = c
	}

	suffixCategoryById := map[id.ID]affix.SuffixCategory{}
	var suffixCategories []affix.SuffixCategory

	for _, dto := range suffixCategoryDtos {
		c, err := dto.ToModel()
		require.NoError(t, err)
		suffixCategories = append(suffixCategories, c)
		suffixCategoryById[c.Id] = c
	}

	errNotFound := errors.New("not found")
	prefixCategoryResolver := resolve.Func[id.ID, affix.PrefixCategory](func(i id.ID) (affix.PrefixCategory, error) {
		if c, ok := prefixCategoryById[i]; ok {
			return c, nil
		}
		return affix.PrefixCategory{}, errNotFound
	})
	suffixCategoryResolver := resolve.Func[id.ID, affix.SuffixCategory](func(i id.ID) (affix.SuffixCategory, error) {
		if c, ok := suffixCategoryById[i]; ok {
			return c, nil
		}
		return affix.SuffixCategory{}, errNotFound
	})

	var prefixes []affix.Prefix

	for _, dto := range prefixDtos {
		p, err := dto.ToModel(prefixCategoryResolver)
		require.NoError(t, err, "prefix %q", dto.Name)
		prefixes = append(prefixes, p)
	}

	var suffixes []affix.Suffix

	for _, dto := range suffixDtos {
		s, err := dto.ToModel(suffixCategoryResolver)
		require.NoError(t, err, "suffix %q", dto.Name)
		suffixes = append(suffixes, s)
	}

	return prefixCategories, suffixCategories, prefixes, suffixes
}

func Test_data_loads_and_resolves(t *testing.T) {
	prefixCategories, suffixCategories, prefixes, suffixes := loadAll(t)

	assert.Len(t, prefixCategories, 4)
	assert.Len(t, suffixCategories, 3)
	assert.Len(t, prefixes, 12)
	assert.Len(t, suffixes, 15)

	assert.Equal(t, "Common", prefixCategories[0].Name)
	assert.Equal(t, "Junior", suffixes[0].Name)
	assert.Equal(t, "Jr.", suffixes[0].PrimaryAbbreviation().Get())
}

func Test_data_ids_and_names_are_unique(t *testing.T) {
	prefixCategories, suffixCategories, prefixes, suffixes := loadAll(t)

	unique := func(tt *testing.T, what string, ids []id.ID, names []string) {
		seenIds := map[id.ID]bool{}
		seenNames := map[string]bool{}

		for i := range ids {
			assert.False(tt, seenIds[ids[i]], "%s: repeated id %s", what, ids[i])
			assert.False(tt, seenNames[names[i]], "%s: repeated name %q", what, names[i])
			assert.False(tt, ids[i].IsZero(), "%s %q: fixed IDs are never Nil", what, names[i])
			seenIds[ids[i]] = true
			seenNames[names[i]] = true
		}
	}

	var ids []id.ID
	var names []string

	for _, c := range prefixCategories {
		ids, names = append(ids, c.Id), append(names, c.Name)
	}
	unique(t, "prefix category", ids, names)

	ids, names = nil, nil
	for _, c := range suffixCategories {
		ids, names = append(ids, c.Id), append(names, c.Name)
	}
	unique(t, "suffix category", ids, names)

	ids, names = nil, nil
	for _, p := range prefixes {
		ids, names = append(ids, p.Id), append(names, p.Name)
	}
	unique(t, "prefix", ids, names)

	ids, names = nil, nil
	for _, s := range suffixes {
		ids, names = append(ids, s.Id), append(names, s.Name)
	}
	unique(t, "suffix", ids, names)
}

func Test_load_canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := collect(affix.LoadPrefixes(ctx, affix.PrefixJSON))
	assert.ErrorIs(t, err, context.Canceled)
}

func Test_load_invalid(t *testing.T) {
	ctx := context.Background()

	tcs := []struct {
		name string
		data string
		err  error
	}{
		{name: "not an array", data: `{}`},
		{name: "not json", data: `nope`},
		{name: "invalid element", data: `[{"name":"","category":"0c8f550e-3a73-4191-b1b7-77caff469e97"}]`, err: affix.ErrName},
		{name: "truncated", data: `[{"name":"Mister","category":"0c8f550e-3a73-4191-b1b7-77caff469e97"}`},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			_, err := collect(affix.LoadPrefixes(ctx, []byte(tc.data)))
			assert.Error(tt, err)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
			}
		})
	}

	empty, err := collect(affix.LoadPrefixes(ctx, []byte(`[]`)))
	assert.NoError(t, err)
	assert.Empty(t, empty)
}

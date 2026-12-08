package affix

// Source of truth: the data files linked from
// canonical-entities/docs/person/affix/prefix.md, suffix.md,
// prefix-category.md, and suffix-category.md, and the ## Data section of
// docs/global-notes/canonical-entity.md

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
)

var (
	// PrefixCategoryJSON is the embedded copy of prefix-category.json: the
	// standard prefix categories, as a JSON array of PrefixCategoryDto.
	//go:embed prefix-category.json
	PrefixCategoryJSON []byte

	// SuffixCategoryJSON is the embedded copy of suffix-category.json: the
	// standard suffix categories, as a JSON array of SuffixCategoryDto.
	//go:embed suffix-category.json
	SuffixCategoryJSON []byte

	// PrefixJSON is the embedded copy of prefix.json: the standard prefixes,
	// as a JSON array of PrefixDto.
	//go:embed prefix.json
	PrefixJSON []byte

	// SuffixJSON is the embedded copy of suffix.json: the standard suffixes,
	// as a JSON array of SuffixDto.
	//go:embed suffix.json
	SuffixJSON []byte
)

// LoadPrefixCategories streams the PrefixCategoryDto values in data, a JSON
// array such as PrefixCategoryJSON, in data order. See load for how the
// channels behave.
func LoadPrefixCategories(ctx context.Context, data []byte) (<-chan PrefixCategoryDto, <-chan error) {
	return load[PrefixCategoryDto](ctx, data, "prefix categories")
}

// LoadSuffixCategories streams the SuffixCategoryDto values in data, a JSON
// array such as SuffixCategoryJSON, in data order. See load for how the
// channels behave.
func LoadSuffixCategories(ctx context.Context, data []byte) (<-chan SuffixCategoryDto, <-chan error) {
	return load[SuffixCategoryDto](ctx, data, "suffix categories")
}

// LoadPrefixes streams the PrefixDto values in data, a JSON array such as
// PrefixJSON, in data order. Each Category stays an ID: resolve it with
// PrefixDto.ToModel. See load for how the channels behave.
func LoadPrefixes(ctx context.Context, data []byte) (<-chan PrefixDto, <-chan error) {
	return load[PrefixDto](ctx, data, "prefixes")
}

// LoadSuffixes streams the SuffixDto values in data, a JSON array such as
// SuffixJSON, in data order. Each Category stays an ID: resolve it with
// SuffixDto.ToModel. See load for how the channels behave.
func LoadSuffixes(ctx context.Context, data []byte) (<-chan SuffixDto, <-chan error) {
	return load[SuffixDto](ctx, data, "suffixes")
}

// load streams the elements of the JSON array in data, decoding (and so
// validating) each one as it is read.
//
// Both channels are closed when loading stops. The error channel receives at
// most one error: a bad element in the data, or ctx.Err() if ctx is canceled
// first. Read the values until that channel closes, then check the error
// channel.
func load[D any](ctx context.Context, data []byte, what string) (<-chan D, <-chan error) {
	values := make(chan D)
	errs := make(chan error, 1)

	go func() {
		defer close(errs)
		defer close(values)

		fail := func(err error) {
			errs <- fmt.Errorf("affix: loading %s: %w", what, err)
		}

		decoder := json.NewDecoder(bytes.NewReader(data))

		if token, err := decoder.Token(); err != nil {
			fail(err)
			return
		} else if token != json.Delim('[') {
			fail(fmt.Errorf("want a JSON array, got %v", token))
			return
		}

		for decoder.More() {
			if err := ctx.Err(); err != nil {
				errs <- err
				return
			}

			var value D

			if err := decoder.Decode(&value); err != nil {
				fail(err)
				return
			}

			select {
			case values <- value:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}

		if _, err := decoder.Token(); err != nil {
			fail(err)
		}
	}()

	return values, errs
}

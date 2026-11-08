package name

// Source of truth: the ## Data section of
// domain-model/person/name/name-formatter.md

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// LoadNameFormatters streams the name formatters in data, the contents of
// domain-model/person/name/name-formatter.json (a JSON array of
// NameFormatterDto), in data order. Each formatter is decoded and validated
// as it is read.
//
// Both channels are closed when loading stops. The error channel receives at
// most one error: a bad entry in the data, or ctx.Err() if ctx is canceled
// first. Read the formatters until that channel closes, then check the error
// channel.
func LoadNameFormatters(ctx context.Context, data []byte) (<-chan NameFormatter, <-chan error) {
	formatters := make(chan NameFormatter)
	errs := make(chan error, 1)

	go func() {
		defer close(errs)
		defer close(formatters)

		fail := func(err error) {
			errs <- fmt.Errorf("name: loading name formatters: %w", err)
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

			var dto NameFormatterDto

			if err := decoder.Decode(&dto); err != nil {
				fail(err)
				return
			}

			formatter, err := dto.ToModel()

			if err != nil {
				fail(err)
				return
			}

			select {
			case formatters <- formatter:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}

		if _, err := decoder.Token(); err != nil {
			fail(err)
		}
	}()

	return formatters, errs
}

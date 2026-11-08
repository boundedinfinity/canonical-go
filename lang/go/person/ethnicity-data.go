package person

// Source of truth: the ## Data section of domain-model/person/ethnicity.md

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// LoadEthnicities streams the ethnicities in data, the contents of
// domain-model/person/ethnicity.json (a JSON array of EthnicityDto), in data
// order. Each ethnicity is decoded and validated as it is read.
//
// Both channels are closed when loading stops. The error channel receives at
// most one error: a bad entry in the data, or ctx.Err() if ctx is canceled
// first. Read the ethnicities until that channel closes, then check the error
// channel.
func LoadEthnicities(ctx context.Context, data []byte) (<-chan Ethnicity, <-chan error) {
	ethnicities := make(chan Ethnicity)
	errs := make(chan error, 1)

	go func() {
		defer close(errs)
		defer close(ethnicities)

		fail := func(err error) {
			errs <- fmt.Errorf("person: loading ethnicities: %w", err)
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

			var dto EthnicityDto

			if err := decoder.Decode(&dto); err != nil {
				fail(err)
				return
			}

			ethnicity, err := dto.ToModel()

			if err != nil {
				fail(err)
				return
			}

			select {
			case ethnicities <- ethnicity:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}

		if _, err := decoder.Token(); err != nil {
			fail(err)
		}
	}()

	return ethnicities, errs
}

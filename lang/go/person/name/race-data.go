package name

// Source of truth: the ## Data section of domain-model/person/name/race.md

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// LoadRaces streams the races in data, the contents of
// domain-model/person/name/race.json (a JSON array of RaceDto), in data
// order. Each race is decoded and validated as it is read.
//
// Both channels are closed when loading stops. The error channel receives at
// most one error: a bad entry in the data, or ctx.Err() if ctx is canceled
// first. Read the races until that channel closes, then check the error
// channel.
func LoadRaces(ctx context.Context, data []byte) (<-chan Race, <-chan error) {
	races := make(chan Race)
	errs := make(chan error, 1)

	go func() {
		defer close(errs)
		defer close(races)

		fail := func(err error) {
			errs <- fmt.Errorf("name: loading races: %w", err)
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

			var dto RaceDto

			if err := decoder.Decode(&dto); err != nil {
				fail(err)
				return
			}

			race, err := dto.ToModel()

			if err != nil {
				fail(err)
				return
			}

			select {
			case races <- race:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}

		if _, err := decoder.Token(); err != nil {
			fail(err)
		}
	}()

	return races, errs
}

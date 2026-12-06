package country

// Source of truth: the ## Data section of
// domain-model/location/country/country.md

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// LoadCountries streams the country DTOs in data, the contents of
// domain-model/location/country/country.json (a JSON array of CountryDto), in
// data order. Each DTO is decoded and validated as it is read. A Country
// references its ISO 3166 Country Code, so turning each DTO into a Country
// (CountryDto.ToModel) is left to the caller.
//
// Both channels are closed when loading stops. The error channel receives at
// most one error: a bad entry in the data, or ctx.Err() if ctx is canceled
// first. Read the DTOs until that channel closes, then check the error
// channel.
func LoadCountries(ctx context.Context, data []byte) (<-chan CountryDto, <-chan error) {
	countries := make(chan CountryDto)
	errs := make(chan error, 1)

	go func() {
		defer close(errs)
		defer close(countries)

		fail := func(err error) {
			errs <- fmt.Errorf("country: loading countries: %w", err)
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

			var dto CountryDto

			if err := decoder.Decode(&dto); err != nil {
				fail(err)
				return
			}

			select {
			case countries <- dto:
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			}
		}

		if _, err := decoder.Token(); err != nil {
			fail(err)
		}
	}()

	return countries, errs
}

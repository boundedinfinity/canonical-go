package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
)

// countryRepository is the Country operations reachable through Repository.Country.
var _ resolve.Resolver[id.ID, country.Country] = (*countryRepository)(nil)

type countryRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *countryRepository) Save(ctx context.Context, value country.Country) (country.Country, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *countryRepository) insert(ctx context.Context, value country.Country) (country.Country, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return country.Country{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertCountry(ctx, q, this.dialect, value)
	})

	if err != nil {
		return country.Country{}, err
	}

	return value, nil
}

func (this *countryRepository) update(ctx context.Context, value country.Country) (country.Country, error) {
	if value.Id.IsZero() {
		return country.Country{}, errInvalidIdFn("Country id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return country.Country{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateCountry(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return country.Country{}, errNotFoundFn("Country %s", value.Id)
	}

	if err != nil {
		return country.Country{}, err
	}

	return value, nil
}

// Get reads a Country by ID, resolves its references, and validates the result.
func (this *countryRepository) Get(ctx context.Context, key id.ID) (country.Country, error) {
	return readCountry(ctx, this.db, this.dialect, key)
}

// Delete deletes a Country by ID.
func (this *countryRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteCountry(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Country %s", key)
	}

	return err
}

// Resolve implements the country.Resolver interface.
func (this *countryRepository) Resolve(key id.ID) (country.Country, error) {
	return this.Get(context.Background(), key)
}

func (this *countryRepository) requireRefs(ctx context.Context, q database.Querier, value country.Country) error {
	if value.ISO3166.Defined() {
		if _, err := database.GetISO3166(ctx, q, this.dialect, value.ISO3166.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ISO3166 %s", value.ISO3166.Get().Id)
			}

			return err
		}
	}

	if value.Commonwealth.Defined() {
		if _, err := database.GetCountryCode(ctx, q, this.dialect, value.Commonwealth.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("CountryCode %s", value.Commonwealth.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readCountry reads a Country by ID, resolves its references, and validates it.
func readCountry(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (country.Country, error) {
	row, err := database.GetCountry(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return country.Country{}, errNotFoundFn("Country %s", key)
	}

	if err != nil {
		return country.Country{}, err
	}

	actual := country.Country{
		Id:           row.Id,
		Name:         row.Name,
		ISO3166:      optioner.None[iso_3166.ISO3166](),
		Commonwealth: optioner.None[country_code.CountryCode](),
	}

	if row.ISO3166Id.Defined() {
		iso3166Value, err := readISO3166(ctx, q, d, row.ISO3166Id.Get())

		if err != nil {
			return country.Country{}, err
		}

		actual.ISO3166 = optioner.Some(iso3166Value)
	}

	if row.CommonwealthId.Defined() {
		commonwealthValue, err := readCountryCode(ctx, q, d, row.CommonwealthId.Get())

		if err != nil {
			return country.Country{}, err
		}

		actual.Commonwealth = optioner.Some(commonwealthValue)
	}

	actual.Aliases = row.Aliases

	if err := actual.Validate(); err != nil {
		return country.Country{}, errInvalidStoredFn("Country %s: %w", key, err)
	}

	return actual, nil
}

// countrySubdivisionRepository is the CountrySubdivision operations reachable through Repository.CountrySubdivision.
var _ resolve.Resolver[id.ID, country.CountrySubdivision] = (*countrySubdivisionRepository)(nil)

type countrySubdivisionRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *countrySubdivisionRepository) Save(ctx context.Context, value country.CountrySubdivision) (country.CountrySubdivision, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *countrySubdivisionRepository) insert(ctx context.Context, value country.CountrySubdivision) (country.CountrySubdivision, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return country.CountrySubdivision{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertCountrySubdivision(ctx, q, this.dialect, value)
	})

	if err != nil {
		return country.CountrySubdivision{}, err
	}

	return value, nil
}

func (this *countrySubdivisionRepository) update(ctx context.Context, value country.CountrySubdivision) (country.CountrySubdivision, error) {
	if value.Id.IsZero() {
		return country.CountrySubdivision{}, errInvalidIdFn("CountrySubdivision id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return country.CountrySubdivision{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateCountrySubdivision(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return country.CountrySubdivision{}, errNotFoundFn("CountrySubdivision %s", value.Id)
	}

	if err != nil {
		return country.CountrySubdivision{}, err
	}

	return value, nil
}

// Get reads a CountrySubdivision by ID, resolves its references, and validates the result.
func (this *countrySubdivisionRepository) Get(ctx context.Context, key id.ID) (country.CountrySubdivision, error) {
	return readCountrySubdivision(ctx, this.db, this.dialect, key)
}

// Delete deletes a CountrySubdivision by ID.
func (this *countrySubdivisionRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteCountrySubdivision(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("CountrySubdivision %s", key)
	}

	return err
}

// Resolve implements the country.Resolver interface.
func (this *countrySubdivisionRepository) Resolve(key id.ID) (country.CountrySubdivision, error) {
	return this.Get(context.Background(), key)
}

func (this *countrySubdivisionRepository) requireRefs(ctx context.Context, q database.Querier, value country.CountrySubdivision) error {
	if _, err := database.GetCountry(ctx, q, this.dialect, value.Country.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("Country %s", value.Country.Id)
		}

		return err
	}

	if value.ISO31662.Defined() {
		if _, err := database.GetISO31662(ctx, q, this.dialect, value.ISO31662.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ISO31662 %s", value.ISO31662.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readCountrySubdivision reads a CountrySubdivision by ID, resolves its references, and validates it.
func readCountrySubdivision(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (country.CountrySubdivision, error) {
	row, err := database.GetCountrySubdivision(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return country.CountrySubdivision{}, errNotFoundFn("CountrySubdivision %s", key)
	}

	if err != nil {
		return country.CountrySubdivision{}, err
	}

	actual := country.CountrySubdivision{
		Id:              row.Id,
		Name:            row.Name,
		SubdivisionName: row.SubdivisionName,
		Country:         country.Country{},
		ISO31662:        optioner.None[iso_3166_2.ISO31662](),
	}

	countryValue, err := readCountry(ctx, q, d, row.CountryId)

	if err != nil {
		return country.CountrySubdivision{}, err
	}

	actual.Country = countryValue

	if row.ISO31662Id.Defined() {
		iso31662Value, err := readISO31662(ctx, q, d, row.ISO31662Id.Get())

		if err != nil {
			return country.CountrySubdivision{}, err
		}

		actual.ISO31662 = optioner.Some(iso31662Value)
	}

	actual.Aliases = row.Aliases

	if err := actual.Validate(); err != nil {
		return country.CountrySubdivision{}, errInvalidStoredFn("CountrySubdivision %s: %w", key, err)
	}

	return actual, nil
}

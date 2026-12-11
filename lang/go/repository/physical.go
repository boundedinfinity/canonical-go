package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
)

// driverLicenseRepository is the DriverLicense operations reachable through
// Repository.Credential().Physical().DriverLicense().
var _ resolve.Resolver[id.ID, driver_license.DriverLicense] = (*driverLicenseRepository)(nil)

type driverLicenseRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *driverLicenseRepository) Save(ctx context.Context, value driver_license.DriverLicense) (driver_license.DriverLicense, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *driverLicenseRepository) insert(ctx context.Context, value driver_license.DriverLicense) (driver_license.DriverLicense, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return driver_license.DriverLicense{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertDriverLicense(ctx, q, this.dialect, value)
	})

	if err != nil {
		return driver_license.DriverLicense{}, err
	}

	return value, nil
}

func (this *driverLicenseRepository) update(ctx context.Context, value driver_license.DriverLicense) (driver_license.DriverLicense, error) {
	if value.Id.IsZero() {
		return driver_license.DriverLicense{}, errInvalidIdFn("DriverLicense id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return driver_license.DriverLicense{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateDriverLicense(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return driver_license.DriverLicense{}, errNotFoundFn("DriverLicense %s", value.Id)
	}

	if err != nil {
		return driver_license.DriverLicense{}, err
	}

	return value, nil
}

// Get reads a DriverLicense by ID and validates it.
func (this *driverLicenseRepository) Get(ctx context.Context, key id.ID) (driver_license.DriverLicense, error) {
	return readDriverLicense(ctx, this.db, this.dialect, key)
}

// Delete deletes a DriverLicense by ID.
func (this *driverLicenseRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteDriverLicense(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("DriverLicense %s", key)
	}

	return err
}

// Resolve returns the driver's license with the given ID.
func (this *driverLicenseRepository) Resolve(key id.ID) (driver_license.DriverLicense, error) {
	return this.Get(context.Background(), key)
}

// readDriverLicense reads a DriverLicense by ID, resolves its issuing country,
// and validates it.
func readDriverLicense(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (driver_license.DriverLicense, error) {
	row, err := database.GetDriverLicense(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return driver_license.DriverLicense{}, errNotFoundFn("DriverLicense %s", key)
	}

	if err != nil {
		return driver_license.DriverLicense{}, err
	}

	issuingCountry, err := readCountry(ctx, q, d, row.IssuingCountry)

	if err != nil {
		return driver_license.DriverLicense{}, err
	}

	actual := driver_license.DriverLicense{
		Id:             row.Id,
		Number:         row.Number,
		IssuingCountry: issuingCountry,
		IssuedDate:     row.IssuedDate,
		ExpiryDate:     row.ExpiryDate,
	}

	if err := actual.Validate(); err != nil {
		return driver_license.DriverLicense{}, errInvalidStoredFn("DriverLicense %s: %w", key, err)
	}

	return actual, nil
}

// passportRepository is the Passport operations reachable through
// Repository.Credential().Physical().Passport().
var _ resolve.Resolver[id.ID, passport.Passport] = (*passportRepository)(nil)

type passportRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *passportRepository) Save(ctx context.Context, value passport.Passport) (passport.Passport, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *passportRepository) insert(ctx context.Context, value passport.Passport) (passport.Passport, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return passport.Passport{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertPassport(ctx, q, this.dialect, value)
	})

	if err != nil {
		return passport.Passport{}, err
	}

	return value, nil
}

func (this *passportRepository) update(ctx context.Context, value passport.Passport) (passport.Passport, error) {
	if value.Id.IsZero() {
		return passport.Passport{}, errInvalidIdFn("Passport id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return passport.Passport{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdatePassport(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return passport.Passport{}, errNotFoundFn("Passport %s", value.Id)
	}

	if err != nil {
		return passport.Passport{}, err
	}

	return value, nil
}

// Get reads a Passport by ID and validates it.
func (this *passportRepository) Get(ctx context.Context, key id.ID) (passport.Passport, error) {
	return readPassport(ctx, this.db, this.dialect, key)
}

// Delete deletes a Passport by ID.
func (this *passportRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeletePassport(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Passport %s", key)
	}

	return err
}

// Resolve returns the passport with the given ID.
func (this *passportRepository) Resolve(key id.ID) (passport.Passport, error) {
	return this.Get(context.Background(), key)
}

// readPassport reads a Passport by ID, resolves its issuing country, and
// validates it.
func readPassport(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (passport.Passport, error) {
	row, err := database.GetPassport(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return passport.Passport{}, errNotFoundFn("Passport %s", key)
	}

	if err != nil {
		return passport.Passport{}, err
	}

	issuingCountry, err := readCountry(ctx, q, d, row.IssuingCountry)

	if err != nil {
		return passport.Passport{}, err
	}

	actual := passport.Passport{
		Id:             row.Id,
		Number:         row.Number,
		IssuingCountry: issuingCountry,
		IssuedDate:     row.IssuedDate,
		ExpiryDate:     row.ExpiryDate,
	}

	if err := actual.Validate(); err != nil {
		return passport.Passport{}, errInvalidStoredFn("Passport %s: %w", key, err)
	}

	return actual, nil
}

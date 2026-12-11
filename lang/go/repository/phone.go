package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/phone-number"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
)

// phoneNumberRepository is the PhoneNumber operations reachable through
// Repository.Phone().PhoneNumber().
var _ resolve.Resolver[id.ID, phone_number.PhoneNumber] = (*phoneNumberRepository)(nil)

type phoneNumberRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *phoneNumberRepository) Save(ctx context.Context, value phone_number.PhoneNumber) (phone_number.PhoneNumber, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *phoneNumberRepository) insert(ctx context.Context, value phone_number.PhoneNumber) (phone_number.PhoneNumber, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return phone_number.PhoneNumber{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertPhoneNumber(ctx, q, this.dialect, value)
	})

	if err != nil {
		return phone_number.PhoneNumber{}, err
	}

	return value, nil
}

func (this *phoneNumberRepository) update(ctx context.Context, value phone_number.PhoneNumber) (phone_number.PhoneNumber, error) {
	if value.Id.IsZero() {
		return phone_number.PhoneNumber{}, errInvalidIdFn("PhoneNumber id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return phone_number.PhoneNumber{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdatePhoneNumber(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return phone_number.PhoneNumber{}, errNotFoundFn("PhoneNumber %s", value.Id)
	}

	if err != nil {
		return phone_number.PhoneNumber{}, err
	}

	return value, nil
}

// Get reads a PhoneNumber by ID, resolves its region, and validates the result.
func (this *phoneNumberRepository) Get(ctx context.Context, key id.ID) (phone_number.PhoneNumber, error) {
	return readPhoneNumber(ctx, this.db, this.dialect, key)
}

// Delete deletes a PhoneNumber by ID.
func (this *phoneNumberRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeletePhoneNumber(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("PhoneNumber %s", key)
	}

	return err
}

// Resolve returns the PhoneNumber with the given ID.
func (this *phoneNumberRepository) Resolve(key id.ID) (phone_number.PhoneNumber, error) {
	return this.Get(context.Background(), key)
}

func (this *phoneNumberRepository) requireRefs(ctx context.Context, q database.Querier, value phone_number.PhoneNumber) error {
	if _, err := database.GetISO3166(ctx, q, this.dialect, value.Region.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("ISO3166 %s", value.Region.Id)
		}

		return err
	}

	return nil
}

// readPhoneNumber reads a PhoneNumber by ID, resolves its region, and validates
// it.
func readPhoneNumber(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (phone_number.PhoneNumber, error) {
	row, err := database.GetPhoneNumber(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return phone_number.PhoneNumber{}, errNotFoundFn("PhoneNumber %s", key)
	}

	if err != nil {
		return phone_number.PhoneNumber{}, err
	}

	region, err := readISO3166(ctx, q, d, row.Region)

	if err != nil {
		return phone_number.PhoneNumber{}, err
	}

	actual := phone_number.PhoneNumber{
		Id:                        row.Id,
		CountryCode:               row.CountryCode,
		NationalSignificantNumber: row.NationalSignificantNumber,
		E164:                      row.E164,
		Region:                    region,
		Extension:                 row.Extension,
	}

	if err := actual.Validate(); err != nil {
		return phone_number.PhoneNumber{}, errInvalidStoredFn("PhoneNumber %s: %w", key, err)
	}

	return actual, nil
}

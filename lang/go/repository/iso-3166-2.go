package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// iso31662Repository is the ISO31662 operations reachable through Repository.ISO31662.
var _ resolve.Resolver[id.ID, iso_3166_2.ISO31662] = (*iso31662Repository)(nil)

type iso31662Repository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *iso31662Repository) Save(ctx context.Context, value iso_3166_2.ISO31662) (iso_3166_2.ISO31662, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *iso31662Repository) insert(ctx context.Context, value iso_3166_2.ISO31662) (iso_3166_2.ISO31662, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return iso_3166_2.ISO31662{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertISO31662(ctx, q, this.dialect, value)
	})

	if err != nil {
		return iso_3166_2.ISO31662{}, err
	}

	return value, nil
}

func (this *iso31662Repository) update(ctx context.Context, value iso_3166_2.ISO31662) (iso_3166_2.ISO31662, error) {
	if value.Id.IsZero() {
		return iso_3166_2.ISO31662{}, errInvalidIdFn("ISO31662 id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return iso_3166_2.ISO31662{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateISO31662(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return iso_3166_2.ISO31662{}, errNotFoundFn("ISO31662 %s", value.Id)
	}

	if err != nil {
		return iso_3166_2.ISO31662{}, err
	}

	return value, nil
}

// Get reads a ISO31662 by ID, resolves its references, and validates the result.
func (this *iso31662Repository) Get(ctx context.Context, key id.ID) (iso_3166_2.ISO31662, error) {
	return readISO31662(ctx, this.db, this.dialect, key)
}

// Delete deletes a ISO31662 by ID.
func (this *iso31662Repository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteISO31662(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("ISO31662 %s", key)
	}

	return err
}

// Resolve implements the iso_3166_2.Resolver interface.
func (this *iso31662Repository) Resolve(key id.ID) (iso_3166_2.ISO31662, error) {
	return this.Get(context.Background(), key)
}

func (this *iso31662Repository) requireRefs(ctx context.Context, q database.Querier, value iso_3166_2.ISO31662) error {
	if _, err := database.GetISO3166(ctx, q, this.dialect, value.Country.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("ISO3166 %s", value.Country.Id)
		}

		return err
	}

	if value.Parent.Defined() {
		if _, err := database.GetISO31662(ctx, q, this.dialect, value.Parent.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ISO31662 %s", value.Parent.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readISO31662 reads a ISO31662 by ID, resolves its references, and validates it.
func readISO31662(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (iso_3166_2.ISO31662, error) {
	row, err := database.GetISO31662(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return iso_3166_2.ISO31662{}, errNotFoundFn("ISO31662 %s", key)
	}

	if err != nil {
		return iso_3166_2.ISO31662{}, err
	}

	actual := iso_3166_2.ISO31662{
		Id:            row.Id,
		Code:          row.Code,
		Name:          row.Name,
		Category:      row.Category,
		AlternateCode: row.AlternateCode,
		PreviousCode:  row.PreviousCode,
		Country:       iso_3166.ISO3166{},
		Parent:        optioner.None[iso_3166_2.ISO31662](),
	}

	countryValue, err := readISO3166(ctx, q, d, row.CountryId)

	if err != nil {
		return iso_3166_2.ISO31662{}, err
	}

	actual.Country = countryValue

	if row.ParentId.Defined() {
		parentValue, err := readISO31662(ctx, q, d, row.ParentId.Get())

		if err != nil {
			return iso_3166_2.ISO31662{}, err
		}

		actual.Parent = optioner.Some(parentValue)
	}

	if err := actual.Validate(); err != nil {
		return iso_3166_2.ISO31662{}, errInvalidStoredFn("ISO31662 %s: %w", key, err)
	}

	return actual, nil
}

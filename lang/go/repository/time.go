package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
)

// dateCategoryRepository is the DateCategory operations reachable through Repository.DateCategory.
var _ resolve.Resolver[id.ID, time.DateCategory] = (*dateCategoryRepository)(nil)

type dateCategoryRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *dateCategoryRepository) Save(ctx context.Context, value time.DateCategory) (time.DateCategory, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *dateCategoryRepository) insert(ctx context.Context, value time.DateCategory) (time.DateCategory, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return time.DateCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertDateCategory(ctx, q, this.dialect, value)
	})

	if err != nil {
		return time.DateCategory{}, err
	}

	return value, nil
}

func (this *dateCategoryRepository) update(ctx context.Context, value time.DateCategory) (time.DateCategory, error) {
	if value.Id.IsZero() {
		return time.DateCategory{}, errInvalidIdFn("DateCategory id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return time.DateCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateDateCategory(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return time.DateCategory{}, errNotFoundFn("DateCategory %s", value.Id)
	}

	if err != nil {
		return time.DateCategory{}, err
	}

	return value, nil
}

// Get reads a DateCategory by ID, resolves its references, and validates the result.
func (this *dateCategoryRepository) Get(ctx context.Context, key id.ID) (time.DateCategory, error) {
	return readDateCategory(ctx, this.db, this.dialect, key)
}

// Delete deletes a DateCategory by ID.
func (this *dateCategoryRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteDateCategory(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("DateCategory %s", key)
	}

	return err
}

// Resolve implements the time.Resolver interface.
func (this *dateCategoryRepository) Resolve(key id.ID) (time.DateCategory, error) {
	return this.Get(context.Background(), key)
}

// readDateCategory reads a DateCategory by ID, resolves its references, and validates it.
func readDateCategory(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (time.DateCategory, error) {
	row, err := database.GetDateCategory(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return time.DateCategory{}, errNotFoundFn("DateCategory %s", key)
	}

	if err != nil {
		return time.DateCategory{}, err
	}

	actual := time.DateCategory{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return time.DateCategory{}, errInvalidStoredFn("DateCategory %s: %w", key, err)
	}

	return actual, nil
}

// categorizedDateRepository is the CategorizedDate operations reachable through Repository.CategorizedDate.
var _ resolve.Resolver[id.ID, time.CategorizedDate] = (*categorizedDateRepository)(nil)

type categorizedDateRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *categorizedDateRepository) Save(ctx context.Context, value time.CategorizedDate) (time.CategorizedDate, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *categorizedDateRepository) insert(ctx context.Context, value time.CategorizedDate) (time.CategorizedDate, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return time.CategorizedDate{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertCategorizedDate(ctx, q, this.dialect, value)
	})

	if err != nil {
		return time.CategorizedDate{}, err
	}

	return value, nil
}

func (this *categorizedDateRepository) update(ctx context.Context, value time.CategorizedDate) (time.CategorizedDate, error) {
	if value.Id.IsZero() {
		return time.CategorizedDate{}, errInvalidIdFn("CategorizedDate id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return time.CategorizedDate{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateCategorizedDate(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return time.CategorizedDate{}, errNotFoundFn("CategorizedDate %s", value.Id)
	}

	if err != nil {
		return time.CategorizedDate{}, err
	}

	return value, nil
}

// Get reads a CategorizedDate by ID, resolves its references, and validates the result.
func (this *categorizedDateRepository) Get(ctx context.Context, key id.ID) (time.CategorizedDate, error) {
	return readCategorizedDate(ctx, this.db, this.dialect, key)
}

// Delete deletes a CategorizedDate by ID.
func (this *categorizedDateRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteCategorizedDate(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("CategorizedDate %s", key)
	}

	return err
}

// Resolve implements the time.Resolver interface.
func (this *categorizedDateRepository) Resolve(key id.ID) (time.CategorizedDate, error) {
	return this.Get(context.Background(), key)
}

func (this *categorizedDateRepository) requireRefs(ctx context.Context, q database.Querier, value time.CategorizedDate) error {
	if _, err := database.GetDateCategory(ctx, q, this.dialect, value.Category.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("DateCategory %s", value.Category.Id)
		}

		return err
	}

	return nil
}

// readCategorizedDate reads a CategorizedDate by ID, resolves its references, and validates it.
func readCategorizedDate(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (time.CategorizedDate, error) {
	row, err := database.GetCategorizedDate(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return time.CategorizedDate{}, errNotFoundFn("CategorizedDate %s", key)
	}

	if err != nil {
		return time.CategorizedDate{}, err
	}

	actual := time.CategorizedDate{
		Id:       row.Id,
		Date:     mustParseDate(row.Date),
		Category: time.DateCategory{},
	}

	categoryValue, err := readDateCategory(ctx, q, d, row.CategoryId)

	if err != nil {
		return time.CategorizedDate{}, err
	}

	actual.Category = categoryValue

	if err := actual.Validate(); err != nil {
		return time.CategorizedDate{}, errInvalidStoredFn("CategorizedDate %s: %w", key, err)
	}

	return actual, nil
}

// Load saves the embedded date categories. It never deletes.
func (this *dateCategoryRepository) Load(ctx context.Context) error {
	for _, value := range time.DateCategories {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

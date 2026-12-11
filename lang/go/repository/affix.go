package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
)

// prefixCategoryRepository is the PrefixCategory operations reachable through Repository.PrefixCategory.
var _ resolve.Resolver[id.ID, affix.PrefixCategory] = (*prefixCategoryRepository)(nil)

type prefixCategoryRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *prefixCategoryRepository) Save(ctx context.Context, value affix.PrefixCategory) (affix.PrefixCategory, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *prefixCategoryRepository) insert(ctx context.Context, value affix.PrefixCategory) (affix.PrefixCategory, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return affix.PrefixCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertPrefixCategory(ctx, q, this.dialect, value)
	})

	if err != nil {
		return affix.PrefixCategory{}, err
	}

	return value, nil
}

func (this *prefixCategoryRepository) update(ctx context.Context, value affix.PrefixCategory) (affix.PrefixCategory, error) {
	if value.Id.IsZero() {
		return affix.PrefixCategory{}, errInvalidIdFn("PrefixCategory id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return affix.PrefixCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdatePrefixCategory(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return affix.PrefixCategory{}, errNotFoundFn("PrefixCategory %s", value.Id)
	}

	if err != nil {
		return affix.PrefixCategory{}, err
	}

	return value, nil
}

// Get reads a PrefixCategory by ID, resolves its references, and validates the result.
func (this *prefixCategoryRepository) Get(ctx context.Context, key id.ID) (affix.PrefixCategory, error) {
	return readPrefixCategory(ctx, this.db, this.dialect, key)
}

// Delete deletes a PrefixCategory by ID.
func (this *prefixCategoryRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeletePrefixCategory(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("PrefixCategory %s", key)
	}

	return err
}

// Resolve implements the affix.Resolver interface.
func (this *prefixCategoryRepository) Resolve(key id.ID) (affix.PrefixCategory, error) {
	return this.Get(context.Background(), key)
}

// readPrefixCategory reads a PrefixCategory by ID, resolves its references, and validates it.
func readPrefixCategory(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (affix.PrefixCategory, error) {
	row, err := database.GetPrefixCategory(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return affix.PrefixCategory{}, errNotFoundFn("PrefixCategory %s", key)
	}

	if err != nil {
		return affix.PrefixCategory{}, err
	}

	actual := affix.PrefixCategory{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return affix.PrefixCategory{}, errInvalidStoredFn("PrefixCategory %s: %w", key, err)
	}

	return actual, nil
}

// suffixCategoryRepository is the SuffixCategory operations reachable through Repository.SuffixCategory.
var _ resolve.Resolver[id.ID, affix.SuffixCategory] = (*suffixCategoryRepository)(nil)

type suffixCategoryRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *suffixCategoryRepository) Save(ctx context.Context, value affix.SuffixCategory) (affix.SuffixCategory, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *suffixCategoryRepository) insert(ctx context.Context, value affix.SuffixCategory) (affix.SuffixCategory, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return affix.SuffixCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertSuffixCategory(ctx, q, this.dialect, value)
	})

	if err != nil {
		return affix.SuffixCategory{}, err
	}

	return value, nil
}

func (this *suffixCategoryRepository) update(ctx context.Context, value affix.SuffixCategory) (affix.SuffixCategory, error) {
	if value.Id.IsZero() {
		return affix.SuffixCategory{}, errInvalidIdFn("SuffixCategory id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return affix.SuffixCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateSuffixCategory(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return affix.SuffixCategory{}, errNotFoundFn("SuffixCategory %s", value.Id)
	}

	if err != nil {
		return affix.SuffixCategory{}, err
	}

	return value, nil
}

// Get reads a SuffixCategory by ID, resolves its references, and validates the result.
func (this *suffixCategoryRepository) Get(ctx context.Context, key id.ID) (affix.SuffixCategory, error) {
	return readSuffixCategory(ctx, this.db, this.dialect, key)
}

// Delete deletes a SuffixCategory by ID.
func (this *suffixCategoryRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteSuffixCategory(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("SuffixCategory %s", key)
	}

	return err
}

// Resolve implements the affix.Resolver interface.
func (this *suffixCategoryRepository) Resolve(key id.ID) (affix.SuffixCategory, error) {
	return this.Get(context.Background(), key)
}

// readSuffixCategory reads a SuffixCategory by ID, resolves its references, and validates it.
func readSuffixCategory(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (affix.SuffixCategory, error) {
	row, err := database.GetSuffixCategory(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return affix.SuffixCategory{}, errNotFoundFn("SuffixCategory %s", key)
	}

	if err != nil {
		return affix.SuffixCategory{}, err
	}

	actual := affix.SuffixCategory{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return affix.SuffixCategory{}, errInvalidStoredFn("SuffixCategory %s: %w", key, err)
	}

	return actual, nil
}

// prefixRepository is the Prefix operations reachable through Repository.Prefix.
var _ resolve.Resolver[id.ID, affix.Prefix] = (*prefixRepository)(nil)

type prefixRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *prefixRepository) Save(ctx context.Context, value affix.Prefix) (affix.Prefix, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *prefixRepository) insert(ctx context.Context, value affix.Prefix) (affix.Prefix, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return affix.Prefix{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertPrefix(ctx, q, this.dialect, value)
	})

	if err != nil {
		return affix.Prefix{}, err
	}

	return value, nil
}

func (this *prefixRepository) update(ctx context.Context, value affix.Prefix) (affix.Prefix, error) {
	if value.Id.IsZero() {
		return affix.Prefix{}, errInvalidIdFn("Prefix id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return affix.Prefix{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdatePrefix(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return affix.Prefix{}, errNotFoundFn("Prefix %s", value.Id)
	}

	if err != nil {
		return affix.Prefix{}, err
	}

	return value, nil
}

// Get reads a Prefix by ID, resolves its references, and validates the result.
func (this *prefixRepository) Get(ctx context.Context, key id.ID) (affix.Prefix, error) {
	return readPrefix(ctx, this.db, this.dialect, key)
}

// Delete deletes a Prefix by ID.
func (this *prefixRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeletePrefix(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Prefix %s", key)
	}

	return err
}

// Resolve implements the affix.Resolver interface.
func (this *prefixRepository) Resolve(key id.ID) (affix.Prefix, error) {
	return this.Get(context.Background(), key)
}

func (this *prefixRepository) requireRefs(ctx context.Context, q database.Querier, value affix.Prefix) error {
	if _, err := database.GetPrefixCategory(ctx, q, this.dialect, value.Category.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("PrefixCategory %s", value.Category.Id)
		}

		return err
	}

	return nil
}

// readPrefix reads a Prefix by ID, resolves its references, and validates it.
func readPrefix(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (affix.Prefix, error) {
	row, err := database.GetPrefix(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return affix.Prefix{}, errNotFoundFn("Prefix %s", key)
	}

	if err != nil {
		return affix.Prefix{}, err
	}

	actual := affix.Prefix{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
		Category:    affix.PrefixCategory{},
	}

	categoryValue, err := readPrefixCategory(ctx, q, d, row.CategoryId)

	if err != nil {
		return affix.Prefix{}, err
	}

	actual.Category = categoryValue

	actual.Abbreviations = row.Abbreviations

	if err := actual.Validate(); err != nil {
		return affix.Prefix{}, errInvalidStoredFn("Prefix %s: %w", key, err)
	}

	return actual, nil
}

// suffixRepository is the Suffix operations reachable through Repository.Suffix.
var _ resolve.Resolver[id.ID, affix.Suffix] = (*suffixRepository)(nil)

type suffixRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *suffixRepository) Save(ctx context.Context, value affix.Suffix) (affix.Suffix, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *suffixRepository) insert(ctx context.Context, value affix.Suffix) (affix.Suffix, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return affix.Suffix{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertSuffix(ctx, q, this.dialect, value)
	})

	if err != nil {
		return affix.Suffix{}, err
	}

	return value, nil
}

func (this *suffixRepository) update(ctx context.Context, value affix.Suffix) (affix.Suffix, error) {
	if value.Id.IsZero() {
		return affix.Suffix{}, errInvalidIdFn("Suffix id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return affix.Suffix{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateSuffix(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return affix.Suffix{}, errNotFoundFn("Suffix %s", value.Id)
	}

	if err != nil {
		return affix.Suffix{}, err
	}

	return value, nil
}

// Get reads a Suffix by ID, resolves its references, and validates the result.
func (this *suffixRepository) Get(ctx context.Context, key id.ID) (affix.Suffix, error) {
	return readSuffix(ctx, this.db, this.dialect, key)
}

// Delete deletes a Suffix by ID.
func (this *suffixRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteSuffix(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Suffix %s", key)
	}

	return err
}

// Resolve implements the affix.Resolver interface.
func (this *suffixRepository) Resolve(key id.ID) (affix.Suffix, error) {
	return this.Get(context.Background(), key)
}

func (this *suffixRepository) requireRefs(ctx context.Context, q database.Querier, value affix.Suffix) error {
	if _, err := database.GetSuffixCategory(ctx, q, this.dialect, value.Category.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("SuffixCategory %s", value.Category.Id)
		}

		return err
	}

	return nil
}

// readSuffix reads a Suffix by ID, resolves its references, and validates it.
func readSuffix(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (affix.Suffix, error) {
	row, err := database.GetSuffix(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return affix.Suffix{}, errNotFoundFn("Suffix %s", key)
	}

	if err != nil {
		return affix.Suffix{}, err
	}

	actual := affix.Suffix{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
		Category:    affix.SuffixCategory{},
	}

	categoryValue, err := readSuffixCategory(ctx, q, d, row.CategoryId)

	if err != nil {
		return affix.Suffix{}, err
	}

	actual.Category = categoryValue

	actual.Abbreviations = row.Abbreviations

	if err := actual.Validate(); err != nil {
		return affix.Suffix{}, errInvalidStoredFn("Suffix %s: %w", key, err)
	}

	return actual, nil
}

// Load saves the embedded prefix categories. It never deletes.
func (this *prefixCategoryRepository) Load(ctx context.Context) error {
	values, errs := affix.LoadPrefixCategories(ctx, affix.PrefixCategoryJSON)

	for dto := range values {
		value, err := dto.ToModel()

		if err != nil {
			return err
		}

		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	for err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}

// Load saves the embedded suffix categories. It never deletes.
func (this *suffixCategoryRepository) Load(ctx context.Context) error {
	values, errs := affix.LoadSuffixCategories(ctx, affix.SuffixCategoryJSON)

	for dto := range values {
		value, err := dto.ToModel()

		if err != nil {
			return err
		}

		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	for err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}

// Load saves the embedded prefixes after their categories. It never deletes.
func (this *prefixRepository) Load(ctx context.Context) error {
	values, errs := affix.LoadPrefixes(ctx, affix.PrefixJSON)
	resolver := resolve.Func[id.ID, affix.PrefixCategory](func(key id.ID) (affix.PrefixCategory, error) {
		return readPrefixCategory(ctx, this.db, this.dialect, key)
	})

	for dto := range values {
		value, err := dto.ToModel(resolver)

		if err != nil {
			return err
		}

		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	for err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}

// Load saves the embedded suffixes after their categories. It never deletes.
func (this *suffixRepository) Load(ctx context.Context) error {
	values, errs := affix.LoadSuffixes(ctx, affix.SuffixJSON)
	resolver := resolve.Func[id.ID, affix.SuffixCategory](func(key id.ID) (affix.SuffixCategory, error) {
		return readSuffixCategory(ctx, this.db, this.dialect, key)
	})

	for dto := range values {
		value, err := dto.ToModel(resolver)

		if err != nil {
			return err
		}

		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	for err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}

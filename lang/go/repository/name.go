package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
)

// nameCategoryRepository is the NameCategory operations reachable through Repository.NameCategory.
var _ resolve.Resolver[id.ID, name.NameCategory] = (*nameCategoryRepository)(nil)

type nameCategoryRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *nameCategoryRepository) Save(ctx context.Context, value name.NameCategory) (name.NameCategory, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *nameCategoryRepository) insert(ctx context.Context, value name.NameCategory) (name.NameCategory, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return name.NameCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertNameCategory(ctx, q, this.dialect, value)
	})

	if err != nil {
		return name.NameCategory{}, err
	}

	return value, nil
}

func (this *nameCategoryRepository) update(ctx context.Context, value name.NameCategory) (name.NameCategory, error) {
	if value.Id.IsZero() {
		return name.NameCategory{}, errInvalidIdFn("NameCategory id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return name.NameCategory{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateNameCategory(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return name.NameCategory{}, errNotFoundFn("NameCategory %s", value.Id)
	}

	if err != nil {
		return name.NameCategory{}, err
	}

	return value, nil
}

// Get reads a NameCategory by ID, resolves its references, and validates the result.
func (this *nameCategoryRepository) Get(ctx context.Context, key id.ID) (name.NameCategory, error) {
	return readNameCategory(ctx, this.db, this.dialect, key)
}

// Delete deletes a NameCategory by ID.
func (this *nameCategoryRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteNameCategory(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("NameCategory %s", key)
	}

	return err
}

// Resolve implements the name.Resolver interface.
func (this *nameCategoryRepository) Resolve(key id.ID) (name.NameCategory, error) {
	return this.Get(context.Background(), key)
}

// readNameCategory reads a NameCategory by ID, resolves its references, and validates it.
func readNameCategory(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (name.NameCategory, error) {
	row, err := database.GetNameCategory(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return name.NameCategory{}, errNotFoundFn("NameCategory %s", key)
	}

	if err != nil {
		return name.NameCategory{}, err
	}

	actual := name.NameCategory{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return name.NameCategory{}, errInvalidStoredFn("NameCategory %s: %w", key, err)
	}

	return actual, nil
}

// nameRepository is the Name operations reachable through Repository.Name.
var _ resolve.Resolver[id.ID, name.Name] = (*nameRepository)(nil)

type nameRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *nameRepository) Save(ctx context.Context, value name.Name) (name.Name, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *nameRepository) insert(ctx context.Context, value name.Name) (name.Name, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return name.Name{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertName(ctx, q, this.dialect, value)
	})

	if err != nil {
		return name.Name{}, err
	}

	return value, nil
}

func (this *nameRepository) update(ctx context.Context, value name.Name) (name.Name, error) {
	if value.Id.IsZero() {
		return name.Name{}, errInvalidIdFn("Name id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return name.Name{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateName(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return name.Name{}, errNotFoundFn("Name %s", value.Id)
	}

	if err != nil {
		return name.Name{}, err
	}

	return value, nil
}

// Get reads a Name by ID, resolves its references, and validates the result.
func (this *nameRepository) Get(ctx context.Context, key id.ID) (name.Name, error) {
	return readName(ctx, this.db, this.dialect, key)
}

// Delete deletes a Name by ID.
func (this *nameRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteName(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Name %s", key)
	}

	return err
}

// Resolve implements the name.Resolver interface.
func (this *nameRepository) Resolve(key id.ID) (name.Name, error) {
	return this.Get(context.Background(), key)
}

func (this *nameRepository) requireRefs(ctx context.Context, q database.Querier, value name.Name) error {
	if value.Prefixes.Defined() {
		for _, referenced := range value.Prefixes.Get() {
			if _, err := database.GetPrefix(ctx, q, this.dialect, referenced.Id); err != nil {
				if errors.Is(err, database.ErrNotFound) {
					return errNotFoundFn("Prefix %s", referenced.Id)
				}

				return err
			}
		}
	}

	if value.Suffixes.Defined() {
		for _, referenced := range value.Suffixes.Get() {
			if _, err := database.GetSuffix(ctx, q, this.dialect, referenced.Id); err != nil {
				if errors.Is(err, database.ErrNotFound) {
					return errNotFoundFn("Suffix %s", referenced.Id)
				}

				return err
			}
		}
	}

	if value.Labels.Defined() {
		for _, referenced := range value.Labels.Get() {
			if _, err := database.GetLabel(ctx, q, this.dialect, referenced.Id); err != nil {
				if errors.Is(err, database.ErrNotFound) {
					return errNotFoundFn("Label %s", referenced.Id)
				}

				return err
			}
		}
	}

	return nil
}

// readName reads a Name by ID, resolves its references, and validates it.
func readName(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (name.Name, error) {
	row, err := database.GetName(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return name.Name{}, errNotFoundFn("Name %s", key)
	}

	if err != nil {
		return name.Name{}, err
	}

	actual := name.Name{
		Id:         row.Id,
		GivenName:  row.GivenName,
		FamilyName: row.FamilyName,
		Prefixes:   optioner.None[[]affix.Prefix](),
		Suffixes:   optioner.None[[]affix.Suffix](),
		Labels:     optioner.None[[]label.Label](),
	}

	if row.PrefixesIds.Defined() && len(row.PrefixesIds.Get()) > 0 {
	}
	if row.SuffixesIds.Defined() && len(row.SuffixesIds.Get()) > 0 {
	}
	if row.LabelsIds.Defined() && len(row.LabelsIds.Get()) > 0 {
	}
	if row.PrefixesIds.Defined() && len(row.PrefixesIds.Get()) > 0 {
		prefixesValues := make([]affix.Prefix, 0, len(row.PrefixesIds.Get()))

		for _, referenced := range row.PrefixesIds.Get() {
			value, err := readPrefix(ctx, q, d, referenced)

			if err != nil {
				return name.Name{}, err
			}

			prefixesValues = append(prefixesValues, value)
		}

		actual.Prefixes = optioner.Some(prefixesValues)
	}

	if row.SuffixesIds.Defined() && len(row.SuffixesIds.Get()) > 0 {
		suffixesValues := make([]affix.Suffix, 0, len(row.SuffixesIds.Get()))

		for _, referenced := range row.SuffixesIds.Get() {
			value, err := readSuffix(ctx, q, d, referenced)

			if err != nil {
				return name.Name{}, err
			}

			suffixesValues = append(suffixesValues, value)
		}

		actual.Suffixes = optioner.Some(suffixesValues)
	}

	if row.LabelsIds.Defined() && len(row.LabelsIds.Get()) > 0 {
		labelsValues := make([]label.Label, 0, len(row.LabelsIds.Get()))

		for _, referenced := range row.LabelsIds.Get() {
			value, err := readLabel(ctx, q, d, referenced)

			if err != nil {
				return name.Name{}, err
			}

			labelsValues = append(labelsValues, value)
		}

		actual.Labels = optioner.Some(labelsValues)
	}

	actual.MiddleNames = row.MiddleNames

	if err := actual.Validate(); err != nil {
		return name.Name{}, errInvalidStoredFn("Name %s: %w", key, err)
	}

	return actual, nil
}

// categorizedNameRepository is the CategorizedName operations reachable through Repository.CategorizedName.
var _ resolve.Resolver[id.ID, name.CategorizedName] = (*categorizedNameRepository)(nil)

type categorizedNameRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *categorizedNameRepository) Save(ctx context.Context, value name.CategorizedName) (name.CategorizedName, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *categorizedNameRepository) insert(ctx context.Context, value name.CategorizedName) (name.CategorizedName, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return name.CategorizedName{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertCategorizedName(ctx, q, this.dialect, value)
	})

	if err != nil {
		return name.CategorizedName{}, err
	}

	return value, nil
}

func (this *categorizedNameRepository) update(ctx context.Context, value name.CategorizedName) (name.CategorizedName, error) {
	if value.Id.IsZero() {
		return name.CategorizedName{}, errInvalidIdFn("CategorizedName id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return name.CategorizedName{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		existing, err := database.GetCategorizedName(ctx, q, this.dialect, value.Id)

		if err != nil && !errors.Is(err, database.ErrNotFound) {
			return err
		}

		if err := database.UpdateCategorizedName(ctx, q, this.dialect, value); err != nil {
			return err
		}

		if err == nil && existing.NameId != value.Name.Id {
			if err := deleteIfPresent(ctx, q, this.dialect, existing.NameId, database.DeleteName); err != nil {
				return err
			}
		}

		return nil
	})

	if errors.Is(err, database.ErrNotFound) {
		return name.CategorizedName{}, errNotFoundFn("CategorizedName %s", value.Id)
	}

	if err != nil {
		return name.CategorizedName{}, err
	}

	return value, nil
}

// Get reads a CategorizedName by ID, resolves its references, and validates the result.
func (this *categorizedNameRepository) Get(ctx context.Context, key id.ID) (name.CategorizedName, error) {
	return readCategorizedName(ctx, this.db, this.dialect, key)
}

// Delete deletes a CategorizedName by ID.
func (this *categorizedNameRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteCategorizedName(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("CategorizedName %s", key)
	}

	return err
}

// Resolve implements the name.Resolver interface.
func (this *categorizedNameRepository) Resolve(key id.ID) (name.CategorizedName, error) {
	return this.Get(context.Background(), key)
}

func (this *categorizedNameRepository) requireRefs(ctx context.Context, q database.Querier, value name.CategorizedName) error {
	if _, err := database.GetName(ctx, q, this.dialect, value.Name.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("Name %s", value.Name.Id)
		}

		return err
	}

	if _, err := database.GetNameCategory(ctx, q, this.dialect, value.Category.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("NameCategory %s", value.Category.Id)
		}

		return err
	}

	return nil
}

// readCategorizedName reads a CategorizedName by ID, resolves its references, and validates it.
func readCategorizedName(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (name.CategorizedName, error) {
	row, err := database.GetCategorizedName(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return name.CategorizedName{}, errNotFoundFn("CategorizedName %s", key)
	}

	if err != nil {
		return name.CategorizedName{}, err
	}

	actual := name.CategorizedName{
		Id:           row.Id,
		Name:         name.Name{},
		Category:     name.NameCategory{},
		ActivePeriod: row.ActivePeriod,
	}

	nameValue, err := readName(ctx, q, d, row.NameId)

	if err != nil {
		return name.CategorizedName{}, err
	}

	actual.Name = nameValue

	categoryValue, err := readNameCategory(ctx, q, d, row.CategoryId)

	if err != nil {
		return name.CategorizedName{}, err
	}

	actual.Category = categoryValue

	if err := actual.Validate(); err != nil {
		return name.CategorizedName{}, errInvalidStoredFn("CategorizedName %s: %w", key, err)
	}

	return actual, nil
}

// nameFormatterRepository is the NameFormatter operations reachable through Repository.NameFormatter.
var _ resolve.Resolver[id.ID, name.NameFormatter] = (*nameFormatterRepository)(nil)

type nameFormatterRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *nameFormatterRepository) Save(ctx context.Context, value name.NameFormatter) (name.NameFormatter, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *nameFormatterRepository) insert(ctx context.Context, value name.NameFormatter) (name.NameFormatter, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return name.NameFormatter{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertNameFormatter(ctx, q, this.dialect, value)
	})

	if err != nil {
		return name.NameFormatter{}, err
	}

	return value, nil
}

func (this *nameFormatterRepository) update(ctx context.Context, value name.NameFormatter) (name.NameFormatter, error) {
	if value.Id.IsZero() {
		return name.NameFormatter{}, errInvalidIdFn("NameFormatter id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return name.NameFormatter{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateNameFormatter(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return name.NameFormatter{}, errNotFoundFn("NameFormatter %s", value.Id)
	}

	if err != nil {
		return name.NameFormatter{}, err
	}

	return value, nil
}

// Get reads a NameFormatter by ID, resolves its references, and validates the result.
func (this *nameFormatterRepository) Get(ctx context.Context, key id.ID) (name.NameFormatter, error) {
	return readNameFormatter(ctx, this.db, this.dialect, key)
}

// Delete deletes a NameFormatter by ID.
func (this *nameFormatterRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteNameFormatter(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("NameFormatter %s", key)
	}

	return err
}

// Resolve implements the name.Resolver interface.
func (this *nameFormatterRepository) Resolve(key id.ID) (name.NameFormatter, error) {
	return this.Get(context.Background(), key)
}

// readNameFormatter reads a NameFormatter by ID, resolves its references, and validates it.
func readNameFormatter(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (name.NameFormatter, error) {
	row, err := database.GetNameFormatter(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return name.NameFormatter{}, errNotFoundFn("NameFormatter %s", key)
	}

	if err != nil {
		return name.NameFormatter{}, err
	}

	actual := name.NameFormatter{
		Id:          row.Id,
		Name:        row.Name,
		Description: row.Description,
		Pattern:     row.Pattern,
	}

	if err := actual.Validate(); err != nil {
		return name.NameFormatter{}, errInvalidStoredFn("NameFormatter %s: %w", key, err)
	}

	return actual, nil
}

// Load saves the embedded name categories and name formatters. It never
// deletes.
func (this *nameCategoryRepository) Load(ctx context.Context) error {
	for _, value := range name.NameCategories {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

// Load saves the embedded name formatters. It never deletes.
func (this *nameFormatterRepository) Load(ctx context.Context) error {
	for _, value := range name.NameFormatters {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

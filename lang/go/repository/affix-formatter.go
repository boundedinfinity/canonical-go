package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// affixFormatterRepository is the Affix Formatter operations reachable through
// Repository.AffixFormatter.
var _ resolve.Resolver[id.ID, affix.AffixFormatter] = (*affixFormatterRepository)(nil)

type affixFormatterRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing. Every referenced category
// must already be stored.
func (this *affixFormatterRepository) Save(ctx context.Context, value affix.AffixFormatter) (affix.AffixFormatter, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *affixFormatterRepository) insert(ctx context.Context, value affix.AffixFormatter) (affix.AffixFormatter, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return affix.AffixFormatter{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireCategories(ctx, q, value); err != nil {
			return err
		}

		return database.InsertAffixFormatter(ctx, q, this.dialect, value)
	})

	if err != nil {
		return affix.AffixFormatter{}, err
	}

	return value, nil
}

func (this *affixFormatterRepository) update(ctx context.Context, value affix.AffixFormatter) (affix.AffixFormatter, error) {
	if value.Id.IsZero() {
		return affix.AffixFormatter{}, errInvalidIdFn("affix formatter id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return affix.AffixFormatter{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireCategories(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateAffixFormatter(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return affix.AffixFormatter{}, errNotFoundFn("affix formatter %s", value.Id)
	}

	if err != nil {
		return affix.AffixFormatter{}, err
	}

	return value, nil
}

// Get reads an Affix Formatter by ID, resolves its categories, and validates it.
func (this *affixFormatterRepository) Get(ctx context.Context, key id.ID) (affix.AffixFormatter, error) {
	return readAffixFormatter(ctx, this.db, this.dialect, key)
}

// Delete deletes an Affix Formatter by ID.
func (this *affixFormatterRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteAffixFormatter(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("affix formatter %s", key)
	}

	return err
}

// Resolve implements the affix.Resolver interface.
func (this *affixFormatterRepository) Resolve(key id.ID) (affix.AffixFormatter, error) {
	return this.Get(context.Background(), key)
}

func (this *affixFormatterRepository) requireCategories(ctx context.Context, q database.Querier, value affix.AffixFormatter) error {
	if value.Categories.Empty() {
		return nil
	}

	for _, category := range value.Categories.Get() {
		switch typed := category.(type) {
		case affix.PrefixCategory:
			if _, err := readPrefixCategory(ctx, q, this.dialect, typed.Id); err != nil {
				return err
			}
		case affix.SuffixCategory:
			if _, err := readSuffixCategory(ctx, q, this.dialect, typed.Id); err != nil {
				return err
			}
		}
	}

	return nil
}

// readAffixFormatter reads an Affix Formatter by ID, resolves its categories, and
// validates it.
func readAffixFormatter(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (affix.AffixFormatter, error) {
	row, err := database.GetAffixFormatter(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return affix.AffixFormatter{}, errNotFoundFn("affix formatter %s", key)
	}

	if err != nil {
		return affix.AffixFormatter{}, err
	}

	formatter := affix.AffixFormatter{
		Id:          row.Id,
		Kind:        row.Kind,
		Name:        row.Name,
		Description: row.Description,
		Abbreviate:  row.Abbreviate,
		Categories:  optioner.None[[]affix.AffixCategory](),
		Separator:   row.Separator,
	}

	if row.CategoryIds.Defined() && len(row.CategoryIds.Get()) > 0 {
		categories := make([]affix.AffixCategory, 0, len(row.CategoryIds.Get()))

		for _, categoryId := range row.CategoryIds.Get() {
			switch row.Kind {
			case affix.KindPrefix:
				category, err := readPrefixCategory(ctx, q, d, categoryId)

				if err != nil {
					return affix.AffixFormatter{}, err
				}

				categories = append(categories, category)
			case affix.KindSuffix:
				category, err := readSuffixCategory(ctx, q, d, categoryId)

				if err != nil {
					return affix.AffixFormatter{}, err
				}

				categories = append(categories, category)
			}
		}

		formatter.Categories = optioner.Some(categories)
	}

	if err := formatter.Validate(); err != nil {
		return affix.AffixFormatter{}, errInvalidStoredFn("affix formatter %s: %w", key, err)
	}

	return formatter, nil
}

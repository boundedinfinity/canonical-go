package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
)

// languageRepository is the Language operations reachable through Repository.Language.
var _ resolve.Resolver[id.ID, language.Language] = (*languageRepository)(nil)

type languageRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *languageRepository) Save(ctx context.Context, value language.Language) (language.Language, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *languageRepository) insert(ctx context.Context, value language.Language) (language.Language, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return language.Language{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertLanguage(ctx, q, this.dialect, value)
	})

	if err != nil {
		return language.Language{}, err
	}

	return value, nil
}

func (this *languageRepository) update(ctx context.Context, value language.Language) (language.Language, error) {
	if value.Id.IsZero() {
		return language.Language{}, errInvalidIdFn("Language id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return language.Language{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateLanguage(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return language.Language{}, errNotFoundFn("Language %s", value.Id)
	}

	if err != nil {
		return language.Language{}, err
	}

	return value, nil
}

// Get reads a Language by ID, resolves its references, and validates the result.
func (this *languageRepository) Get(ctx context.Context, key id.ID) (language.Language, error) {
	return readLanguage(ctx, this.db, this.dialect, key)
}

// Delete deletes a Language by ID.
func (this *languageRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteLanguage(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Language %s", key)
	}

	return err
}

// Resolve implements the language.Resolver interface.
func (this *languageRepository) Resolve(key id.ID) (language.Language, error) {
	return this.Get(context.Background(), key)
}

func (this *languageRepository) requireRefs(ctx context.Context, q database.Querier, value language.Language) error {
	if value.ISO639.Defined() {
		if _, err := database.GetISO639(ctx, q, this.dialect, value.ISO639.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ISO639 %s", value.ISO639.Get().Id)
			}

			return err
		}
	}

	if value.HL7Language.Defined() {
		if _, err := database.GetHL7Language(ctx, q, this.dialect, value.HL7Language.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("HL7Language %s", value.HL7Language.Get().Id)
			}

			return err
		}
	}

	return nil
}

// readLanguage reads a Language by ID, resolves its references, and validates it.
func readLanguage(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (language.Language, error) {
	row, err := database.GetLanguage(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return language.Language{}, errNotFoundFn("Language %s", key)
	}

	if err != nil {
		return language.Language{}, err
	}

	actual := language.Language{
		Id:          row.Id,
		Name:        row.Name,
		ISO639:      optioner.None[iso_639.ISO639](),
		HL7Language: optioner.None[hl7_language.HL7Language](),
	}

	if row.ISO639Id.Defined() {
		iso639Value, err := readISO639(ctx, q, d, row.ISO639Id.Get())

		if err != nil {
			return language.Language{}, err
		}

		actual.ISO639 = optioner.Some(iso639Value)
	}

	if row.HL7LanguageId.Defined() {
		hl7LanguageValue, err := readHL7Language(ctx, q, d, row.HL7LanguageId.Get())

		if err != nil {
			return language.Language{}, err
		}

		actual.HL7Language = optioner.Some(hl7LanguageValue)
	}

	actual.Aliases = row.Aliases

	if err := actual.Validate(); err != nil {
		return language.Language{}, errInvalidStoredFn("Language %s: %w", key, err)
	}

	return actual, nil
}

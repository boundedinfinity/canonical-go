package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/faceprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/fingerprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// faceprintRepository is the Faceprint operations reachable through
// Repository.Credential().Biometric().Faceprint().
type faceprintRepository struct {
	store
}

var _ resolve.Resolver[id.ID, faceprint.Faceprint] = (*faceprintRepository)(nil)

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *faceprintRepository) Save(ctx context.Context, value faceprint.Faceprint) (faceprint.Faceprint, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *faceprintRepository) insert(ctx context.Context, value faceprint.Faceprint) (faceprint.Faceprint, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return faceprint.Faceprint{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertFaceprint(ctx, q, this.dialect, value)
	})

	if err != nil {
		return faceprint.Faceprint{}, err
	}

	return value, nil
}

func (this *faceprintRepository) update(ctx context.Context, value faceprint.Faceprint) (faceprint.Faceprint, error) {
	if value.Id.IsZero() {
		return faceprint.Faceprint{}, errInvalidIdFn("Faceprint id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return faceprint.Faceprint{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateFaceprint(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return faceprint.Faceprint{}, errNotFoundFn("Faceprint %s", value.Id)
	}

	if err != nil {
		return faceprint.Faceprint{}, err
	}

	return value, nil
}

// Get reads a Faceprint by ID, resolves its references, and validates it.
func (this *faceprintRepository) Get(ctx context.Context, key id.ID) (faceprint.Faceprint, error) {
	return readFaceprint(ctx, this.db, this.dialect, key)
}

// Delete deletes a Faceprint by ID.
func (this *faceprintRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteFaceprint(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Faceprint %s", key)
	}

	return err
}

// Resolve implements the faceprint.Resolver interface.
func (this *faceprintRepository) Resolve(key id.ID) (faceprint.Faceprint, error) {
	return this.Get(context.Background(), key)
}

func (this *faceprintRepository) requireRefs(ctx context.Context, q database.Querier, value faceprint.Faceprint) error {
	if value.Person.Defined() {
		if _, err := database.GetPerson(ctx, q, this.dialect, value.Person.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("Person %s", value.Person.Get().Id)
			}

			return err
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

// readFaceprint reads a Faceprint by ID, resolves its references, and validates
// it.
func readFaceprint(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (faceprint.Faceprint, error) {
	row, err := database.GetFaceprint(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return faceprint.Faceprint{}, errNotFoundFn("Faceprint %s", key)
	}

	if err != nil {
		return faceprint.Faceprint{}, err
	}

	actual := faceprint.Faceprint{
		Id:          row.Id,
		Template:    row.Template,
		Description: row.Description,
		Person:      optioner.None[person.Person](),
		Labels:      optioner.None[[]label.Label](),
	}

	if row.PersonId.Defined() {
		value, err := readPerson(ctx, q, d, row.PersonId.Get())

		if err != nil {
			return faceprint.Faceprint{}, err
		}

		actual.Person = optioner.Some(value)
	}

	if row.LabelsIds.Defined() {
		values := make([]label.Label, 0, len(row.LabelsIds.Get()))

		for _, referenced := range row.LabelsIds.Get() {
			value, err := readLabel(ctx, q, d, referenced)

			if err != nil {
				return faceprint.Faceprint{}, err
			}

			values = append(values, value)
		}

		actual.Labels = optioner.Some(values)
	}

	if err := actual.Validate(); err != nil {
		return faceprint.Faceprint{}, errInvalidStoredFn("Faceprint %s: %w", key, err)
	}

	return actual, nil
}

// fingerprintRepository is the Fingerprint operations reachable through
// Repository.Credential().Biometric().Fingerprint().
type fingerprintRepository struct {
	store
}

var _ resolve.Resolver[id.ID, fingerprint.Fingerprint] = (*fingerprintRepository)(nil)

// Save validates the model, assigns an ID when it is None, and writes the model
// under its ID, inserting the row when it does not exist.
func (this *fingerprintRepository) Save(ctx context.Context, value fingerprint.Fingerprint) (fingerprint.Fingerprint, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if err == nil {
		return saved, nil
	}

	if errors.Is(err, database.ErrNotFound) {
		return this.insert(ctx, value)
	}

	return fingerprint.Fingerprint{}, err
}

func (this *fingerprintRepository) insert(ctx context.Context, value fingerprint.Fingerprint) (fingerprint.Fingerprint, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return fingerprint.Fingerprint{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertFingerprint(ctx, q, this.dialect, value)
	})

	if err != nil {
		return fingerprint.Fingerprint{}, err
	}

	return value, nil
}

func (this *fingerprintRepository) update(ctx context.Context, value fingerprint.Fingerprint) (fingerprint.Fingerprint, error) {
	if value.Id.IsZero() {
		return fingerprint.Fingerprint{}, errInvalidIdFn("Fingerprint id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return fingerprint.Fingerprint{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateFingerprint(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return fingerprint.Fingerprint{}, errNotFoundFn("Fingerprint %s", value.Id)
	}

	if err != nil {
		return fingerprint.Fingerprint{}, err
	}

	return value, nil
}

// Get reads a Fingerprint by ID, resolves its references, and validates it.
func (this *fingerprintRepository) Get(ctx context.Context, key id.ID) (fingerprint.Fingerprint, error) {
	return readFingerprint(ctx, this.db, this.dialect, key)
}

// Delete deletes a Fingerprint by ID.
func (this *fingerprintRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteFingerprint(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("Fingerprint %s", key)
	}

	return err
}

// Resolve implements the fingerprint.Resolver interface.
func (this *fingerprintRepository) Resolve(key id.ID) (fingerprint.Fingerprint, error) {
	return this.Get(context.Background(), key)
}

func (this *fingerprintRepository) requireRefs(ctx context.Context, q database.Querier, value fingerprint.Fingerprint) error {
	if value.Person.Defined() {
		if _, err := database.GetPerson(ctx, q, this.dialect, value.Person.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("Person %s", value.Person.Get().Id)
			}

			return err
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

// readFingerprint reads a Fingerprint by ID, resolves its references, and
// validates it.
func readFingerprint(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (fingerprint.Fingerprint, error) {
	row, err := database.GetFingerprint(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return fingerprint.Fingerprint{}, errNotFoundFn("Fingerprint %s", key)
	}

	if err != nil {
		return fingerprint.Fingerprint{}, err
	}

	actual := fingerprint.Fingerprint{
		Id:          row.Id,
		Template:    row.Template,
		Description: row.Description,
		Person:      optioner.None[person.Person](),
		Labels:      optioner.None[[]label.Label](),
	}

	if row.PersonId.Defined() {
		value, err := readPerson(ctx, q, d, row.PersonId.Get())

		if err != nil {
			return fingerprint.Fingerprint{}, err
		}

		actual.Person = optioner.Some(value)
	}

	if row.LabelsIds.Defined() {
		values := make([]label.Label, 0, len(row.LabelsIds.Get()))

		for _, referenced := range row.LabelsIds.Get() {
			value, err := readLabel(ctx, q, d, referenced)

			if err != nil {
				return fingerprint.Fingerprint{}, err
			}

			values = append(values, value)
		}

		actual.Labels = optioner.Some(values)
	}

	if err := actual.Validate(); err != nil {
		return fingerprint.Fingerprint{}, errInvalidStoredFn("Fingerprint %s: %w", key, err)
	}

	return actual, nil
}

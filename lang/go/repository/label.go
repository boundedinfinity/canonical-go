package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/query"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// labelRepository is the Label operations reachable through Repository.Label.
type labelRepository struct {
	store
}

var _ resolve.Resolver[id.ID, label.Label] = (*labelRepository)(nil)

// LabelQuery selects Labels. A nil field or empty query matches every value.
type LabelQuery struct {
	Name        *query.StringQuery[string]
	Acronym     *query.StringQuery[string]
	Description *query.StringQuery[string]
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *labelRepository) Save(ctx context.Context, value label.Label) (label.Label, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

// insert validates the model, assigns an ID when it is Nil, and writes it.
func (this *labelRepository) insert(ctx context.Context, value label.Label) (label.Label, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return label.Label{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertLabel(ctx, q, this.dialect, value)
	})

	if err != nil {
		return label.Label{}, err
	}

	return value, nil
}

// update validates the model and rewrites the stored Label by ID.
func (this *labelRepository) update(ctx context.Context, value label.Label) (label.Label, error) {
	if value.Id.IsZero() {
		return label.Label{}, errInvalidIdFn("label id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return label.Label{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateLabel(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return label.Label{}, errNotFoundFn("label %s", value.Id)
	}

	if err != nil {
		return label.Label{}, err
	}

	return value, nil
}

// Get reads a Label by ID and validates it.
func (this *labelRepository) Get(ctx context.Context, key id.ID) (label.Label, error) {
	return readLabel(ctx, this.db, this.dialect, key)
}

// Delete deletes a Label by ID.
func (this *labelRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteLabel(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("label %s", key)
	}

	return err
}

// Find reads every Label matching the query, ordered by internal key.
func (this *labelRepository) Find(ctx context.Context, filter LabelQuery) ([]label.Label, error) {
	databaseFilter, err := filter.databaseFilter()

	if err != nil {
		return nil, err
	}

	values, err := database.FindLabels(ctx, this.db, this.dialect, databaseFilter)

	if err != nil {
		return nil, err
	}

	for i, value := range values {
		if err := value.Validate(); err != nil {
			return nil, errInvalidStoredFn("label %s: %w", value.Id, err)
		}

		values[i] = value
	}

	return values, nil
}

// Load saves the embedded starter data set. It never deletes.
func (this *labelRepository) Load(ctx context.Context) error {
	for _, value := range label.LabelsData {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

// Resolve implements the label.Resolver interface, so a Label Group DTO's
// references can be filled from the repository.
func (this *labelRepository) Resolve(key id.ID) (label.Label, error) {
	return this.Get(context.Background(), key)
}

// readLabel reads a Label by ID and validates it. It is the lookup every
// namespace uses to resolve a Label reference.
func readLabel(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (label.Label, error) {
	value, err := database.GetLabel(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return label.Label{}, errNotFoundFn("label %s", key)
	}

	if err != nil {
		return label.Label{}, err
	}

	if err := value.Validate(); err != nil {
		return label.Label{}, errInvalidStoredFn("label %s: %w", key, err)
	}

	return value, nil
}

func (this LabelQuery) databaseFilter() (database.LabelFilter, error) {
	name, err := stringFilter(this.Name)

	if err != nil {
		return database.LabelFilter{}, err
	}

	acronym, err := stringFilter(this.Acronym)

	if err != nil {
		return database.LabelFilter{}, err
	}

	description, err := stringFilter(this.Description)

	if err != nil {
		return database.LabelFilter{}, err
	}

	return database.LabelFilter{Name: name, Acronym: acronym, Description: description}, nil
}

func stringFilter(value *query.StringQuery[string]) (database.StringFilter, error) {
	if value == nil {
		return database.StringFilter{}, nil
	}

	if err := value.Validate(); err != nil {
		return database.StringFilter{}, err
	}

	filter := database.StringFilter{
		Equals:    optioner.None[string](),
		NotEquals: optioner.None[string](),
		Contains:  optioner.None[string](),
	}

	if value.Equals.Defined() {
		filter.Equals = optioner.Some(string(value.Equals.Get()))
	}

	if value.NotEquals.Defined() {
		filter.NotEquals = optioner.Some(string(value.NotEquals.Get()))
	}

	if value.Contains.Defined() {
		filter.Contains = optioner.Some(string(value.Contains.Get()))
	}

	return filter, nil
}

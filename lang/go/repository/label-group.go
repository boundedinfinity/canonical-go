package repository

// Source of truth: docs/adr/0004-repository-accessors-per-model.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/query"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// labelGroupRepository is the Label Group operations reachable through
// Repository.LabelGroup.
type labelGroupRepository struct {
	store
}

// LabelGroupQuery selects Label Groups. A nil field or empty query matches
// every value; Labels matches groups containing any of the given label IDs.
type LabelGroupQuery struct {
	Name    *query.StringQuery[string]
	Acronym *query.StringQuery[string]
	Labels  optioner.Option[[]id.ID]
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing. Every referenced Label
// must already be stored.
func (this *labelGroupRepository) Save(ctx context.Context, value label.LabelGroup) (label.LabelGroup, error) {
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
// Every referenced Label must already be stored.
func (this *labelGroupRepository) insert(ctx context.Context, value label.LabelGroup) (label.LabelGroup, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return label.LabelGroup{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireLabels(ctx, q, value); err != nil {
			return err
		}

		return database.InsertLabelGroup(ctx, q, this.dialect, value)
	})

	if err != nil {
		return label.LabelGroup{}, err
	}

	return value, nil
}

// update validates the model and rewrites the stored Label Group by ID.
func (this *labelGroupRepository) update(ctx context.Context, value label.LabelGroup) (label.LabelGroup, error) {
	if value.Id.IsZero() {
		return label.LabelGroup{}, errInvalidIdFn("label group id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return label.LabelGroup{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireLabels(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateLabelGroup(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return label.LabelGroup{}, errNotFoundFn("label group %s", value.Id)
	}

	if err != nil {
		return label.LabelGroup{}, err
	}

	return value, nil
}

// Get reads a Label Group by ID, resolves its labels, and validates the
// result.
func (this *labelGroupRepository) Get(ctx context.Context, key id.ID) (label.LabelGroup, error) {
	row, err := database.GetLabelGroup(ctx, this.db, this.dialect, key)

	if errors.Is(err, database.ErrNotFound) {
		return label.LabelGroup{}, errNotFoundFn("label group %s", key)
	}

	if err != nil {
		return label.LabelGroup{}, err
	}

	return this.labelGroupFromRow(ctx, row)
}

// Delete deletes a Label Group by ID.
func (this *labelGroupRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteLabelGroup(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("label group %s", key)
	}

	return err
}

// Find reads every Label Group matching the query, resolves its labels, and
// validates each result.
func (this *labelGroupRepository) Find(ctx context.Context, filter LabelGroupQuery) ([]label.LabelGroup, error) {
	databaseFilter, err := filter.databaseFilter()

	if err != nil {
		return nil, err
	}

	rows, err := database.FindLabelGroups(ctx, this.db, this.dialect, databaseFilter)

	if err != nil {
		return nil, err
	}

	actual := make([]label.LabelGroup, len(rows))

	for i, row := range rows {
		group, err := this.labelGroupFromRow(ctx, row)

		if err != nil {
			return nil, err
		}

		actual[i] = group
	}

	return actual, nil
}

func (this *labelGroupRepository) labelGroupFromRow(ctx context.Context, row database.LabelGroupRow) (label.LabelGroup, error) {
	labels := make([]label.Label, len(row.LabelIds))

	for i, key := range row.LabelIds {
		value, err := readLabel(ctx, this.db, this.dialect, key)

		if err != nil {
			return label.LabelGroup{}, err
		}

		labels[i] = value
	}

	group := label.LabelGroup{
		Id:          row.Id,
		Name:        row.Name,
		Acronyms:    row.Acronyms,
		Description: row.Description,
		Labels:      optioner.None[[]label.Label](),
	}

	if len(labels) > 0 {
		group.Labels = optioner.Some(labels)
	}

	if err := group.Validate(); err != nil {
		return label.LabelGroup{}, errInvalidStoredFn("label group %s: %w", row.Id, err)
	}

	return group, nil
}

func (this *labelGroupRepository) requireLabels(ctx context.Context, q database.Querier, value label.LabelGroup) error {
	if value.Labels.Empty() {
		return nil
	}

	for _, referenced := range value.Labels.Get() {
		if _, err := database.GetLabel(ctx, q, this.dialect, referenced.Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("label %s", referenced.Id)
			}

			return err
		}
	}

	return nil
}

func (this LabelGroupQuery) databaseFilter() (database.LabelGroupFilter, error) {
	name, err := stringFilter(this.Name)

	if err != nil {
		return database.LabelGroupFilter{}, err
	}

	acronym, err := stringFilter(this.Acronym)

	if err != nil {
		return database.LabelGroupFilter{}, err
	}

	return database.LabelGroupFilter{
		Name:    name,
		Acronym: acronym,
		Labels:  this.Labels,
	}, nil
}

package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
)

// CreateDateCategoryTables creates the table holding DateCategory rows and its child tables.
func CreateDateCategoryTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "date_category", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{})
}

// InsertDateCategory writes a DateCategory. The caller must supply an ID; every reference
// must already be stored.
func InsertDateCategory(ctx context.Context, q Querier, d Dialect, value time.DateCategory) error {
	if err := requireId(value.Id, "date_category id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "date_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}); err != nil {
		return err
	}
	return nil
}

// UpdateDateCategory rewrites a DateCategory by ID, replacing its child rows.
func UpdateDateCategory(ctx context.Context, q Querier, d Dialect, value time.DateCategory) error {
	if err := requireId(value.Id, "date_category id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "date_category", value.Id, []string{"name", "description"}, []any{value.Name, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertDateCategory writes a DateCategory by ID, inserting it when the row is missing.
func UpsertDateCategory(ctx context.Context, q Querier, d Dialect, value time.DateCategory) error {
	if err := requireId(value.Id, "date_category id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "date_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}, []string{"name", "description"}); err != nil {
		return err
	}
	return nil
}

// DateCategoryRow is a DateCategory as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type DateCategoryRow struct {
	Id          id.ID
	Name        string
	Description optioner.Option[description.Description]
}

// GetDateCategory reads a DateCategory's own values and reference IDs by ID.
func GetDateCategory(ctx context.Context, q Querier, d Dialect, key id.ID) (DateCategoryRow, error) {
	var nameVar string
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "date_category", key, []string{"name", "description"}, &nameVar, &descriptionVar)

	if err != nil {
		return DateCategoryRow{}, err
	}

	if !found {
		return DateCategoryRow{}, ErrNotFound
	}

	actual := DateCategoryRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeleteDateCategory deletes a DateCategory by ID. Its children cascade.
func DeleteDateCategory(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "date_category", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateCategorizedDateTables creates the table holding CategorizedDate rows and its child tables.
func CreateCategorizedDateTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "categorized_date", []Column{
		{Name: "date", Kind: TextColumn, NotNull: true},
		{Name: "category", Kind: ReferenceColumn, Target: "date_category", NotNull: true},
	}, []Child{})
}

// InsertCategorizedDate writes a CategorizedDate. The caller must supply an ID; every reference
// must already be stored.
func InsertCategorizedDate(ctx context.Context, q Querier, d Dialect, value time.CategorizedDate) error {
	if err := requireId(value.Id, "categorized_date id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "categorized_date", []string{"id", "date", "category"}, []any{value.Id.String(), value.Date.String(), reference("date_category", value.Category.Id)}); err != nil {
		return err
	}
	return nil
}

// UpdateCategorizedDate rewrites a CategorizedDate by ID, replacing its child rows.
func UpdateCategorizedDate(ctx context.Context, q Querier, d Dialect, value time.CategorizedDate) error {
	if err := requireId(value.Id, "categorized_date id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "categorized_date", value.Id, []string{"date", "category"}, []any{value.Date.String(), reference("date_category", value.Category.Id)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertCategorizedDate writes a CategorizedDate by ID, inserting it when the row is missing.
func UpsertCategorizedDate(ctx context.Context, q Querier, d Dialect, value time.CategorizedDate) error {
	if err := requireId(value.Id, "categorized_date id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "categorized_date", []string{"id", "date", "category"}, []any{value.Id.String(), value.Date.String(), reference("date_category", value.Category.Id)}, []string{"date", "category"}); err != nil {
		return err
	}
	return nil
}

// CategorizedDateRow is a CategorizedDate as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type CategorizedDateRow struct {
	Id         id.ID
	Date       string
	CategoryId id.ID
}

// GetCategorizedDate reads a CategorizedDate's own values and reference IDs by ID.
func GetCategorizedDate(ctx context.Context, q Querier, d Dialect, key id.ID) (CategorizedDateRow, error) {
	var dateVar string
	var categoryRaw string

	found, err := selectRefColumns(ctx, q, d, "categorized_date", key, []string{"date"}, []RefColumn{{Column: "category", Target: "date_category"}}, &dateVar, &categoryRaw)

	if err != nil {
		return CategorizedDateRow{}, err
	}

	if !found {
		return CategorizedDateRow{}, ErrNotFound
	}

	actual := CategorizedDateRow{
		Id:         key,
		Date:       dateVar,
		CategoryId: mustId(categoryRaw),
	}

	return actual, nil
}

// DeleteCategorizedDate deletes a CategorizedDate by ID. Its children cascade.
func DeleteCategorizedDate(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "categorized_date", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
)

// CreatePrefixCategoryTables creates the table holding PrefixCategory rows and its child tables.
func CreatePrefixCategoryTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "prefix_category", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{})
}

// InsertPrefixCategory writes a PrefixCategory. The caller must supply an ID; every reference
// must already be stored.
func InsertPrefixCategory(ctx context.Context, q Querier, d Dialect, value affix.PrefixCategory) error {
	if err := requireId(value.Id, "prefix_category id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "prefix_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}); err != nil {
		return err
	}
	return nil
}

// UpdatePrefixCategory rewrites a PrefixCategory by ID, replacing its child rows.
func UpdatePrefixCategory(ctx context.Context, q Querier, d Dialect, value affix.PrefixCategory) error {
	if err := requireId(value.Id, "prefix_category id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "prefix_category", value.Id, []string{"name", "description"}, []any{value.Name, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertPrefixCategory writes a PrefixCategory by ID, inserting it when the row is missing.
func UpsertPrefixCategory(ctx context.Context, q Querier, d Dialect, value affix.PrefixCategory) error {
	if err := requireId(value.Id, "prefix_category id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "prefix_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}, []string{"name", "description"}); err != nil {
		return err
	}
	return nil
}

// PrefixCategoryRow is a PrefixCategory as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type PrefixCategoryRow struct {
	Id          id.ID
	Name        string
	Description optioner.Option[description.Description]
}

// GetPrefixCategory reads a PrefixCategory's own values and reference IDs by ID.
func GetPrefixCategory(ctx context.Context, q Querier, d Dialect, key id.ID) (PrefixCategoryRow, error) {
	var nameVar string
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "prefix_category", key, []string{"name", "description"}, &nameVar, &descriptionVar)

	if err != nil {
		return PrefixCategoryRow{}, err
	}

	if !found {
		return PrefixCategoryRow{}, ErrNotFound
	}

	actual := PrefixCategoryRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeletePrefixCategory deletes a PrefixCategory by ID. Its children cascade.
func DeletePrefixCategory(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "prefix_category", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateSuffixCategoryTables creates the table holding SuffixCategory rows and its child tables.
func CreateSuffixCategoryTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "suffix_category", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{})
}

// InsertSuffixCategory writes a SuffixCategory. The caller must supply an ID; every reference
// must already be stored.
func InsertSuffixCategory(ctx context.Context, q Querier, d Dialect, value affix.SuffixCategory) error {
	if err := requireId(value.Id, "suffix_category id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "suffix_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}); err != nil {
		return err
	}
	return nil
}

// UpdateSuffixCategory rewrites a SuffixCategory by ID, replacing its child rows.
func UpdateSuffixCategory(ctx context.Context, q Querier, d Dialect, value affix.SuffixCategory) error {
	if err := requireId(value.Id, "suffix_category id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "suffix_category", value.Id, []string{"name", "description"}, []any{value.Name, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertSuffixCategory writes a SuffixCategory by ID, inserting it when the row is missing.
func UpsertSuffixCategory(ctx context.Context, q Querier, d Dialect, value affix.SuffixCategory) error {
	if err := requireId(value.Id, "suffix_category id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "suffix_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}, []string{"name", "description"}); err != nil {
		return err
	}
	return nil
}

// SuffixCategoryRow is a SuffixCategory as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type SuffixCategoryRow struct {
	Id          id.ID
	Name        string
	Description optioner.Option[description.Description]
}

// GetSuffixCategory reads a SuffixCategory's own values and reference IDs by ID.
func GetSuffixCategory(ctx context.Context, q Querier, d Dialect, key id.ID) (SuffixCategoryRow, error) {
	var nameVar string
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "suffix_category", key, []string{"name", "description"}, &nameVar, &descriptionVar)

	if err != nil {
		return SuffixCategoryRow{}, err
	}

	if !found {
		return SuffixCategoryRow{}, ErrNotFound
	}

	actual := SuffixCategoryRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeleteSuffixCategory deletes a SuffixCategory by ID. Its children cascade.
func DeleteSuffixCategory(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "suffix_category", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreatePrefixTables creates the table holding Prefix rows and its child tables.
func CreatePrefixTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "prefix", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
		{Name: "category", Kind: ReferenceColumn, Target: "prefix_category", NotNull: true},
	}, []Child{
		{Name: "abbreviations", Kind: ChildStrings},
	})
}

// InsertPrefix writes a Prefix. The caller must supply an ID; every reference
// must already be stored.
func InsertPrefix(ctx context.Context, q Querier, d Dialect, value affix.Prefix) error {
	if err := requireId(value.Id, "prefix id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "prefix", []string{"id", "name", "description", "category"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description), reference("prefix_category", value.Category.Id)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "prefix", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "prefix__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// UpdatePrefix rewrites a Prefix by ID, replacing its child rows.
func UpdatePrefix(ctx context.Context, q Querier, d Dialect, value affix.Prefix) error {
	if err := requireId(value.Id, "prefix id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "prefix", value.Id, []string{"name", "description", "category"}, []any{value.Name, descriptionValue(value.Description), reference("prefix_category", value.Category.Id)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "prefix", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "prefix__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// UpsertPrefix writes a Prefix by ID, inserting it when the row is missing.
func UpsertPrefix(ctx context.Context, q Querier, d Dialect, value affix.Prefix) error {
	if err := requireId(value.Id, "prefix id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "prefix", []string{"id", "name", "description", "category"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description), reference("prefix_category", value.Category.Id)}, []string{"name", "description", "category"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "prefix", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "prefix__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// PrefixRow is a Prefix as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type PrefixRow struct {
	Id            id.ID
	Name          string
	Description   optioner.Option[description.Description]
	CategoryId    id.ID
	Abbreviations optioner.Option[[]string]
}

// GetPrefix reads a Prefix's own values and reference IDs by ID.
func GetPrefix(ctx context.Context, q Querier, d Dialect, key id.ID) (PrefixRow, error) {
	var nameVar string
	var descriptionVar sql.NullString
	var categoryRaw string

	found, err := selectRefColumns(ctx, q, d, "prefix", key, []string{"name", "description"}, []RefColumn{{Column: "category", Target: "prefix_category"}}, &nameVar, &descriptionVar, &categoryRaw)

	if err != nil {
		return PrefixRow{}, err
	}

	if !found {
		return PrefixRow{}, ErrNotFound
	}

	actual := PrefixRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
		CategoryId:  mustId(categoryRaw),
	}

	quotedAbbreviationsList, err := d.Quote("prefix__abbreviations")

	if err != nil {
		return PrefixRow{}, err
	}

	abbreviationsList, err := childStrings(ctx, q, d, quotedAbbreviationsList, "prefix", key)

	if err != nil {
		return PrefixRow{}, err
	}

	actual.Abbreviations = abbreviationsList

	return actual, nil
}

// DeletePrefix deletes a Prefix by ID. Its children cascade.
func DeletePrefix(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "prefix", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateSuffixTables creates the table holding Suffix rows and its child tables.
func CreateSuffixTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "suffix", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
		{Name: "category", Kind: ReferenceColumn, Target: "suffix_category", NotNull: true},
	}, []Child{
		{Name: "abbreviations", Kind: ChildStrings},
	})
}

// InsertSuffix writes a Suffix. The caller must supply an ID; every reference
// must already be stored.
func InsertSuffix(ctx context.Context, q Querier, d Dialect, value affix.Suffix) error {
	if err := requireId(value.Id, "suffix id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "suffix", []string{"id", "name", "description", "category"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description), reference("suffix_category", value.Category.Id)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "suffix", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "suffix__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// UpdateSuffix rewrites a Suffix by ID, replacing its child rows.
func UpdateSuffix(ctx context.Context, q Querier, d Dialect, value affix.Suffix) error {
	if err := requireId(value.Id, "suffix id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "suffix", value.Id, []string{"name", "description", "category"}, []any{value.Name, descriptionValue(value.Description), reference("suffix_category", value.Category.Id)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "suffix", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "suffix__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// UpsertSuffix writes a Suffix by ID, inserting it when the row is missing.
func UpsertSuffix(ctx context.Context, q Querier, d Dialect, value affix.Suffix) error {
	if err := requireId(value.Id, "suffix id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "suffix", []string{"id", "name", "description", "category"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description), reference("suffix_category", value.Category.Id)}, []string{"name", "description", "category"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "suffix", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "suffix__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// SuffixRow is a Suffix as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type SuffixRow struct {
	Id            id.ID
	Name          string
	Description   optioner.Option[description.Description]
	CategoryId    id.ID
	Abbreviations optioner.Option[[]string]
}

// GetSuffix reads a Suffix's own values and reference IDs by ID.
func GetSuffix(ctx context.Context, q Querier, d Dialect, key id.ID) (SuffixRow, error) {
	var nameVar string
	var descriptionVar sql.NullString
	var categoryRaw string

	found, err := selectRefColumns(ctx, q, d, "suffix", key, []string{"name", "description"}, []RefColumn{{Column: "category", Target: "suffix_category"}}, &nameVar, &descriptionVar, &categoryRaw)

	if err != nil {
		return SuffixRow{}, err
	}

	if !found {
		return SuffixRow{}, ErrNotFound
	}

	actual := SuffixRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
		CategoryId:  mustId(categoryRaw),
	}

	quotedAbbreviationsList, err := d.Quote("suffix__abbreviations")

	if err != nil {
		return SuffixRow{}, err
	}

	abbreviationsList, err := childStrings(ctx, q, d, quotedAbbreviationsList, "suffix", key)

	if err != nil {
		return SuffixRow{}, err
	}

	actual.Abbreviations = abbreviationsList

	return actual, nil
}

// DeleteSuffix deletes a Suffix by ID. Its children cascade.
func DeleteSuffix(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "suffix", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

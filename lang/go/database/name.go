package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
)

// CreateNameCategoryTables creates the table holding NameCategory rows and its child tables.
func CreateNameCategoryTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "name_category", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{})
}

// InsertNameCategory writes a NameCategory. The caller must supply an ID; every reference
// must already be stored.
func InsertNameCategory(ctx context.Context, q Querier, d Dialect, value name.NameCategory) error {
	if err := requireId(value.Id, "name_category id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "name_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}); err != nil {
		return err
	}
	return nil
}

// UpdateNameCategory rewrites a NameCategory by ID, replacing its child rows.
func UpdateNameCategory(ctx context.Context, q Querier, d Dialect, value name.NameCategory) error {
	if err := requireId(value.Id, "name_category id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "name_category", value.Id, []string{"name", "description"}, []any{value.Name, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertNameCategory writes a NameCategory by ID, inserting it when the row is missing.
func UpsertNameCategory(ctx context.Context, q Querier, d Dialect, value name.NameCategory) error {
	if err := requireId(value.Id, "name_category id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "name_category", []string{"id", "name", "description"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description)}, []string{"name", "description"}); err != nil {
		return err
	}
	return nil
}

// NameCategoryRow is a NameCategory as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type NameCategoryRow struct {
	Id          id.ID
	Name        string
	Description optioner.Option[description.Description]
}

// GetNameCategory reads a NameCategory's own values and reference IDs by ID.
func GetNameCategory(ctx context.Context, q Querier, d Dialect, key id.ID) (NameCategoryRow, error) {
	var nameVar string
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "name_category", key, []string{"name", "description"}, &nameVar, &descriptionVar)

	if err != nil {
		return NameCategoryRow{}, err
	}

	if !found {
		return NameCategoryRow{}, ErrNotFound
	}

	actual := NameCategoryRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeleteNameCategory deletes a NameCategory by ID. Its children cascade.
func DeleteNameCategory(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "name_category", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateNameTables creates the table holding Name rows and its child tables.
func CreateNameTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "name", []Column{
		{Name: "given_name", Kind: TextColumn},
		{Name: "family_name", Kind: TextColumn},
	}, []Child{
		{Name: "middle_names", Kind: ChildStrings},
		{Name: "prefixes", Kind: ChildJoin, Target: "prefix"},
		{Name: "suffixes", Kind: ChildJoin, Target: "suffix"},
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// InsertName writes a Name. The caller must supply an ID; every reference
// must already be stored.
func InsertName(ctx context.Context, q Querier, d Dialect, value name.Name) error {
	if err := requireId(value.Id, "name id"); err != nil {
		return err
	}

	var prefixesIds []id.ID

	if value.Prefixes.Defined() {
		prefixesIds = make([]id.ID, len(value.Prefixes.Get()))

		for i, v := range value.Prefixes.Get() {
			prefixesIds[i] = v.Id
		}
	}

	var suffixesIds []id.ID

	if value.Suffixes.Defined() {
		suffixesIds = make([]id.ID, len(value.Suffixes.Get()))

		for i, v := range value.Suffixes.Get() {
			suffixesIds[i] = v.Id
		}
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	if err := insertColumns(ctx, q, d, "name", []string{"id", "given_name", "family_name"}, []any{value.Id.String(), stringValue(value.GivenName), stringValue(value.FamilyName)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "name", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "name__middle_names", rowid, value.MiddleNames); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__prefixes", "prefix", rowid, prefixesIds); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__suffixes", "suffix", rowid, suffixesIds); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return nil
}

// UpdateName rewrites a Name by ID, replacing its child rows.
func UpdateName(ctx context.Context, q Querier, d Dialect, value name.Name) error {
	if err := requireId(value.Id, "name id"); err != nil {
		return err
	}

	var prefixesIds []id.ID

	if value.Prefixes.Defined() {
		prefixesIds = make([]id.ID, len(value.Prefixes.Get()))

		for i, v := range value.Prefixes.Get() {
			prefixesIds[i] = v.Id
		}
	}

	var suffixesIds []id.ID

	if value.Suffixes.Defined() {
		suffixesIds = make([]id.ID, len(value.Suffixes.Get()))

		for i, v := range value.Suffixes.Get() {
			suffixesIds[i] = v.Id
		}
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	affected, err := updateColumns(ctx, q, d, "name", value.Id, []string{"given_name", "family_name"}, []any{stringValue(value.GivenName), stringValue(value.FamilyName)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "name", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "name__middle_names", rowid, value.MiddleNames); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__prefixes", "prefix", rowid, prefixesIds); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__suffixes", "suffix", rowid, suffixesIds); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return nil
}

// UpsertName writes a Name by ID, inserting it when the row is missing.
func UpsertName(ctx context.Context, q Querier, d Dialect, value name.Name) error {
	if err := requireId(value.Id, "name id"); err != nil {
		return err
	}

	var prefixesIds []id.ID

	if value.Prefixes.Defined() {
		prefixesIds = make([]id.ID, len(value.Prefixes.Get()))

		for i, v := range value.Prefixes.Get() {
			prefixesIds[i] = v.Id
		}
	}

	var suffixesIds []id.ID

	if value.Suffixes.Defined() {
		suffixesIds = make([]id.ID, len(value.Suffixes.Get()))

		for i, v := range value.Suffixes.Get() {
			suffixesIds[i] = v.Id
		}
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	if err := upsertColumns(ctx, q, d, "name", []string{"id", "given_name", "family_name"}, []any{value.Id.String(), stringValue(value.GivenName), stringValue(value.FamilyName)}, []string{"given_name", "family_name"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "name", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "name__middle_names", rowid, value.MiddleNames); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__prefixes", "prefix", rowid, prefixesIds); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__suffixes", "suffix", rowid, suffixesIds); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "name__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return nil
}

// NameRow is a Name as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type NameRow struct {
	Id          id.ID
	GivenName   optioner.Option[string]
	FamilyName  optioner.Option[string]
	PrefixesIds optioner.Option[[]id.ID]
	SuffixesIds optioner.Option[[]id.ID]
	LabelsIds   optioner.Option[[]id.ID]
	MiddleNames optioner.Option[[]string]
}

// GetName reads a Name's own values and reference IDs by ID.
func GetName(ctx context.Context, q Querier, d Dialect, key id.ID) (NameRow, error) {
	var givenNameVar sql.NullString
	var familyNameVar sql.NullString

	found, err := selectColumns(ctx, q, d, "name", key, []string{"given_name", "family_name"}, &givenNameVar, &familyNameVar)

	if err != nil {
		return NameRow{}, err
	}

	if !found {
		return NameRow{}, ErrNotFound
	}

	actual := NameRow{
		Id:         key,
		GivenName:  stringOption(givenNameVar),
		FamilyName: stringOption(familyNameVar),
	}

	prefixesIds, err := joinIds(ctx, q, d, "name__prefixes", "prefix", "name", key)

	if err != nil {
		return NameRow{}, err
	}

	if len(prefixesIds) > 0 {
		actual.PrefixesIds = optioner.Some(prefixesIds)
	} else {
		actual.PrefixesIds = optioner.None[[]id.ID]()
	}

	suffixesIds, err := joinIds(ctx, q, d, "name__suffixes", "suffix", "name", key)

	if err != nil {
		return NameRow{}, err
	}

	if len(suffixesIds) > 0 {
		actual.SuffixesIds = optioner.Some(suffixesIds)
	} else {
		actual.SuffixesIds = optioner.None[[]id.ID]()
	}

	labelsIds, err := joinIds(ctx, q, d, "name__labels", "label", "name", key)

	if err != nil {
		return NameRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	quotedMiddleNamesList, err := d.Quote("name__middle_names")

	if err != nil {
		return NameRow{}, err
	}

	middleNamesList, err := childStrings(ctx, q, d, quotedMiddleNamesList, "name", key)

	if err != nil {
		return NameRow{}, err
	}

	actual.MiddleNames = middleNamesList

	return actual, nil
}

// DeleteName deletes a Name by ID. Its children cascade.
func DeleteName(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "name", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateCategorizedNameTables creates the table holding CategorizedName rows and its child tables.
func CreateCategorizedNameTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "categorized_name", []Column{
		{Name: "name", Kind: ReferenceColumn, Target: "name", NotNull: true},
		{Name: "category", Kind: ReferenceColumn, Target: "name_category", NotNull: true},
	}, []Child{
		{Name: "active_period", Kind: ChildStruct, Columns: []Column{
			{Name: "start", Kind: TextColumn},
			{Name: "end", Kind: TextColumn},
		}},
	})
}

// InsertCategorizedName writes a CategorizedName. The caller must supply an ID; every reference
// must already be stored.
func InsertCategorizedName(ctx context.Context, q Querier, d Dialect, value name.CategorizedName) error {
	if err := requireId(value.Id, "categorized_name id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "categorized_name", []string{"id", "name", "category"}, []any{value.Id.String(), reference("name", value.Name.Id), reference("name_category", value.Category.Id)}); err != nil {
		return err
	}

	return replaceCategorizedNameActivePeriod(ctx, q, d, value.Id, value.ActivePeriod)
}

// UpdateCategorizedName rewrites a CategorizedName by ID, replacing its child rows.
func UpdateCategorizedName(ctx context.Context, q Querier, d Dialect, value name.CategorizedName) error {
	if err := requireId(value.Id, "categorized_name id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "categorized_name", value.Id, []string{"name", "category"}, []any{reference("name", value.Name.Id), reference("name_category", value.Category.Id)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return replaceCategorizedNameActivePeriod(ctx, q, d, value.Id, value.ActivePeriod)
}

// UpsertCategorizedName writes a CategorizedName by ID, inserting it when the row is missing.
func UpsertCategorizedName(ctx context.Context, q Querier, d Dialect, value name.CategorizedName) error {
	if err := requireId(value.Id, "categorized_name id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "categorized_name", []string{"id", "name", "category"}, []any{value.Id.String(), reference("name", value.Name.Id), reference("name_category", value.Category.Id)}, []string{"name", "category"}); err != nil {
		return err
	}

	return replaceCategorizedNameActivePeriod(ctx, q, d, value.Id, value.ActivePeriod)
}

// CategorizedNameRow is a CategorizedName as stored: its own values plus the IDs of its
// references. The Active Period is stored in its own child row.
type CategorizedNameRow struct {
	Id           id.ID
	NameId       id.ID
	CategoryId   id.ID
	ActivePeriod optioner.Option[modeltime.DateTimeRange]
}

// GetCategorizedName reads a CategorizedName's own values and reference IDs by ID.
func GetCategorizedName(ctx context.Context, q Querier, d Dialect, key id.ID) (CategorizedNameRow, error) {
	var nameRaw string
	var categoryRaw string

	found, err := selectRefColumns(ctx, q, d, "categorized_name", key, []string{}, []RefColumn{{Column: "name", Target: "name"}, {Column: "category", Target: "name_category"}}, &nameRaw, &categoryRaw)

	if err != nil {
		return CategorizedNameRow{}, err
	}

	if !found {
		return CategorizedNameRow{}, ErrNotFound
	}

	activePeriod, err := getCategorizedNameActivePeriod(ctx, q, d, key)

	if err != nil {
		return CategorizedNameRow{}, err
	}

	actual := CategorizedNameRow{
		Id:           key,
		NameId:       mustId(nameRaw),
		CategoryId:   mustId(categoryRaw),
		ActivePeriod: activePeriod,
	}

	return actual, nil
}

// replaceCategorizedNameActivePeriod replaces the Active Period child row of a
// CategorizedName. An absent option leaves no row.
func replaceCategorizedNameActivePeriod(ctx context.Context, q Querier, d Dialect, key id.ID, value optioner.Option[modeltime.DateTimeRange]) error {
	quotedTable, err := d.Quote("categorized_name__active_period")

	if err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "categorized_name", key)

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedTable, rowid); err != nil {
		return fmt.Errorf("clearing categorized_name__active_period: %w", err)
	}

	if !value.Defined() {
		return nil
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	p2, err := d.Placeholder(2)

	if err != nil {
		return err
	}

	p3, err := d.Placeholder(3)

	if err != nil {
		return err
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(
			`INSERT INTO %s ("owner_rowid", "start", "end") VALUES (%s, %s, %s)`,
			quotedTable, p1, p2, p3,
		),
		rowid, value.Get().Start.String(), value.Get().End.String(),
	); err != nil {
		return fmt.Errorf("inserting categorized_name__active_period: %w", err)
	}

	return nil
}

// getCategorizedNameActivePeriod reads the Active Period child row of a
// CategorizedName. No row means the option is absent.
func getCategorizedNameActivePeriod(ctx context.Context, q Querier, d Dialect, key id.ID) (optioner.Option[modeltime.DateTimeRange], error) {
	none := optioner.None[modeltime.DateTimeRange]()

	quotedTable, err := d.Quote("categorized_name__active_period")

	if err != nil {
		return none, err
	}

	quotedOwner, err := d.Quote("categorized_name")

	if err != nil {
		return none, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return none, err
	}

	var startRaw string
	var endRaw string

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT "start", "end" FROM %s WHERE "owner_rowid" = (SELECT "rowid" FROM %s WHERE "id" = %s)`,
			quotedTable, quotedOwner, p1,
		), key,
	).Scan(&startRaw, &endRaw)

	if errors.Is(err, sql.ErrNoRows) {
		return none, nil
	}

	if err != nil {
		return none, err
	}

	start, err := modeltime.ParseDateTime(startRaw)

	if err != nil {
		return none, err
	}

	end, err := modeltime.ParseDateTime(endRaw)

	if err != nil {
		return none, err
	}

	value, err := modeltime.NewDateTimeRange(start, end)

	if err != nil {
		return none, err
	}

	return optioner.Some(value), nil
}

// DeleteCategorizedName deletes a CategorizedName by ID. Its children cascade.
func DeleteCategorizedName(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "categorized_name", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateNameFormatterTables creates the table holding NameFormatter rows and its child tables.
func CreateNameFormatterTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "name_formatter", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
		{Name: "pattern", Kind: TextColumn, NotNull: true},
	}, []Child{})
}

// InsertNameFormatter writes a NameFormatter. The caller must supply an ID; every reference
// must already be stored.
func InsertNameFormatter(ctx context.Context, q Querier, d Dialect, value name.NameFormatter) error {
	if err := requireId(value.Id, "name_formatter id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "name_formatter", []string{"id", "name", "description", "pattern"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description), value.Pattern}); err != nil {
		return err
	}
	return nil
}

// UpdateNameFormatter rewrites a NameFormatter by ID, replacing its child rows.
func UpdateNameFormatter(ctx context.Context, q Querier, d Dialect, value name.NameFormatter) error {
	if err := requireId(value.Id, "name_formatter id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "name_formatter", value.Id, []string{"name", "description", "pattern"}, []any{value.Name, descriptionValue(value.Description), value.Pattern})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertNameFormatter writes a NameFormatter by ID, inserting it when the row is missing.
func UpsertNameFormatter(ctx context.Context, q Querier, d Dialect, value name.NameFormatter) error {
	if err := requireId(value.Id, "name_formatter id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "name_formatter", []string{"id", "name", "description", "pattern"}, []any{value.Id.String(), value.Name, descriptionValue(value.Description), value.Pattern}, []string{"name", "description", "pattern"}); err != nil {
		return err
	}
	return nil
}

// NameFormatterRow is a NameFormatter as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type NameFormatterRow struct {
	Id          id.ID
	Name        string
	Description optioner.Option[description.Description]
	Pattern     string
}

// GetNameFormatter reads a NameFormatter's own values and reference IDs by ID.
func GetNameFormatter(ctx context.Context, q Querier, d Dialect, key id.ID) (NameFormatterRow, error) {
	var nameVar string
	var descriptionVar sql.NullString
	var patternVar string

	found, err := selectColumns(ctx, q, d, "name_formatter", key, []string{"name", "description", "pattern"}, &nameVar, &descriptionVar, &patternVar)

	if err != nil {
		return NameFormatterRow{}, err
	}

	if !found {
		return NameFormatterRow{}, ErrNotFound
	}

	actual := NameFormatterRow{
		Id:          key,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
		Pattern:     patternVar,
	}

	return actual, nil
}

// DeleteNameFormatter deletes a NameFormatter by ID. Its children cascade.
func DeleteNameFormatter(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "name_formatter", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

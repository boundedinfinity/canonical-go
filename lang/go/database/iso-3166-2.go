package database

// Source of truth: canonical-entities/docs/specifications/iso/iso-3166-2.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CreateISO31662Tables creates the table holding ISO31662 rows and its child tables.
func CreateISO31662Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "iso_3166_2", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "category", Kind: TextColumn},
		{Name: "alternate_code", Kind: TextColumn},
		{Name: "previous_code", Kind: TextColumn},
		{Name: "country", Kind: ReferenceColumn, Target: "iso_3166", NotNull: true},
		{Name: "parent", Kind: ReferenceColumn, Target: "iso_3166_2"},
	}, []Child{})
}

// InsertISO31662 writes a ISO31662. The caller must supply an ID; every reference
// must already be stored.
func InsertISO31662(ctx context.Context, q Querier, d Dialect, value iso_3166_2.ISO31662) error {
	if err := requireId(value.Id, "iso_3166_2 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "iso_3166_2", []string{"id", "code", "name", "category", "alternate_code", "previous_code", "country", "parent"}, []any{value.Id.String(), value.Code, value.Name, stringValue(value.Category), stringValue(value.AlternateCode), stringValue(value.PreviousCode), reference("iso_3166", value.Country.Id), referenceOption("iso_3166_2", optioner.Map(value.Parent, func(v iso_3166_2.ISO31662) id.ID { return v.Id }))}); err != nil {
		return err
	}
	return nil
}

// UpdateISO31662 rewrites a ISO31662 by ID, replacing its child rows.
func UpdateISO31662(ctx context.Context, q Querier, d Dialect, value iso_3166_2.ISO31662) error {
	if err := requireId(value.Id, "iso_3166_2 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "iso_3166_2", value.Id, []string{"code", "name", "category", "alternate_code", "previous_code", "country", "parent"}, []any{value.Code, value.Name, stringValue(value.Category), stringValue(value.AlternateCode), stringValue(value.PreviousCode), reference("iso_3166", value.Country.Id), referenceOption("iso_3166_2", optioner.Map(value.Parent, func(v iso_3166_2.ISO31662) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertISO31662 writes a ISO31662 by ID, inserting it when the row is missing.
func UpsertISO31662(ctx context.Context, q Querier, d Dialect, value iso_3166_2.ISO31662) error {
	if err := requireId(value.Id, "iso_3166_2 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "iso_3166_2", []string{"id", "code", "name", "category", "alternate_code", "previous_code", "country", "parent"}, []any{value.Id.String(), value.Code, value.Name, stringValue(value.Category), stringValue(value.AlternateCode), stringValue(value.PreviousCode), reference("iso_3166", value.Country.Id), referenceOption("iso_3166_2", optioner.Map(value.Parent, func(v iso_3166_2.ISO31662) id.ID { return v.Id }))}, []string{"code", "name", "category", "alternate_code", "previous_code", "country", "parent"}); err != nil {
		return err
	}
	return nil
}

// ISO31662Row is a ISO31662 as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type ISO31662Row struct {
	Id            id.ID
	Code          string
	Name          string
	Category      optioner.Option[string]
	AlternateCode optioner.Option[string]
	PreviousCode  optioner.Option[string]
	CountryId     id.ID
	ParentId      optioner.Option[id.ID]
}

// GetISO31662 reads a ISO31662's own values and reference IDs by ID.
func GetISO31662(ctx context.Context, q Querier, d Dialect, key id.ID) (ISO31662Row, error) {
	var codeVar string
	var nameVar string
	var categoryVar sql.NullString
	var alternateCodeVar sql.NullString
	var previousCodeVar sql.NullString
	var countryRaw string
	var parentRaw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "iso_3166_2", key, []string{"code", "name", "category", "alternate_code", "previous_code"}, []RefColumn{{Column: "country", Target: "iso_3166"}, {Column: "parent", Target: "iso_3166_2"}}, &codeVar, &nameVar, &categoryVar, &alternateCodeVar, &previousCodeVar, &countryRaw, &parentRaw)

	if err != nil {
		return ISO31662Row{}, err
	}

	if !found {
		return ISO31662Row{}, ErrNotFound
	}

	actual := ISO31662Row{
		Id:            key,
		Code:          codeVar,
		Name:          nameVar,
		Category:      stringOption(categoryVar),
		AlternateCode: stringOption(alternateCodeVar),
		PreviousCode:  stringOption(previousCodeVar),
		CountryId:     mustId(countryRaw),
		ParentId:      idOption(parentRaw),
	}

	return actual, nil
}

// DeleteISO31662 deletes a ISO31662 by ID. Its children cascade.
func DeleteISO31662(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "iso_3166_2", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

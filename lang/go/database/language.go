package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
)

// CreateLanguageTables creates the table holding Language rows and its child tables.
func CreateLanguageTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "language", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "iso_639", Kind: ReferenceColumn, Target: "iso_639"},
		{Name: "hl7_language", Kind: ReferenceColumn, Target: "hl7_language"},
	}, []Child{
		{Name: "aliases", Kind: ChildStrings},
	})
}

// InsertLanguage writes a Language. The caller must supply an ID; every reference
// must already be stored.
func InsertLanguage(ctx context.Context, q Querier, d Dialect, value language.Language) error {
	if err := requireId(value.Id, "language id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "language", []string{"id", "name", "iso_639", "hl7_language"}, []any{value.Id.String(), stringValue(value.Name), referenceOption("iso_639", optioner.Map(value.ISO639, func(v iso_639.ISO639) id.ID { return v.Id })), referenceOption("hl7_language", optioner.Map(value.HL7Language, func(v hl7_language.HL7Language) id.ID { return v.Id }))}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "language", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "language__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpdateLanguage rewrites a Language by ID, replacing its child rows.
func UpdateLanguage(ctx context.Context, q Querier, d Dialect, value language.Language) error {
	if err := requireId(value.Id, "language id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "language", value.Id, []string{"name", "iso_639", "hl7_language"}, []any{stringValue(value.Name), referenceOption("iso_639", optioner.Map(value.ISO639, func(v iso_639.ISO639) id.ID { return v.Id })), referenceOption("hl7_language", optioner.Map(value.HL7Language, func(v hl7_language.HL7Language) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "language", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "language__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpsertLanguage writes a Language by ID, inserting it when the row is missing.
func UpsertLanguage(ctx context.Context, q Querier, d Dialect, value language.Language) error {
	if err := requireId(value.Id, "language id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "language", []string{"id", "name", "iso_639", "hl7_language"}, []any{value.Id.String(), stringValue(value.Name), referenceOption("iso_639", optioner.Map(value.ISO639, func(v iso_639.ISO639) id.ID { return v.Id })), referenceOption("hl7_language", optioner.Map(value.HL7Language, func(v hl7_language.HL7Language) id.ID { return v.Id }))}, []string{"name", "iso_639", "hl7_language"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "language", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "language__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// LanguageRow is a Language as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type LanguageRow struct {
	Id            id.ID
	Name          optioner.Option[string]
	ISO639Id      optioner.Option[id.ID]
	HL7LanguageId optioner.Option[id.ID]
	Aliases       optioner.Option[[]string]
}

// GetLanguage reads a Language's own values and reference IDs by ID.
func GetLanguage(ctx context.Context, q Querier, d Dialect, key id.ID) (LanguageRow, error) {
	var nameVar sql.NullString
	var iSO639Raw sql.NullString
	var hL7LanguageRaw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "language", key, []string{"name"}, []RefColumn{{Column: "iso_639", Target: "iso_639"}, {Column: "hl7_language", Target: "hl7_language"}}, &nameVar, &iSO639Raw, &hL7LanguageRaw)

	if err != nil {
		return LanguageRow{}, err
	}

	if !found {
		return LanguageRow{}, ErrNotFound
	}

	actual := LanguageRow{
		Id:            key,
		Name:          stringOption(nameVar),
		ISO639Id:      idOption(iSO639Raw),
		HL7LanguageId: idOption(hL7LanguageRaw),
	}

	quotedAliasesList, err := d.Quote("language__aliases")

	if err != nil {
		return LanguageRow{}, err
	}

	aliasesList, err := childStrings(ctx, q, d, quotedAliasesList, "language", key)

	if err != nil {
		return LanguageRow{}, err
	}

	actual.Aliases = aliasesList

	return actual, nil
}

// DeleteLanguage deletes a Language by ID. Its children cascade.
func DeleteLanguage(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "language", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

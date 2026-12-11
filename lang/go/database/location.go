package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
)

// CreateCountryTables creates the table holding Country rows and its child tables.
func CreateCountryTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "country", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "iso_3166_1", Kind: ReferenceColumn, Target: "iso_3166"},
		{Name: "commonwealth_sport_country_code", Kind: ReferenceColumn, Target: "country_code"},
	}, []Child{
		{Name: "aliases", Kind: ChildStrings},
	})
}

// InsertCountry writes a Country. The caller must supply an ID; every reference
// must already be stored.
func InsertCountry(ctx context.Context, q Querier, d Dialect, value country.Country) error {
	if err := requireId(value.Id, "country id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "country", []string{"id", "name", "iso_3166_1", "commonwealth_sport_country_code"}, []any{value.Id.String(), stringValue(value.Name), referenceOption("iso_3166", optioner.Map(value.ISO3166, func(v iso_3166.ISO3166) id.ID { return v.Id })), referenceOption("country_code", optioner.Map(value.Commonwealth, func(v country_code.CountryCode) id.ID { return v.Id }))}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "country", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "country__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpdateCountry rewrites a Country by ID, replacing its child rows.
func UpdateCountry(ctx context.Context, q Querier, d Dialect, value country.Country) error {
	if err := requireId(value.Id, "country id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "country", value.Id, []string{"name", "iso_3166_1", "commonwealth_sport_country_code"}, []any{stringValue(value.Name), referenceOption("iso_3166", optioner.Map(value.ISO3166, func(v iso_3166.ISO3166) id.ID { return v.Id })), referenceOption("country_code", optioner.Map(value.Commonwealth, func(v country_code.CountryCode) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "country", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "country__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpsertCountry writes a Country by ID, inserting it when the row is missing.
func UpsertCountry(ctx context.Context, q Querier, d Dialect, value country.Country) error {
	if err := requireId(value.Id, "country id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "country", []string{"id", "name", "iso_3166_1", "commonwealth_sport_country_code"}, []any{value.Id.String(), stringValue(value.Name), referenceOption("iso_3166", optioner.Map(value.ISO3166, func(v iso_3166.ISO3166) id.ID { return v.Id })), referenceOption("country_code", optioner.Map(value.Commonwealth, func(v country_code.CountryCode) id.ID { return v.Id }))}, []string{"name", "iso_3166_1", "commonwealth_sport_country_code"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "country", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "country__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// CountryRow is a Country as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type CountryRow struct {
	Id             id.ID
	Name           optioner.Option[string]
	ISO3166Id      optioner.Option[id.ID]
	CommonwealthId optioner.Option[id.ID]
	Aliases        optioner.Option[[]string]
}

// GetCountry reads a Country's own values and reference IDs by ID.
func GetCountry(ctx context.Context, q Querier, d Dialect, key id.ID) (CountryRow, error) {
	var nameVar sql.NullString
	var iSO3166Raw sql.NullString
	var commonwealthRaw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "country", key, []string{"name"}, []RefColumn{{Column: "iso_3166_1", Target: "iso_3166"}, {Column: "commonwealth_sport_country_code", Target: "country_code"}}, &nameVar, &iSO3166Raw, &commonwealthRaw)

	if err != nil {
		return CountryRow{}, err
	}

	if !found {
		return CountryRow{}, ErrNotFound
	}

	actual := CountryRow{
		Id:             key,
		Name:           stringOption(nameVar),
		ISO3166Id:      idOption(iSO3166Raw),
		CommonwealthId: idOption(commonwealthRaw),
	}

	quotedAliasesList, err := d.Quote("country__aliases")

	if err != nil {
		return CountryRow{}, err
	}

	aliasesList, err := childStrings(ctx, q, d, quotedAliasesList, "country", key)

	if err != nil {
		return CountryRow{}, err
	}

	actual.Aliases = aliasesList

	return actual, nil
}

// DeleteCountry deletes a Country by ID. Its children cascade.
func DeleteCountry(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "country", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateCountrySubdivisionTables creates the table holding CountrySubdivision rows and its child tables.
func CreateCountrySubdivisionTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "country_subdivision", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "subdivision_name", Kind: TextColumn},
		{Name: "country", Kind: ReferenceColumn, Target: "country", NotNull: true},
		{Name: "iso_3166_2", Kind: ReferenceColumn, Target: "iso_3166_2"},
	}, []Child{
		{Name: "aliases", Kind: ChildStrings},
	})
}

// InsertCountrySubdivision writes a CountrySubdivision. The caller must supply an ID; every reference
// must already be stored.
func InsertCountrySubdivision(ctx context.Context, q Querier, d Dialect, value country.CountrySubdivision) error {
	if err := requireId(value.Id, "country_subdivision id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "country_subdivision", []string{"id", "name", "subdivision_name", "country", "iso_3166_2"}, []any{value.Id.String(), stringValue(value.Name), stringValue(value.SubdivisionName), reference("country", value.Country.Id), referenceOption("iso_3166_2", optioner.Map(value.ISO31662, func(v iso_3166_2.ISO31662) id.ID { return v.Id }))}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "country_subdivision", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "country_subdivision__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpdateCountrySubdivision rewrites a CountrySubdivision by ID, replacing its child rows.
func UpdateCountrySubdivision(ctx context.Context, q Querier, d Dialect, value country.CountrySubdivision) error {
	if err := requireId(value.Id, "country_subdivision id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "country_subdivision", value.Id, []string{"name", "subdivision_name", "country", "iso_3166_2"}, []any{stringValue(value.Name), stringValue(value.SubdivisionName), reference("country", value.Country.Id), referenceOption("iso_3166_2", optioner.Map(value.ISO31662, func(v iso_3166_2.ISO31662) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "country_subdivision", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "country_subdivision__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpsertCountrySubdivision writes a CountrySubdivision by ID, inserting it when the row is missing.
func UpsertCountrySubdivision(ctx context.Context, q Querier, d Dialect, value country.CountrySubdivision) error {
	if err := requireId(value.Id, "country_subdivision id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "country_subdivision", []string{"id", "name", "subdivision_name", "country", "iso_3166_2"}, []any{value.Id.String(), stringValue(value.Name), stringValue(value.SubdivisionName), reference("country", value.Country.Id), referenceOption("iso_3166_2", optioner.Map(value.ISO31662, func(v iso_3166_2.ISO31662) id.ID { return v.Id }))}, []string{"name", "subdivision_name", "country", "iso_3166_2"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "country_subdivision", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "country_subdivision__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// CountrySubdivisionRow is a CountrySubdivision as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type CountrySubdivisionRow struct {
	Id              id.ID
	Name            optioner.Option[string]
	SubdivisionName optioner.Option[string]
	CountryId       id.ID
	ISO31662Id      optioner.Option[id.ID]
	Aliases         optioner.Option[[]string]
}

// GetCountrySubdivision reads a CountrySubdivision's own values and reference IDs by ID.
func GetCountrySubdivision(ctx context.Context, q Querier, d Dialect, key id.ID) (CountrySubdivisionRow, error) {
	var nameVar sql.NullString
	var subdivisionNameVar sql.NullString
	var countryRaw string
	var iSO31662Raw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "country_subdivision", key, []string{"name", "subdivision_name"}, []RefColumn{{Column: "country", Target: "country"}, {Column: "iso_3166_2", Target: "iso_3166_2"}}, &nameVar, &subdivisionNameVar, &countryRaw, &iSO31662Raw)

	if err != nil {
		return CountrySubdivisionRow{}, err
	}

	if !found {
		return CountrySubdivisionRow{}, ErrNotFound
	}

	actual := CountrySubdivisionRow{
		Id:              key,
		Name:            stringOption(nameVar),
		SubdivisionName: stringOption(subdivisionNameVar),
		CountryId:       mustId(countryRaw),
		ISO31662Id:      idOption(iSO31662Raw),
	}

	quotedAliasesList, err := d.Quote("country_subdivision__aliases")

	if err != nil {
		return CountrySubdivisionRow{}, err
	}

	aliasesList, err := childStrings(ctx, q, d, quotedAliasesList, "country_subdivision", key)

	if err != nil {
		return CountrySubdivisionRow{}, err
	}

	actual.Aliases = aliasesList

	return actual, nil
}

// DeleteCountrySubdivision deletes a CountrySubdivision by ID. Its children cascade.
func DeleteCountrySubdivision(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "country_subdivision", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/phone-number"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CreatePhoneNumberTables creates the table holding PhoneNumber rows.
func CreatePhoneNumberTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "phone_number", []Column{
		{Name: "country_code", Kind: IntegerColumn, NotNull: true},
		{Name: "national_significant_number", Kind: TextColumn, NotNull: true},
		{Name: "e164", Kind: TextColumn, NotNull: true, Unique: true},
		{Name: "region_rowid", Kind: ReferenceColumn, Target: "iso_3166", NotNull: true},
		{Name: "extension", Kind: TextColumn},
	}, nil)
}

// InsertPhoneNumber writes a PhoneNumber. The caller must supply an ID and the
// region must already be stored.
func InsertPhoneNumber(ctx context.Context, q Querier, d Dialect, value phone_number.PhoneNumber) error {
	if err := requireId(value.Id, "phone_number id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, "phone_number",
		[]string{"id", "country_code", "national_significant_number", "e164", "region_rowid", "extension"},
		[]any{value.Id.String(), value.CountryCode, value.NationalSignificantNumber, value.E164, reference("iso_3166", value.Region.Id), stringValue(value.Extension)})
}

// UpdatePhoneNumber rewrites a PhoneNumber by ID.
func UpdatePhoneNumber(ctx context.Context, q Querier, d Dialect, value phone_number.PhoneNumber) error {
	if err := requireId(value.Id, "phone_number id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "phone_number", value.Id,
		[]string{"country_code", "national_significant_number", "e164", "region_rowid", "extension"},
		[]any{value.CountryCode, value.NationalSignificantNumber, value.E164, reference("iso_3166", value.Region.Id), stringValue(value.Extension)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertPhoneNumber writes a PhoneNumber by ID, inserting it when the row is
// missing.
func UpsertPhoneNumber(ctx context.Context, q Querier, d Dialect, value phone_number.PhoneNumber) error {
	if err := requireId(value.Id, "phone_number id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, "phone_number",
		[]string{"id", "country_code", "national_significant_number", "e164", "region_rowid", "extension"},
		[]any{value.Id.String(), value.CountryCode, value.NationalSignificantNumber, value.E164, reference("iso_3166", value.Region.Id), stringValue(value.Extension)},
		[]string{"country_code", "national_significant_number", "e164", "region_rowid", "extension"})
}

// PhoneNumberRow is a PhoneNumber as stored, with its region as an ID.
type PhoneNumberRow struct {
	Id                        id.ID
	CountryCode               int
	NationalSignificantNumber string
	E164                      string
	Region                    id.ID
	Extension                 optioner.Option[string]
}

// GetPhoneNumber reads a PhoneNumber by ID.
func GetPhoneNumber(ctx context.Context, q Querier, d Dialect, key id.ID) (PhoneNumberRow, error) {
	var countryCodeVar int
	var numberVar string
	var e164Var string
	var extensionVar sql.NullString
	var regionVar sql.NullString

	found, err := selectRefColumns(ctx, q, d, "phone_number", key,
		[]string{"country_code", "national_significant_number", "e164", "extension"},
		[]RefColumn{{Column: "region_rowid", Target: "iso_3166"}},
		&countryCodeVar, &numberVar, &e164Var, &extensionVar, &regionVar)

	if err != nil {
		return PhoneNumberRow{}, err
	}

	if !found {
		return PhoneNumberRow{}, ErrNotFound
	}

	regionId, err := id.Parse(regionVar.String)

	if err != nil {
		return PhoneNumberRow{}, fmt.Errorf("phone_number region: %w", err)
	}

	return PhoneNumberRow{
		Id:                        key,
		CountryCode:               countryCodeVar,
		NationalSignificantNumber: numberVar,
		E164:                      e164Var,
		Region:                    regionId,
		Extension:                 stringOption(extensionVar),
	}, nil
}

// DeletePhoneNumber deletes a PhoneNumber by ID.
func DeletePhoneNumber(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "phone_number", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

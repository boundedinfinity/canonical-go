package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/driver-license"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// dateValue returns the text form of an optional Date, or nil when absent.
func dateValue(value optioner.Option[modeltime.Date]) any {
	if !value.Defined() {
		return nil
	}

	return value.Get().String()
}

// dateOption returns an optional Date read from a column. An unparseable stored
// date is a programming error and panics, like the other option converters.
func dateOption(value sql.NullString) optioner.Option[modeltime.Date] {
	if !value.Valid {
		return optioner.None[modeltime.Date]()
	}

	parsed, err := modeltime.ParseDate(value.String)

	if err != nil {
		panic(err)
	}

	return optioner.Some(parsed)
}

// CreateDriverLicenseTables creates the table holding DriverLicense rows.
func CreateDriverLicenseTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "driver_license", []Column{
		{Name: "number", Kind: TextColumn, NotNull: true},
		{Name: "issuing_country_rowid", Kind: ReferenceColumn, Target: "country", NotNull: true},
		{Name: "issued_date", Kind: TextColumn},
		{Name: "expiry_date", Kind: TextColumn},
	}, nil)
}

// InsertDriverLicense writes a DriverLicense. The caller must supply an ID and
// the issuing country must already be stored.
func InsertDriverLicense(ctx context.Context, q Querier, d Dialect, value driver_license.DriverLicense) error {
	if err := requireId(value.Id, "driver_license id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, "driver_license",
		[]string{"id", "number", "issuing_country_rowid", "issued_date", "expiry_date"},
		[]any{value.Id.String(), value.Number, reference("country", value.IssuingCountry.Id), dateValue(value.IssuedDate), dateValue(value.ExpiryDate)})
}

// UpdateDriverLicense rewrites a DriverLicense by ID.
func UpdateDriverLicense(ctx context.Context, q Querier, d Dialect, value driver_license.DriverLicense) error {
	if err := requireId(value.Id, "driver_license id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "driver_license", value.Id,
		[]string{"number", "issuing_country_rowid", "issued_date", "expiry_date"},
		[]any{value.Number, reference("country", value.IssuingCountry.Id), dateValue(value.IssuedDate), dateValue(value.ExpiryDate)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertDriverLicense writes a DriverLicense by ID, inserting it when the row is
// missing.
func UpsertDriverLicense(ctx context.Context, q Querier, d Dialect, value driver_license.DriverLicense) error {
	if err := requireId(value.Id, "driver_license id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, "driver_license",
		[]string{"id", "number", "issuing_country_rowid", "issued_date", "expiry_date"},
		[]any{value.Id.String(), value.Number, reference("country", value.IssuingCountry.Id), dateValue(value.IssuedDate), dateValue(value.ExpiryDate)},
		[]string{"number", "issuing_country_rowid", "issued_date", "expiry_date"})
}

// DriverLicenseRow is a DriverLicense as stored, with its issuing country as an
// ID.
type DriverLicenseRow struct {
	Id             id.ID
	Number         string
	IssuingCountry id.ID
	IssuedDate     optioner.Option[modeltime.Date]
	ExpiryDate     optioner.Option[modeltime.Date]
}

// GetDriverLicense reads a DriverLicense by ID.
func GetDriverLicense(ctx context.Context, q Querier, d Dialect, key id.ID) (DriverLicenseRow, error) {
	var numberVar string
	var countryVar sql.NullString
	var issuedVar sql.NullString
	var expiryVar sql.NullString

	found, err := selectRefColumns(ctx, q, d, "driver_license", key,
		[]string{"number", "issued_date", "expiry_date"},
		[]RefColumn{{Column: "issuing_country_rowid", Target: "country"}},
		&numberVar, &issuedVar, &expiryVar, &countryVar)

	if err != nil {
		return DriverLicenseRow{}, err
	}

	if !found {
		return DriverLicenseRow{}, ErrNotFound
	}

	countryId, err := id.Parse(countryVar.String)

	if err != nil {
		return DriverLicenseRow{}, fmt.Errorf("driver_license issuing country: %w", err)
	}

	return DriverLicenseRow{
		Id:             key,
		Number:         numberVar,
		IssuingCountry: countryId,
		IssuedDate:     dateOption(issuedVar),
		ExpiryDate:     dateOption(expiryVar),
	}, nil
}

// DeleteDriverLicense deletes a DriverLicense by ID.
func DeleteDriverLicense(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "driver_license", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreatePassportTables creates the table holding Passport rows.
func CreatePassportTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "passport", []Column{
		{Name: "number", Kind: TextColumn, NotNull: true},
		{Name: "issuing_country_rowid", Kind: ReferenceColumn, Target: "country", NotNull: true},
		{Name: "issued_date", Kind: TextColumn},
		{Name: "expiry_date", Kind: TextColumn},
	}, nil)
}

// InsertPassport writes a Passport. The caller must supply an ID and the issuing
// country must already be stored.
func InsertPassport(ctx context.Context, q Querier, d Dialect, value passport.Passport) error {
	if err := requireId(value.Id, "passport id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, "passport",
		[]string{"id", "number", "issuing_country_rowid", "issued_date", "expiry_date"},
		[]any{value.Id.String(), value.Number, reference("country", value.IssuingCountry.Id), dateValue(value.IssuedDate), dateValue(value.ExpiryDate)})
}

// UpdatePassport rewrites a Passport by ID.
func UpdatePassport(ctx context.Context, q Querier, d Dialect, value passport.Passport) error {
	if err := requireId(value.Id, "passport id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "passport", value.Id,
		[]string{"number", "issuing_country_rowid", "issued_date", "expiry_date"},
		[]any{value.Number, reference("country", value.IssuingCountry.Id), dateValue(value.IssuedDate), dateValue(value.ExpiryDate)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertPassport writes a Passport by ID, inserting it when the row is missing.
func UpsertPassport(ctx context.Context, q Querier, d Dialect, value passport.Passport) error {
	if err := requireId(value.Id, "passport id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, "passport",
		[]string{"id", "number", "issuing_country_rowid", "issued_date", "expiry_date"},
		[]any{value.Id.String(), value.Number, reference("country", value.IssuingCountry.Id), dateValue(value.IssuedDate), dateValue(value.ExpiryDate)},
		[]string{"number", "issuing_country_rowid", "issued_date", "expiry_date"})
}

// PassportRow is a Passport as stored, with its issuing country as an ID.
type PassportRow struct {
	Id             id.ID
	Number         string
	IssuingCountry id.ID
	IssuedDate     optioner.Option[modeltime.Date]
	ExpiryDate     optioner.Option[modeltime.Date]
}

// GetPassport reads a Passport by ID.
func GetPassport(ctx context.Context, q Querier, d Dialect, key id.ID) (PassportRow, error) {
	var numberVar string
	var countryVar sql.NullString
	var issuedVar sql.NullString
	var expiryVar sql.NullString

	found, err := selectRefColumns(ctx, q, d, "passport", key,
		[]string{"number", "issued_date", "expiry_date"},
		[]RefColumn{{Column: "issuing_country_rowid", Target: "country"}},
		&numberVar, &issuedVar, &expiryVar, &countryVar)

	if err != nil {
		return PassportRow{}, err
	}

	if !found {
		return PassportRow{}, ErrNotFound
	}

	countryId, err := id.Parse(countryVar.String)

	if err != nil {
		return PassportRow{}, fmt.Errorf("passport issuing country: %w", err)
	}

	return PassportRow{
		Id:             key,
		Number:         numberVar,
		IssuingCountry: countryId,
		IssuedDate:     dateOption(issuedVar),
		ExpiryDate:     dateOption(expiryVar),
	}, nil
}

// DeletePassport deletes a Passport by ID.
func DeletePassport(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "passport", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

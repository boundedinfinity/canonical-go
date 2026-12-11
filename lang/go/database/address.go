package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
)

// CreateEmailAddressTables creates the table holding EmailAddress rows and its child tables.
func CreateEmailAddressTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "email_address", []Column{
		{Name: "address", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn},
	}, []Child{
		{Name: "labels", Kind: ChildJoin, Target: "label"},
		{Name: "active_period", Kind: ChildStruct, Columns: []Column{
			{Name: "start", Kind: TextColumn},
			{Name: "end", Kind: TextColumn},
		}},
	})
}

// InsertEmailAddress writes a EmailAddress. The caller must supply an ID; every reference
// must already be stored.
func InsertEmailAddress(ctx context.Context, q Querier, d Dialect, value email_address.EmailAddress) error {
	if err := requireId(value.Id, "email_address id"); err != nil {
		return err
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	if err := insertColumns(ctx, q, d, "email_address", []string{"id", "address", "name"}, []any{value.Id.String(), value.Address, stringValue(value.Name)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "email_address", value.Id)

	if err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "email_address__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return replaceEmailAddressActivePeriod(ctx, q, d, rowid, value.ActivePeriod)
}

// UpdateEmailAddress rewrites a EmailAddress by ID, replacing its child rows.
func UpdateEmailAddress(ctx context.Context, q Querier, d Dialect, value email_address.EmailAddress) error {
	if err := requireId(value.Id, "email_address id"); err != nil {
		return err
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	affected, err := updateColumns(ctx, q, d, "email_address", value.Id, []string{"address", "name"}, []any{value.Address, stringValue(value.Name)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "email_address", value.Id)

	if err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "email_address__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return replaceEmailAddressActivePeriod(ctx, q, d, rowid, value.ActivePeriod)
}

// UpsertEmailAddress writes a EmailAddress by ID, inserting it when the row is missing.
func UpsertEmailAddress(ctx context.Context, q Querier, d Dialect, value email_address.EmailAddress) error {
	if err := requireId(value.Id, "email_address id"); err != nil {
		return err
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	if err := upsertColumns(ctx, q, d, "email_address", []string{"id", "address", "name"}, []any{value.Id.String(), value.Address, stringValue(value.Name)}, []string{"address", "name"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "email_address", value.Id)

	if err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "email_address__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return replaceEmailAddressActivePeriod(ctx, q, d, rowid, value.ActivePeriod)
}

// EmailAddressRow is a EmailAddress as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models. The Active Period
// is stored in its own child row.
type EmailAddressRow struct {
	Id           id.ID
	Address      string
	Name         optioner.Option[string]
	LabelsIds    optioner.Option[[]id.ID]
	ActivePeriod optioner.Option[modeltime.DateTimeRange]
}

// GetEmailAddress reads a EmailAddress's own values and reference IDs by ID.
func GetEmailAddress(ctx context.Context, q Querier, d Dialect, key id.ID) (EmailAddressRow, error) {
	var addressVar string
	var nameVar sql.NullString

	found, err := selectColumns(ctx, q, d, "email_address", key, []string{"address", "name"}, &addressVar, &nameVar)

	if err != nil {
		return EmailAddressRow{}, err
	}

	if !found {
		return EmailAddressRow{}, ErrNotFound
	}

	actual := EmailAddressRow{
		Id:      key,
		Address: addressVar,
		Name:    stringOption(nameVar),
	}

	labelsIds, err := joinIds(ctx, q, d, "email_address__labels", "label", "email_address", key)

	if err != nil {
		return EmailAddressRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	activePeriod, err := getEmailAddressActivePeriod(ctx, q, d, key)

	if err != nil {
		return EmailAddressRow{}, err
	}

	actual.ActivePeriod = activePeriod

	return actual, nil
}

// replaceEmailAddressActivePeriod replaces the Active Period child row of an
// EmailAddress. An absent option leaves no row.
func replaceEmailAddressActivePeriod(ctx context.Context, q Querier, d Dialect, rowid int64, value optioner.Option[modeltime.DateTimeRange]) error {
	quotedTable, err := d.Quote("email_address__active_period")

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedTable, rowid); err != nil {
		return fmt.Errorf("clearing email_address__active_period: %w", err)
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
		return fmt.Errorf("inserting email_address__active_period: %w", err)
	}

	return nil
}

// getEmailAddressActivePeriod reads the Active Period child row of an
// EmailAddress. No row means the option is absent.
func getEmailAddressActivePeriod(ctx context.Context, q Querier, d Dialect, key id.ID) (optioner.Option[modeltime.DateTimeRange], error) {
	none := optioner.None[modeltime.DateTimeRange]()

	quotedTable, err := d.Quote("email_address__active_period")

	if err != nil {
		return none, err
	}

	quotedOwner, err := d.Quote("email_address")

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

	if err == sql.ErrNoRows {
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

	period, err := modeltime.NewDateTimeRange(start, end)

	if err != nil {
		return none, err
	}

	return optioner.Some(period), nil
}

// DeleteEmailAddress deletes a EmailAddress by ID. Its children cascade.
func DeleteEmailAddress(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "email_address", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateMailingAddressTables creates the table holding MailingAddress rows and its child tables.
func CreateMailingAddressTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "mailing_address", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "organization", Kind: TextColumn},
		{Name: "dependent_locality", Kind: TextColumn},
		{Name: "locality", Kind: TextColumn},
		{Name: "postal_code", Kind: TextColumn},
		{Name: "sorting_code", Kind: TextColumn},
		{Name: "subdivision", Kind: ReferenceColumn, Target: "country_subdivision"},
		{Name: "country", Kind: ReferenceColumn, Target: "country", NotNull: true},
	}, []Child{
		{Name: "address_lines", Kind: ChildStrings},
		{Name: "delivery_instructions", Kind: ChildStrings},
		{Name: "labels", Kind: ChildJoin, Target: "label"},
		{Name: "active_period", Kind: ChildStruct, Columns: []Column{
			{Name: "start", Kind: TextColumn},
			{Name: "end", Kind: TextColumn},
		}},
	})
}

// InsertMailingAddress writes a MailingAddress. The caller must supply an ID; every reference
// must already be stored.
func InsertMailingAddress(ctx context.Context, q Querier, d Dialect, value mailing_address.MailingAddress) error {
	if err := requireId(value.Id, "mailing_address id"); err != nil {
		return err
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	if err := insertColumns(ctx, q, d, "mailing_address", []string{"id", "name", "organization", "dependent_locality", "locality", "postal_code", "sorting_code", "subdivision", "country"}, []any{value.Id.String(), stringValue(value.Name), stringValue(value.Organization), stringValue(value.DependentLocality), stringValue(value.Locality), stringValue(value.PostalCode), stringValue(value.SortingCode), referenceOption("country_subdivision", optioner.Map(value.Subdivision, func(v country.CountrySubdivision) id.ID { return v.Id })), reference("country", value.Country.Id)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "mailing_address", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStringSlice(ctx, q, d, "mailing_address__address_lines", rowid, value.AddressLines); err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "mailing_address__delivery_instructions", rowid, value.DeliveryInstructions); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "mailing_address__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return replaceMailingAddressActivePeriod(ctx, q, d, rowid, value.ActivePeriod)
}

// UpdateMailingAddress rewrites a MailingAddress by ID, replacing its child rows.
func UpdateMailingAddress(ctx context.Context, q Querier, d Dialect, value mailing_address.MailingAddress) error {
	if err := requireId(value.Id, "mailing_address id"); err != nil {
		return err
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	affected, err := updateColumns(ctx, q, d, "mailing_address", value.Id, []string{"name", "organization", "dependent_locality", "locality", "postal_code", "sorting_code", "subdivision", "country"}, []any{stringValue(value.Name), stringValue(value.Organization), stringValue(value.DependentLocality), stringValue(value.Locality), stringValue(value.PostalCode), stringValue(value.SortingCode), referenceOption("country_subdivision", optioner.Map(value.Subdivision, func(v country.CountrySubdivision) id.ID { return v.Id })), reference("country", value.Country.Id)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "mailing_address", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStringSlice(ctx, q, d, "mailing_address__address_lines", rowid, value.AddressLines); err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "mailing_address__delivery_instructions", rowid, value.DeliveryInstructions); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "mailing_address__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return replaceMailingAddressActivePeriod(ctx, q, d, rowid, value.ActivePeriod)
}

// UpsertMailingAddress writes a MailingAddress by ID, inserting it when the row is missing.
func UpsertMailingAddress(ctx context.Context, q Querier, d Dialect, value mailing_address.MailingAddress) error {
	if err := requireId(value.Id, "mailing_address id"); err != nil {
		return err
	}

	var labelsIds []id.ID

	if value.Labels.Defined() {
		labelsIds = make([]id.ID, len(value.Labels.Get()))

		for i, v := range value.Labels.Get() {
			labelsIds[i] = v.Id
		}
	}

	if err := upsertColumns(ctx, q, d, "mailing_address", []string{"id", "name", "organization", "dependent_locality", "locality", "postal_code", "sorting_code", "subdivision", "country"}, []any{value.Id.String(), stringValue(value.Name), stringValue(value.Organization), stringValue(value.DependentLocality), stringValue(value.Locality), stringValue(value.PostalCode), stringValue(value.SortingCode), referenceOption("country_subdivision", optioner.Map(value.Subdivision, func(v country.CountrySubdivision) id.ID { return v.Id })), reference("country", value.Country.Id)}, []string{"name", "organization", "dependent_locality", "locality", "postal_code", "sorting_code", "subdivision", "country"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "mailing_address", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStringSlice(ctx, q, d, "mailing_address__address_lines", rowid, value.AddressLines); err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "mailing_address__delivery_instructions", rowid, value.DeliveryInstructions); err != nil {
		return err
	}

	if err := replaceJoin(ctx, q, d, "mailing_address__labels", "label", rowid, labelsIds); err != nil {
		return err
	}

	return replaceMailingAddressActivePeriod(ctx, q, d, rowid, value.ActivePeriod)
}

// MailingAddressRow is a MailingAddress as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models. The Active Period is
// stored in its own child row.
type MailingAddressRow struct {
	Id                   id.ID
	Name                 optioner.Option[string]
	Organization         optioner.Option[string]
	DependentLocality    optioner.Option[string]
	Locality             optioner.Option[string]
	PostalCode           optioner.Option[string]
	SortingCode          optioner.Option[string]
	SubdivisionId        optioner.Option[id.ID]
	CountryId            id.ID
	LabelsIds            optioner.Option[[]id.ID]
	AddressLines         []string
	DeliveryInstructions optioner.Option[[]string]
	ActivePeriod         optioner.Option[modeltime.DateTimeRange]
}

// GetMailingAddress reads a MailingAddress's own values and reference IDs by ID.
func GetMailingAddress(ctx context.Context, q Querier, d Dialect, key id.ID) (MailingAddressRow, error) {
	var nameVar sql.NullString
	var organizationVar sql.NullString
	var dependentLocalityVar sql.NullString
	var localityVar sql.NullString
	var postalCodeVar sql.NullString
	var sortingCodeVar sql.NullString
	var subdivisionRaw sql.NullString
	var countryRaw string

	found, err := selectRefColumns(ctx, q, d, "mailing_address", key, []string{"name", "organization", "dependent_locality", "locality", "postal_code", "sorting_code"}, []RefColumn{{Column: "subdivision", Target: "country_subdivision"}, {Column: "country", Target: "country"}}, &nameVar, &organizationVar, &dependentLocalityVar, &localityVar, &postalCodeVar, &sortingCodeVar, &subdivisionRaw, &countryRaw)

	if err != nil {
		return MailingAddressRow{}, err
	}

	if !found {
		return MailingAddressRow{}, ErrNotFound
	}

	actual := MailingAddressRow{
		Id:                key,
		Name:              stringOption(nameVar),
		Organization:      stringOption(organizationVar),
		DependentLocality: stringOption(dependentLocalityVar),
		Locality:          stringOption(localityVar),
		PostalCode:        stringOption(postalCodeVar),
		SortingCode:       stringOption(sortingCodeVar),
		SubdivisionId:     idOption(subdivisionRaw),
		CountryId:         mustId(countryRaw),
	}

	labelsIds, err := joinIds(ctx, q, d, "mailing_address__labels", "label", "mailing_address", key)

	if err != nil {
		return MailingAddressRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	quotedAddressLinesList, err := d.Quote("mailing_address__address_lines")

	if err != nil {
		return MailingAddressRow{}, err
	}

	addressLinesList, err := childStrings(ctx, q, d, quotedAddressLinesList, "mailing_address", key)

	if err != nil {
		return MailingAddressRow{}, err
	}

	if addressLinesList.Defined() {
		actual.AddressLines = addressLinesList.Get()
	}

	quotedDeliveryInstructionsList, err := d.Quote("mailing_address__delivery_instructions")

	if err != nil {
		return MailingAddressRow{}, err
	}

	deliveryInstructionsList, err := childStrings(ctx, q, d, quotedDeliveryInstructionsList, "mailing_address", key)

	if err != nil {
		return MailingAddressRow{}, err
	}

	actual.DeliveryInstructions = deliveryInstructionsList

	activePeriod, err := getMailingAddressActivePeriod(ctx, q, d, key)

	if err != nil {
		return MailingAddressRow{}, err
	}

	actual.ActivePeriod = activePeriod

	return actual, nil
}

// replaceMailingAddressActivePeriod replaces the Active Period child row of a
// MailingAddress. An absent option leaves no row.
func replaceMailingAddressActivePeriod(ctx context.Context, q Querier, d Dialect, rowid int64, value optioner.Option[modeltime.DateTimeRange]) error {
	quotedTable, err := d.Quote("mailing_address__active_period")

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedTable, rowid); err != nil {
		return fmt.Errorf("clearing mailing_address__active_period: %w", err)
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
		return fmt.Errorf("inserting mailing_address__active_period: %w", err)
	}

	return nil
}

// getMailingAddressActivePeriod reads the Active Period child row of a
// MailingAddress. No row means the option is absent.
func getMailingAddressActivePeriod(ctx context.Context, q Querier, d Dialect, key id.ID) (optioner.Option[modeltime.DateTimeRange], error) {
	none := optioner.None[modeltime.DateTimeRange]()

	quotedTable, err := d.Quote("mailing_address__active_period")

	if err != nil {
		return none, err
	}

	quotedOwner, err := d.Quote("mailing_address")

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

	if err == sql.ErrNoRows {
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

	period, err := modeltime.NewDateTimeRange(start, end)

	if err != nil {
		return none, err
	}

	return optioner.Some(period), nil
}

// DeleteMailingAddress deletes a MailingAddress by ID. Its children cascade.
func DeleteMailingAddress(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "mailing_address", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

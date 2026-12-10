package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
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
	})
}

// InsertEmailAddress writes a EmailAddress. The caller must supply an ID; every reference
// must already be stored.
func InsertEmailAddress(ctx context.Context, q Querier, d Dialect, value emailaddress.EmailAddress) error {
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

	return nil
}

// UpdateEmailAddress rewrites a EmailAddress by ID, replacing its child rows.
func UpdateEmailAddress(ctx context.Context, q Querier, d Dialect, value emailaddress.EmailAddress) error {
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

	return nil
}

// UpsertEmailAddress writes a EmailAddress by ID, inserting it when the row is missing.
func UpsertEmailAddress(ctx context.Context, q Querier, d Dialect, value emailaddress.EmailAddress) error {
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

	return nil
}

// EmailAddressRow is a EmailAddress as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type EmailAddressRow struct {
	Id        id.ID
	Address   string
	Name      optioner.Option[string]
	LabelsIds optioner.Option[[]id.ID]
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

	return actual, nil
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
	})
}

// InsertMailingAddress writes a MailingAddress. The caller must supply an ID; every reference
// must already be stored.
func InsertMailingAddress(ctx context.Context, q Querier, d Dialect, value mailingaddress.MailingAddress) error {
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

	return nil
}

// UpdateMailingAddress rewrites a MailingAddress by ID, replacing its child rows.
func UpdateMailingAddress(ctx context.Context, q Querier, d Dialect, value mailingaddress.MailingAddress) error {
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

	return nil
}

// UpsertMailingAddress writes a MailingAddress by ID, inserting it when the row is missing.
func UpsertMailingAddress(ctx context.Context, q Querier, d Dialect, value mailingaddress.MailingAddress) error {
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

	return nil
}

// MailingAddressRow is a MailingAddress as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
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

	return actual, nil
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

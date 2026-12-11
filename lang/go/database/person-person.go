package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// bodyMeasurementFields lists the Body Measurement fields that are a Length,
// in column order.
var bodyMeasurementLengthFields = []struct {
	Name  string
	Field func(body person.BodyMeasurement) optioner.Option[length.Length]
}{
	{"height", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.Height }},
	{"neck_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.NeckGirth }},
	{"shoulder_width", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.ShoulderWidth }},
	{"chest_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.ChestGirth }},
	{"under_bust_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.UnderBustGirth }},
	{"waist_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.WaistGirth }},
	{"hip_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.HipGirth }},
	{"arm_length", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.ArmLength }},
	{"upper_arm_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.UpperArmGirth }},
	{"wrist_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.WristGirth }},
	{"inside_leg_length", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.InsideLegLength }},
	{"outside_leg_length", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.OutsideLegLength }},
	{"thigh_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.ThighGirth }},
	{"head_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.HeadGirth }},
	{"foot_length", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.FootLength }},
	{"hand_girth", func(body person.BodyMeasurement) optioner.Option[length.Length] { return body.HandGirth }},
}

// CreatePersonTables creates the tables holding Person rows, their joins, and
// the nested Body Measurement tables.
func CreatePersonTables(ctx context.Context, q Querier, d Dialect) error {
	var measurementChildren []Child

	for _, field := range bodyMeasurementLengthFields {
		measurementChildren = append(measurementChildren, Child{
			Name: field.Name,
			Kind: ChildStruct,
			Columns: []Column{
				{Name: "amount", Kind: FloatColumn, NotNull: true},
				{Name: "unit", Kind: ReferenceColumn, Target: "length_unit", NotNull: true},
			},
		})
	}

	measurementChildren = append(measurementChildren, Child{
		Name: "weight",
		Kind: ChildStruct,
		Columns: []Column{
			{Name: "amount", Kind: FloatColumn, NotNull: true},
			{Name: "unit", Kind: ReferenceColumn, Target: "mass_unit", NotNull: true},
		},
	})

	return createEntityTables(ctx, q, d, "person", []Column{
		{Name: "preferred_name", Kind: IntegerColumn},
		{Name: "preferred_language", Kind: IntegerColumn},
		{Name: "preferred_email_address", Kind: IntegerColumn},
		{Name: "preferred_mailing_address", Kind: IntegerColumn},
		{Name: "description", Kind: LongTextColumn},
		{Name: "sex", Kind: ReferenceColumn, Target: "sex"},
		{Name: "ethnicity", Kind: ReferenceColumn, Target: "ethnicity"},
	}, []Child{
		{Name: "names", Kind: ChildJoin, Target: "categorized_name"},
		{Name: "dates", Kind: ChildJoin, Target: "categorized_date"},
		{Name: "body_measurement", Kind: ChildStruct, Children: measurementChildren},
		{Name: "languages", Kind: ChildJoin, Target: "language"},
		{Name: "email_addresses", Kind: ChildJoin, Target: "email_address"},
		{Name: "mailing_addresses", Kind: ChildJoin, Target: "mailing_address"},
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// MeasurementRow is one stored measurement: its amount and unit ID.
type MeasurementRow struct {
	Amount float64
	UnitId id.ID
}

// BodyMeasurementRow is a stored Body Measurement, one entry per field.
type BodyMeasurementRow struct {
	Height           optioner.Option[MeasurementRow]
	Weight           optioner.Option[MeasurementRow]
	NeckGirth        optioner.Option[MeasurementRow]
	ShoulderWidth    optioner.Option[MeasurementRow]
	ChestGirth       optioner.Option[MeasurementRow]
	UnderBustGirth   optioner.Option[MeasurementRow]
	WaistGirth       optioner.Option[MeasurementRow]
	HipGirth         optioner.Option[MeasurementRow]
	ArmLength        optioner.Option[MeasurementRow]
	UpperArmGirth    optioner.Option[MeasurementRow]
	WristGirth       optioner.Option[MeasurementRow]
	InsideLegLength  optioner.Option[MeasurementRow]
	OutsideLegLength optioner.Option[MeasurementRow]
	ThighGirth       optioner.Option[MeasurementRow]
	HeadGirth        optioner.Option[MeasurementRow]
	FootLength       optioner.Option[MeasurementRow]
	HandGirth        optioner.Option[MeasurementRow]
}

// PersonRow is a Person as stored: its own values plus the IDs of its
// references and the resolved shape of its Body Measurement.
type PersonRow struct {
	Id                      id.ID
	Names                   []id.ID
	PreferredName           optioner.Option[int]
	SexId                   optioner.Option[id.ID]
	EthnicityId             optioner.Option[id.ID]
	Dates                   optioner.Option[[]id.ID]
	BodyMeasurement         optioner.Option[BodyMeasurementRow]
	Languages               optioner.Option[[]id.ID]
	PreferredLanguage       optioner.Option[int]
	EmailAddresses          optioner.Option[[]id.ID]
	PreferredEmailAddress   optioner.Option[int]
	MailingAddresses        optioner.Option[[]id.ID]
	PreferredMailingAddress optioner.Option[int]
	Description             optioner.Option[description.Description]
	Labels                  optioner.Option[[]id.ID]
}

// InsertPerson writes a Person. The caller must supply an ID and every
// reference must already be stored.
func InsertPerson(ctx context.Context, q Querier, d Dialect, value person.Person) error {
	return writePerson(ctx, q, d, value, "insert")
}

// UpdatePerson rewrites a Person by ID, replacing its child rows.
func UpdatePerson(ctx context.Context, q Querier, d Dialect, value person.Person) error {
	return writePerson(ctx, q, d, value, "update")
}

// UpsertPerson writes a Person by ID, inserting it when the row is missing.
func UpsertPerson(ctx context.Context, q Querier, d Dialect, value person.Person) error {
	return writePerson(ctx, q, d, value, "upsert")
}

func writePerson(ctx context.Context, q Querier, d Dialect, value person.Person, verb string) error {
	if err := requireId(value.Id, "person id"); err != nil {
		return err
	}

	columns := []string{
		"id", "preferred_name", "preferred_language", "preferred_email_address",
		"preferred_mailing_address", "description", "sex", "ethnicity",
	}
	values := []any{
		value.Id.String(),
		intValue(value.PreferredName),
		intValue(value.PreferredLanguage),
		intValue(value.PreferredEmailAddress),
		intValue(value.PreferredMailingAddress),
		descriptionValue(value.Description),
		referenceOption("sex", optioner.Map(value.Sex, func(v person.Sex) id.ID { return v.Id })),
		referenceOption("ethnicity", optioner.Map(value.Ethnicity, func(v person.Ethnicity) id.ID { return v.Id })),
	}

	switch verb {
	case "insert":
		if err := insertColumns(ctx, q, d, "person", columns, values); err != nil {
			return err
		}
	case "update":
		affected, err := updateColumns(ctx, q, d, "person", value.Id, columns[1:], values[1:])

		if err != nil {
			return err
		}

		if affected == 0 {
			return ErrNotFound
		}
	case "upsert":
		if err := upsertColumns(ctx, q, d, "person", columns, values, columns[1:]); err != nil {
			return err
		}
	}

	rowid, err := entityRowid(ctx, q, d, "person", value.Id)

	if err != nil {
		return err
	}

	joins := []struct {
		Name   string
		Target string
		Ids    []id.ID
	}{
		{"names", "categorized_name", categorizedNameIds(value.Names)},
		{"dates", "categorized_date", categorizedDateIds(value.Dates)},
		{"languages", "language", languageIds(value.Languages)},
		{"email_addresses", "email_address", emailAddressIds(value.EmailAddresses)},
		{"mailing_addresses", "mailing_address", mailingAddressIds(value.MailingAddresses)},
		{"labels", "label", personLabelIds(value.Labels)},
	}

	for _, join := range joins {
		if err := replaceJoin(ctx, q, d, "person__"+join.Name, join.Target, rowid, join.Ids); err != nil {
			return err
		}
	}

	return replaceBodyMeasurement(ctx, q, d, rowid, value.BodyMeasurement)
}

// GetPerson reads a Person's own values, reference IDs, and stored Body
// Measurement by ID.
func GetPerson(ctx context.Context, q Querier, d Dialect, key id.ID) (PersonRow, error) {
	var (
		preferredNameVar           sql.NullInt64
		preferredLanguageVar       sql.NullInt64
		preferredEmailAddressVar   sql.NullInt64
		preferredMailingAddressVar sql.NullInt64
		descriptionVar             sql.NullString
		sexVar                     sql.NullString
		ethnicityVar               sql.NullString
	)

	found, err := selectColumns(ctx, q, d, "person", key, []string{
		"preferred_name", "preferred_language", "preferred_email_address",
		"preferred_mailing_address", "description", "sex", "ethnicity",
	}, &preferredNameVar, &preferredLanguageVar, &preferredEmailAddressVar,
		&preferredMailingAddressVar, &descriptionVar, &sexVar, &ethnicityVar)

	if err != nil {
		return PersonRow{}, err
	}

	if !found {
		return PersonRow{}, ErrNotFound
	}

	actual := PersonRow{
		Id:                      key,
		PreferredName:           intOption(preferredNameVar),
		PreferredLanguage:       intOption(preferredLanguageVar),
		PreferredEmailAddress:   intOption(preferredEmailAddressVar),
		PreferredMailingAddress: intOption(preferredMailingAddressVar),
		Description:             descriptionOption(descriptionVar),
		SexId:                   idOption(sexVar),
		EthnicityId:             idOption(ethnicityVar),
		Names:                   nil,
		Dates:                   optioner.None[[]id.ID](),
		Languages:               optioner.None[[]id.ID](),
		EmailAddresses:          optioner.None[[]id.ID](),
		MailingAddresses:        optioner.None[[]id.ID](),
		Labels:                  optioner.None[[]id.ID](),
		BodyMeasurement:         optioner.None[BodyMeasurementRow](),
	}

	if actual.Names, err = personJoinIds(ctx, q, d, "names", "categorized_name", key); err != nil {
		return PersonRow{}, err
	}

	if actual.Dates, err = personOptionalJoinIds(ctx, q, d, "dates", "categorized_date", key); err != nil {
		return PersonRow{}, err
	}

	if actual.Languages, err = personOptionalJoinIds(ctx, q, d, "languages", "language", key); err != nil {
		return PersonRow{}, err
	}

	if actual.EmailAddresses, err = personOptionalJoinIds(ctx, q, d, "email_addresses", "email_address", key); err != nil {
		return PersonRow{}, err
	}

	if actual.MailingAddresses, err = personOptionalJoinIds(ctx, q, d, "mailing_addresses", "mailing_address", key); err != nil {
		return PersonRow{}, err
	}

	if actual.Labels, err = personOptionalJoinIds(ctx, q, d, "labels", "label", key); err != nil {
		return PersonRow{}, err
	}

	if actual.BodyMeasurement, err = readBodyMeasurement(ctx, q, d, key); err != nil {
		return PersonRow{}, err
	}

	return actual, nil
}

// DeletePerson deletes a Person by ID. Its joins and Body Measurement cascade.
func DeletePerson(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "person", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func personJoinIds(ctx context.Context, q Querier, d Dialect, field, targetTable string, key id.ID) ([]id.ID, error) {
	return joinIds(ctx, q, d, "person__"+field, targetTable, "person", key)
}

func personOptionalJoinIds(ctx context.Context, q Querier, d Dialect, field, targetTable string, key id.ID) (optioner.Option[[]id.ID], error) {
	ids, err := personJoinIds(ctx, q, d, field, targetTable, key)

	if err != nil {
		return optioner.None[[]id.ID](), err
	}

	if len(ids) == 0 {
		return optioner.None[[]id.ID](), nil
	}

	return optioner.Some(ids), nil
}

func replaceBodyMeasurement(ctx context.Context, q Querier, d Dialect, personRowid int64, body optioner.Option[person.BodyMeasurement]) error {
	quotedBody, err := d.Quote("person__body_measurement")

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedBody, personRowid); err != nil {
		return fmt.Errorf("clearing person__body_measurement: %w", err)
	}

	if body.Empty() {
		return nil
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	if _, err := q.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s ("owner_rowid") VALUES (%s)`, quotedBody, p1), personRowid,
	); err != nil {
		return fmt.Errorf("inserting person__body_measurement: %w", err)
	}

	p2, err := d.Placeholder(1)

	if err != nil {
		return err
	}

	var bodyRowid int64

	if err := q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT "rowid" FROM %s WHERE "owner_rowid" = %s`, quotedBody, p2), personRowid,
	).Scan(&bodyRowid); err != nil {
		return fmt.Errorf("reading person__body_measurement rowid: %w", err)
	}

	if err := insertMeasurements(ctx, q, d, "person__body_measurement", "length_unit", bodyRowid, body.Get()); err != nil {
		return err
	}

	if body.Get().Weight.Defined() {
		return insertMeasurementRow(ctx, q, d, "person__body_measurement__weight", "mass_unit", bodyRowid, body.Get().Weight.Get().Amount, body.Get().Weight.Get().Unit.Id)
	}

	return nil
}

func insertMeasurements(ctx context.Context, q Querier, d Dialect, ownerTable, unitTable string, ownerRowid int64, body person.BodyMeasurement) error {
	for _, field := range bodyMeasurementLengthFields {
		value := field.Field(body)

		if value.Empty() {
			continue
		}

		if err := insertMeasurementRow(ctx, q, d, ownerTable+"__"+field.Name, "length_unit", ownerRowid, value.Get().Amount, value.Get().Unit.Id); err != nil {
			return err
		}
	}

	return nil
}

func insertMeasurementRow(ctx context.Context, q Querier, d Dialect, table, unitTable string, ownerRowid int64, amount float64, unitId id.ID) error {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return err
	}

	quotedUnit, err := d.Quote(unitTable)

	if err != nil {
		return err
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
			`INSERT INTO %s ("owner_rowid", "amount", "unit") VALUES (%s, %s, (SELECT "rowid" FROM %s WHERE "id" = %s))`,
			quotedTable, p1, p2, quotedUnit, p3,
		),
		ownerRowid, amount, unitId.String(),
	); err != nil {
		return fmt.Errorf("inserting %s: %w", table, err)
	}

	return nil
}

func readBodyMeasurement(ctx context.Context, q Querier, d Dialect, key id.ID) (optioner.Option[BodyMeasurementRow], error) {
	quotedBody, err := d.Quote("person__body_measurement")

	if err != nil {
		return optioner.None[BodyMeasurementRow](), err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return optioner.None[BodyMeasurementRow](), err
	}

	var bodyRowid int64

	quotedPerson, err := d.Quote("person")

	if err != nil {
		return optioner.None[BodyMeasurementRow](), err
	}

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(`SELECT "rowid" FROM %s WHERE "owner_rowid" = (SELECT "rowid" FROM %s WHERE "id" = %s)`, quotedBody, quotedPerson, p1), key,
	).Scan(&bodyRowid)

	if err == sql.ErrNoRows {
		return optioner.None[BodyMeasurementRow](), nil
	}

	if err != nil {
		return optioner.None[BodyMeasurementRow](), err
	}

	row := BodyMeasurementRow{}

	for _, field := range bodyMeasurementLengthFields {
		value, err := readMeasurement(ctx, q, d, "person__body_measurement__"+field.Name, "length_unit", bodyRowid)

		if err != nil {
			return optioner.None[BodyMeasurementRow](), err
		}

		setLengthMeasurement(&row, field.Name, value)
	}

	weight, err := readMassMeasurement(ctx, q, d, bodyRowid)

	if err != nil {
		return optioner.None[BodyMeasurementRow](), err
	}

	row.Weight = weight

	return optioner.Some(row), nil
}

func readMeasurement(ctx context.Context, q Querier, d Dialect, table, unitTable string, ownerRowid int64) (optioner.Option[MeasurementRow], error) {
	quotedTable, err := d.Quote(table)

	if err != nil {
		return optioner.None[MeasurementRow](), err
	}

	quotedUnit, err := d.Quote(unitTable)

	if err != nil {
		return optioner.None[MeasurementRow](), err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return optioner.None[MeasurementRow](), err
	}

	var (
		amountVar float64
		unitVar   string
	)

	err = q.QueryRowContext(ctx,
		fmt.Sprintf(
			`SELECT "amount", (SELECT "id" FROM %s WHERE "rowid" = %s."unit") FROM %s WHERE "owner_rowid" = %s`,
			quotedUnit, quotedTable, quotedTable, p1,
		),
		ownerRowid,
	).Scan(&amountVar, &unitVar)

	if err == sql.ErrNoRows {
		return optioner.None[MeasurementRow](), nil
	}

	if err != nil {
		return optioner.None[MeasurementRow](), err
	}

	return optioner.Some(MeasurementRow{Amount: amountVar, UnitId: mustId(unitVar)}), nil
}

func readMassMeasurement(ctx context.Context, q Querier, d Dialect, bodyRowid int64) (optioner.Option[MeasurementRow], error) {
	return readMeasurement(ctx, q, d, "person__body_measurement__weight", "mass_unit", bodyRowid)
}

func setLengthMeasurement(row *BodyMeasurementRow, name string, value optioner.Option[MeasurementRow]) {
	switch name {
	case "height":
		row.Height = value
	case "neck_girth":
		row.NeckGirth = value
	case "shoulder_width":
		row.ShoulderWidth = value
	case "chest_girth":
		row.ChestGirth = value
	case "under_bust_girth":
		row.UnderBustGirth = value
	case "waist_girth":
		row.WaistGirth = value
	case "hip_girth":
		row.HipGirth = value
	case "arm_length":
		row.ArmLength = value
	case "upper_arm_girth":
		row.UpperArmGirth = value
	case "wrist_girth":
		row.WristGirth = value
	case "inside_leg_length":
		row.InsideLegLength = value
	case "outside_leg_length":
		row.OutsideLegLength = value
	case "thigh_girth":
		row.ThighGirth = value
	case "head_girth":
		row.HeadGirth = value
	case "foot_length":
		row.FootLength = value
	case "hand_girth":
		row.HandGirth = value
	}
}

func categorizedNameIds(values []name.CategorizedName) []id.ID {
	ids := make([]id.ID, len(values))

	for i, value := range values {
		ids[i] = value.Id
	}

	return ids
}

func categorizedDateIds(values optioner.Option[[]modeltime.CategorizedDate]) []id.ID {
	if values.Empty() {
		return nil
	}

	ids := make([]id.ID, len(values.Get()))

	for i, value := range values.Get() {
		ids[i] = value.Id
	}

	return ids
}

func languageIds(values optioner.Option[[]language.Language]) []id.ID {
	if values.Empty() {
		return nil
	}

	ids := make([]id.ID, len(values.Get()))

	for i, value := range values.Get() {
		ids[i] = value.Id
	}

	return ids
}

func emailAddressIds(values optioner.Option[[]email_address.EmailAddress]) []id.ID {
	if values.Empty() {
		return nil
	}

	ids := make([]id.ID, len(values.Get()))

	for i, value := range values.Get() {
		ids[i] = value.Id
	}

	return ids
}

func mailingAddressIds(values optioner.Option[[]mailing_address.MailingAddress]) []id.ID {
	if values.Empty() {
		return nil
	}

	ids := make([]id.ID, len(values.Get()))

	for i, value := range values.Get() {
		ids[i] = value.Id
	}

	return ids
}

func personLabelIds(values optioner.Option[[]label.Label]) []id.ID {
	if values.Empty() {
		return nil
	}

	ids := make([]id.ID, len(values.Get()))

	for i, value := range values.Get() {
		ids[i] = value.Id
	}

	return ids
}

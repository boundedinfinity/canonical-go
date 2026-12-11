package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
)

// CreateSexTables creates the table holding Sex rows and its child tables.
func CreateSexTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "sex", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
		{Name: "iso_iec_5218", Kind: ReferenceColumn, Target: "iso_iec_5218"},
		{Name: "hl7_administrative_gender", Kind: ReferenceColumn, Target: "hl7_administrative_gender"},
	}, []Child{})
}

// InsertSex writes a Sex. The caller must supply an ID; every reference
// must already be stored.
func InsertSex(ctx context.Context, q Querier, d Dialect, value person.Sex) error {
	if err := requireId(value.Id, "sex id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "sex", []string{"id", "name", "description", "iso_iec_5218", "hl7_administrative_gender"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("iso_iec_5218", optioner.Map(value.ISOIEC5218, func(v iso_iec_5218.ISOIEC5218) id.ID { return v.Id })), referenceOption("hl7_administrative_gender", optioner.Map(value.HL7AdministrativeGender, func(v hl7_administrative_gender.HL7AdministrativeGender) id.ID { return v.Id }))}); err != nil {
		return err
	}
	return nil
}

// UpdateSex rewrites a Sex by ID, replacing its child rows.
func UpdateSex(ctx context.Context, q Querier, d Dialect, value person.Sex) error {
	if err := requireId(value.Id, "sex id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "sex", value.Id, []string{"name", "description", "iso_iec_5218", "hl7_administrative_gender"}, []any{stringValue(value.Name), descriptionValue(value.Description), referenceOption("iso_iec_5218", optioner.Map(value.ISOIEC5218, func(v iso_iec_5218.ISOIEC5218) id.ID { return v.Id })), referenceOption("hl7_administrative_gender", optioner.Map(value.HL7AdministrativeGender, func(v hl7_administrative_gender.HL7AdministrativeGender) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertSex writes a Sex by ID, inserting it when the row is missing.
func UpsertSex(ctx context.Context, q Querier, d Dialect, value person.Sex) error {
	if err := requireId(value.Id, "sex id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "sex", []string{"id", "name", "description", "iso_iec_5218", "hl7_administrative_gender"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("iso_iec_5218", optioner.Map(value.ISOIEC5218, func(v iso_iec_5218.ISOIEC5218) id.ID { return v.Id })), referenceOption("hl7_administrative_gender", optioner.Map(value.HL7AdministrativeGender, func(v hl7_administrative_gender.HL7AdministrativeGender) id.ID { return v.Id }))}, []string{"name", "description", "iso_iec_5218", "hl7_administrative_gender"}); err != nil {
		return err
	}
	return nil
}

// SexRow is a Sex as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type SexRow struct {
	Id                        id.ID
	Name                      optioner.Option[string]
	Description               optioner.Option[description.Description]
	ISOIEC5218Id              optioner.Option[id.ID]
	HL7AdministrativeGenderId optioner.Option[id.ID]
}

// GetSex reads a Sex's own values and reference IDs by ID.
func GetSex(ctx context.Context, q Querier, d Dialect, key id.ID) (SexRow, error) {
	var nameVar sql.NullString
	var descriptionVar sql.NullString
	var iSOIEC5218Raw sql.NullString
	var hL7AdministrativeGenderRaw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "sex", key, []string{"name", "description"}, []RefColumn{{Column: "iso_iec_5218", Target: "iso_iec_5218"}, {Column: "hl7_administrative_gender", Target: "hl7_administrative_gender"}}, &nameVar, &descriptionVar, &iSOIEC5218Raw, &hL7AdministrativeGenderRaw)

	if err != nil {
		return SexRow{}, err
	}

	if !found {
		return SexRow{}, ErrNotFound
	}

	actual := SexRow{
		Id:                        key,
		Name:                      stringOption(nameVar),
		Description:               descriptionOption(descriptionVar),
		ISOIEC5218Id:              idOption(iSOIEC5218Raw),
		HL7AdministrativeGenderId: idOption(hL7AdministrativeGenderRaw),
	}

	return actual, nil
}

// DeleteSex deletes a Sex by ID. Its children cascade.
func DeleteSex(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "sex", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateEthnicityTables creates the table holding Ethnicity rows and its child tables.
func CreateEthnicityTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "ethnicity", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
		{Name: "omb_spd_15", Kind: ReferenceColumn, Target: "omb_spd_15"},
		{Name: "cdc_race_and_ethnicity", Kind: ReferenceColumn, Target: "cdc_race_and_ethnicity"},
		{Name: "ons_ethnic_group_2021", Kind: ReferenceColumn, Target: "ons_ethnic_group_2021"},
	}, []Child{})
}

// InsertEthnicity writes a Ethnicity. The caller must supply an ID; every reference
// must already be stored.
func InsertEthnicity(ctx context.Context, q Querier, d Dialect, value person.Ethnicity) error {
	if err := requireId(value.Id, "ethnicity id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "ethnicity", []string{"id", "name", "description", "omb_spd_15", "cdc_race_and_ethnicity", "ons_ethnic_group_2021"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("omb_spd_15", optioner.Map(value.OMBSPD15, func(v omb_spd_15.OMBSPD15) id.ID { return v.Id })), referenceOption("cdc_race_and_ethnicity", optioner.Map(value.CDCRaceAndEthnicity, func(v cdc_race_and_ethnicity.CDCRaceAndEthnicity) id.ID { return v.Id })), referenceOption("ons_ethnic_group_2021", optioner.Map(value.ONSEthnicGroup2021, func(v ons_ethnic_group_2021.ONSEthnicGroup2021) id.ID { return v.Id }))}); err != nil {
		return err
	}
	return nil
}

// UpdateEthnicity rewrites a Ethnicity by ID, replacing its child rows.
func UpdateEthnicity(ctx context.Context, q Querier, d Dialect, value person.Ethnicity) error {
	if err := requireId(value.Id, "ethnicity id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "ethnicity", value.Id, []string{"name", "description", "omb_spd_15", "cdc_race_and_ethnicity", "ons_ethnic_group_2021"}, []any{stringValue(value.Name), descriptionValue(value.Description), referenceOption("omb_spd_15", optioner.Map(value.OMBSPD15, func(v omb_spd_15.OMBSPD15) id.ID { return v.Id })), referenceOption("cdc_race_and_ethnicity", optioner.Map(value.CDCRaceAndEthnicity, func(v cdc_race_and_ethnicity.CDCRaceAndEthnicity) id.ID { return v.Id })), referenceOption("ons_ethnic_group_2021", optioner.Map(value.ONSEthnicGroup2021, func(v ons_ethnic_group_2021.ONSEthnicGroup2021) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertEthnicity writes a Ethnicity by ID, inserting it when the row is missing.
func UpsertEthnicity(ctx context.Context, q Querier, d Dialect, value person.Ethnicity) error {
	if err := requireId(value.Id, "ethnicity id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "ethnicity", []string{"id", "name", "description", "omb_spd_15", "cdc_race_and_ethnicity", "ons_ethnic_group_2021"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("omb_spd_15", optioner.Map(value.OMBSPD15, func(v omb_spd_15.OMBSPD15) id.ID { return v.Id })), referenceOption("cdc_race_and_ethnicity", optioner.Map(value.CDCRaceAndEthnicity, func(v cdc_race_and_ethnicity.CDCRaceAndEthnicity) id.ID { return v.Id })), referenceOption("ons_ethnic_group_2021", optioner.Map(value.ONSEthnicGroup2021, func(v ons_ethnic_group_2021.ONSEthnicGroup2021) id.ID { return v.Id }))}, []string{"name", "description", "omb_spd_15", "cdc_race_and_ethnicity", "ons_ethnic_group_2021"}); err != nil {
		return err
	}
	return nil
}

// EthnicityRow is a Ethnicity as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type EthnicityRow struct {
	Id                    id.ID
	Name                  optioner.Option[string]
	Description           optioner.Option[description.Description]
	OMBSPD15Id            optioner.Option[id.ID]
	CDCRaceAndEthnicityId optioner.Option[id.ID]
	ONSEthnicGroup2021Id  optioner.Option[id.ID]
}

// GetEthnicity reads a Ethnicity's own values and reference IDs by ID.
func GetEthnicity(ctx context.Context, q Querier, d Dialect, key id.ID) (EthnicityRow, error) {
	var nameVar sql.NullString
	var descriptionVar sql.NullString
	var oMBSPD15Raw sql.NullString
	var cDCRaceAndEthnicityRaw sql.NullString
	var oNSEthnicGroup2021Raw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "ethnicity", key, []string{"name", "description"}, []RefColumn{{Column: "omb_spd_15", Target: "omb_spd_15"}, {Column: "cdc_race_and_ethnicity", Target: "cdc_race_and_ethnicity"}, {Column: "ons_ethnic_group_2021", Target: "ons_ethnic_group_2021"}}, &nameVar, &descriptionVar, &oMBSPD15Raw, &cDCRaceAndEthnicityRaw, &oNSEthnicGroup2021Raw)

	if err != nil {
		return EthnicityRow{}, err
	}

	if !found {
		return EthnicityRow{}, ErrNotFound
	}

	actual := EthnicityRow{
		Id:                    key,
		Name:                  stringOption(nameVar),
		Description:           descriptionOption(descriptionVar),
		OMBSPD15Id:            idOption(oMBSPD15Raw),
		CDCRaceAndEthnicityId: idOption(cDCRaceAndEthnicityRaw),
		ONSEthnicGroup2021Id:  idOption(oNSEthnicGroup2021Raw),
	}

	return actual, nil
}

// DeleteEthnicity deletes a Ethnicity by ID. Its children cascade.
func DeleteEthnicity(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "ethnicity", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

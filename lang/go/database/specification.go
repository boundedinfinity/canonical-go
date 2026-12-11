package database

// Source of truth: docs/global-notes/sql.md
import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"

	cdc_race_and_ethnicity "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	country_code "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	hl7_administrative_gender "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	hl7_language "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	ieee_260_1 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_639 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	nist_handbook_44 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	omb_spd_15 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	ucum "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	ons_ethnic_group_2021 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
)

// CreateHL7AdministrativeGenderTables creates the table holding HL7AdministrativeGender rows.
func CreateHL7AdministrativeGenderTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "hl7_administrative_gender", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{})
}

// InsertHL7AdministrativeGender writes a HL7AdministrativeGender. The caller must supply an ID.
func InsertHL7AdministrativeGender(ctx context.Context, q Querier, d Dialect, value hl7_administrative_gender.HL7AdministrativeGender) error {
	if err := requireId(value.Id, "hl7_administrative_gender id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "hl7_administrative_gender", []string{"id", "code", "name", "description"}, []any{value.Id.String(), value.Code, value.Name, descriptionValue(value.Description)}); err != nil {
		return err
	}
	return nil
}

// UpdateHL7AdministrativeGender rewrites a HL7AdministrativeGender by ID.
func UpdateHL7AdministrativeGender(ctx context.Context, q Querier, d Dialect, value hl7_administrative_gender.HL7AdministrativeGender) error {
	if err := requireId(value.Id, "hl7_administrative_gender id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "hl7_administrative_gender", value.Id, []string{"code", "name", "description"}, []any{value.Code, value.Name, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertHL7AdministrativeGender writes a HL7AdministrativeGender by ID, inserting it when the row is missing.
func UpsertHL7AdministrativeGender(ctx context.Context, q Querier, d Dialect, value hl7_administrative_gender.HL7AdministrativeGender) error {
	if err := requireId(value.Id, "hl7_administrative_gender id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "hl7_administrative_gender", []string{"id", "code", "name", "description"}, []any{value.Id.String(), value.Code, value.Name, descriptionValue(value.Description)}, []string{"code", "name", "description"}); err != nil {
		return err
	}
	return nil
}

// GetHL7AdministrativeGender reads a HL7AdministrativeGender by ID.
func GetHL7AdministrativeGender(ctx context.Context, q Querier, d Dialect, key id.ID) (hl7_administrative_gender.HL7AdministrativeGender, error) {
	var codeVar string
	var nameVar string
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "hl7_administrative_gender", key, []string{"code", "name", "description"}, &codeVar, &nameVar, &descriptionVar)

	if err != nil {
		return hl7_administrative_gender.HL7AdministrativeGender{}, err
	}

	if !found {
		return hl7_administrative_gender.HL7AdministrativeGender{}, ErrNotFound
	}

	actual := hl7_administrative_gender.HL7AdministrativeGender{
		Id:          key,
		Code:        codeVar,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeleteHL7AdministrativeGender deletes a HL7AdministrativeGender by ID.
func DeleteHL7AdministrativeGender(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "hl7_administrative_gender", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateHL7LanguageTables creates the table holding HL7Language rows.
func CreateHL7LanguageTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "hl7_language", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
	}, []Child{})
}

// InsertHL7Language writes a HL7Language. The caller must supply an ID.
func InsertHL7Language(ctx context.Context, q Querier, d Dialect, value hl7_language.HL7Language) error {
	if err := requireId(value.Id, "hl7_language id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "hl7_language", []string{"id", "code", "name"}, []any{value.Id.String(), value.Code, value.Name}); err != nil {
		return err
	}
	return nil
}

// UpdateHL7Language rewrites a HL7Language by ID.
func UpdateHL7Language(ctx context.Context, q Querier, d Dialect, value hl7_language.HL7Language) error {
	if err := requireId(value.Id, "hl7_language id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "hl7_language", value.Id, []string{"code", "name"}, []any{value.Code, value.Name})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertHL7Language writes a HL7Language by ID, inserting it when the row is missing.
func UpsertHL7Language(ctx context.Context, q Querier, d Dialect, value hl7_language.HL7Language) error {
	if err := requireId(value.Id, "hl7_language id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "hl7_language", []string{"id", "code", "name"}, []any{value.Id.String(), value.Code, value.Name}, []string{"code", "name"}); err != nil {
		return err
	}
	return nil
}

// GetHL7Language reads a HL7Language by ID.
func GetHL7Language(ctx context.Context, q Querier, d Dialect, key id.ID) (hl7_language.HL7Language, error) {
	var codeVar string
	var nameVar string

	found, err := selectColumns(ctx, q, d, "hl7_language", key, []string{"code", "name"}, &codeVar, &nameVar)

	if err != nil {
		return hl7_language.HL7Language{}, err
	}

	if !found {
		return hl7_language.HL7Language{}, ErrNotFound
	}

	actual := hl7_language.HL7Language{
		Id:   key,
		Code: codeVar,
		Name: nameVar,
	}

	return actual, nil
}

// DeleteHL7Language deletes a HL7Language by ID.
func DeleteHL7Language(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "hl7_language", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateISOIEC5218Tables creates the table holding ISOIEC5218 rows.
func CreateISOIEC5218Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "iso_iec_5218", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{})
}

// InsertISOIEC5218 writes a ISOIEC5218. The caller must supply an ID.
func InsertISOIEC5218(ctx context.Context, q Querier, d Dialect, value iso_iec_5218.ISOIEC5218) error {
	if err := requireId(value.Id, "iso_iec_5218 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "iso_iec_5218", []string{"id", "code", "name", "description"}, []any{value.Id.String(), value.Code, value.Name, descriptionValue(value.Description)}); err != nil {
		return err
	}
	return nil
}

// UpdateISOIEC5218 rewrites a ISOIEC5218 by ID.
func UpdateISOIEC5218(ctx context.Context, q Querier, d Dialect, value iso_iec_5218.ISOIEC5218) error {
	if err := requireId(value.Id, "iso_iec_5218 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "iso_iec_5218", value.Id, []string{"code", "name", "description"}, []any{value.Code, value.Name, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertISOIEC5218 writes a ISOIEC5218 by ID, inserting it when the row is missing.
func UpsertISOIEC5218(ctx context.Context, q Querier, d Dialect, value iso_iec_5218.ISOIEC5218) error {
	if err := requireId(value.Id, "iso_iec_5218 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "iso_iec_5218", []string{"id", "code", "name", "description"}, []any{value.Id.String(), value.Code, value.Name, descriptionValue(value.Description)}, []string{"code", "name", "description"}); err != nil {
		return err
	}
	return nil
}

// GetISOIEC5218 reads a ISOIEC5218 by ID.
func GetISOIEC5218(ctx context.Context, q Querier, d Dialect, key id.ID) (iso_iec_5218.ISOIEC5218, error) {
	var codeVar string
	var nameVar string
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "iso_iec_5218", key, []string{"code", "name", "description"}, &codeVar, &nameVar, &descriptionVar)

	if err != nil {
		return iso_iec_5218.ISOIEC5218{}, err
	}

	if !found {
		return iso_iec_5218.ISOIEC5218{}, ErrNotFound
	}

	actual := iso_iec_5218.ISOIEC5218{
		Id:          key,
		Code:        codeVar,
		Name:        nameVar,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeleteISOIEC5218 deletes a ISOIEC5218 by ID.
func DeleteISOIEC5218(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "iso_iec_5218", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateISO639Tables creates the table holding ISO639 rows.
func CreateISO639Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "iso_639", []Column{
		{Name: "set_3_code", Kind: TextColumn, NotNull: true},
		{Name: "set_2_bibliographic_code", Kind: TextColumn},
		{Name: "set_2_terminology_code", Kind: TextColumn},
		{Name: "set_1_code", Kind: TextColumn},
		{Name: "scope", Kind: TextColumn, NotNull: true},
		{Name: "type", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
	}, []Child{})
}

// InsertISO639 writes a ISO639. The caller must supply an ID.
func InsertISO639(ctx context.Context, q Querier, d Dialect, value iso_639.ISO639) error {
	if err := requireId(value.Id, "iso_639 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "iso_639", []string{"id", "set_3_code", "set_2_bibliographic_code", "set_2_terminology_code", "set_1_code", "scope", "type", "name"}, []any{value.Id.String(), value.Set3Code, stringValue(value.Set2BibliographicCode), stringValue(value.Set2TerminologyCode), stringValue(value.Set1Code), value.Scope, value.Type, value.Name}); err != nil {
		return err
	}
	return nil
}

// UpdateISO639 rewrites a ISO639 by ID.
func UpdateISO639(ctx context.Context, q Querier, d Dialect, value iso_639.ISO639) error {
	if err := requireId(value.Id, "iso_639 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "iso_639", value.Id, []string{"set_3_code", "set_2_bibliographic_code", "set_2_terminology_code", "set_1_code", "scope", "type", "name"}, []any{value.Set3Code, stringValue(value.Set2BibliographicCode), stringValue(value.Set2TerminologyCode), stringValue(value.Set1Code), value.Scope, value.Type, value.Name})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertISO639 writes a ISO639 by ID, inserting it when the row is missing.
func UpsertISO639(ctx context.Context, q Querier, d Dialect, value iso_639.ISO639) error {
	if err := requireId(value.Id, "iso_639 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "iso_639", []string{"id", "set_3_code", "set_2_bibliographic_code", "set_2_terminology_code", "set_1_code", "scope", "type", "name"}, []any{value.Id.String(), value.Set3Code, stringValue(value.Set2BibliographicCode), stringValue(value.Set2TerminologyCode), stringValue(value.Set1Code), value.Scope, value.Type, value.Name}, []string{"set_3_code", "set_2_bibliographic_code", "set_2_terminology_code", "set_1_code", "scope", "type", "name"}); err != nil {
		return err
	}
	return nil
}

// GetISO639 reads a ISO639 by ID.
func GetISO639(ctx context.Context, q Querier, d Dialect, key id.ID) (iso_639.ISO639, error) {
	var set3CodeVar string
	var set2BibliographicCodeVar sql.NullString
	var set2TerminologyCodeVar sql.NullString
	var set1CodeVar sql.NullString
	var scopeVar string
	var typeVar string
	var nameVar string

	found, err := selectColumns(ctx, q, d, "iso_639", key, []string{"set_3_code", "set_2_bibliographic_code", "set_2_terminology_code", "set_1_code", "scope", "type", "name"}, &set3CodeVar, &set2BibliographicCodeVar, &set2TerminologyCodeVar, &set1CodeVar, &scopeVar, &typeVar, &nameVar)

	if err != nil {
		return iso_639.ISO639{}, err
	}

	if !found {
		return iso_639.ISO639{}, ErrNotFound
	}

	actual := iso_639.ISO639{
		Id:                    key,
		Set3Code:              set3CodeVar,
		Set2BibliographicCode: stringOption(set2BibliographicCodeVar),
		Set2TerminologyCode:   stringOption(set2TerminologyCodeVar),
		Set1Code:              stringOption(set1CodeVar),
		Scope:                 scopeVar,
		Type:                  typeVar,
		Name:                  nameVar,
	}

	return actual, nil
}

// DeleteISO639 deletes a ISO639 by ID.
func DeleteISO639(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "iso_639", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateISO3166Tables creates the table holding ISO3166 rows.
func CreateISO3166Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "iso_3166", []Column{
		{Name: "alpha_2_code", Kind: TextColumn, NotNull: true},
		{Name: "alpha_3_code", Kind: TextColumn, NotNull: true},
		{Name: "numeric_code", Kind: TextColumn, NotNull: true},
		{Name: "short_name", Kind: TextColumn, NotNull: true},
		{Name: "full_name", Kind: TextColumn},
		{Name: "independent", Kind: BoolColumn, NotNull: true},
	}, []Child{})
}

// InsertISO3166 writes a ISO3166. The caller must supply an ID.
func InsertISO3166(ctx context.Context, q Querier, d Dialect, value iso_3166.ISO3166) error {
	if err := requireId(value.Id, "iso_3166 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "iso_3166", []string{"id", "alpha_2_code", "alpha_3_code", "numeric_code", "short_name", "full_name", "independent"}, []any{value.Id.String(), value.Alpha2Code, value.Alpha3Code, value.NumericCode, value.ShortName, stringValue(value.FullName), value.Independent}); err != nil {
		return err
	}
	return nil
}

// UpdateISO3166 rewrites a ISO3166 by ID.
func UpdateISO3166(ctx context.Context, q Querier, d Dialect, value iso_3166.ISO3166) error {
	if err := requireId(value.Id, "iso_3166 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "iso_3166", value.Id, []string{"alpha_2_code", "alpha_3_code", "numeric_code", "short_name", "full_name", "independent"}, []any{value.Alpha2Code, value.Alpha3Code, value.NumericCode, value.ShortName, stringValue(value.FullName), value.Independent})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertISO3166 writes a ISO3166 by ID, inserting it when the row is missing.
func UpsertISO3166(ctx context.Context, q Querier, d Dialect, value iso_3166.ISO3166) error {
	if err := requireId(value.Id, "iso_3166 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "iso_3166", []string{"id", "alpha_2_code", "alpha_3_code", "numeric_code", "short_name", "full_name", "independent"}, []any{value.Id.String(), value.Alpha2Code, value.Alpha3Code, value.NumericCode, value.ShortName, stringValue(value.FullName), value.Independent}, []string{"alpha_2_code", "alpha_3_code", "numeric_code", "short_name", "full_name", "independent"}); err != nil {
		return err
	}
	return nil
}

// GetISO3166 reads a ISO3166 by ID.
func GetISO3166(ctx context.Context, q Querier, d Dialect, key id.ID) (iso_3166.ISO3166, error) {
	var alpha2CodeVar string
	var alpha3CodeVar string
	var numericCodeVar string
	var shortNameVar string
	var fullNameVar sql.NullString
	var independentVar bool

	found, err := selectColumns(ctx, q, d, "iso_3166", key, []string{"alpha_2_code", "alpha_3_code", "numeric_code", "short_name", "full_name", "independent"}, &alpha2CodeVar, &alpha3CodeVar, &numericCodeVar, &shortNameVar, &fullNameVar, &independentVar)

	if err != nil {
		return iso_3166.ISO3166{}, err
	}

	if !found {
		return iso_3166.ISO3166{}, ErrNotFound
	}

	actual := iso_3166.ISO3166{
		Id:          key,
		Alpha2Code:  alpha2CodeVar,
		Alpha3Code:  alpha3CodeVar,
		NumericCode: numericCodeVar,
		ShortName:   shortNameVar,
		FullName:    stringOption(fullNameVar),
		Independent: independentVar,
	}

	return actual, nil
}

// DeleteISO3166 deletes a ISO3166 by ID.
func DeleteISO3166(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "iso_3166", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateOMBSPD15Tables creates the table holding OMBSPD15 rows.
func CreateOMBSPD15Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "omb_spd_15", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "definition", Kind: LongTextColumn},
	}, []Child{})
}

// InsertOMBSPD15 writes a OMBSPD15. The caller must supply an ID.
func InsertOMBSPD15(ctx context.Context, q Querier, d Dialect, value omb_spd_15.OMBSPD15) error {
	if err := requireId(value.Id, "omb_spd_15 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "omb_spd_15", []string{"id", "name", "definition"}, []any{value.Id.String(), value.Name, value.Definition}); err != nil {
		return err
	}
	return nil
}

// UpdateOMBSPD15 rewrites a OMBSPD15 by ID.
func UpdateOMBSPD15(ctx context.Context, q Querier, d Dialect, value omb_spd_15.OMBSPD15) error {
	if err := requireId(value.Id, "omb_spd_15 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "omb_spd_15", value.Id, []string{"name", "definition"}, []any{value.Name, value.Definition})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertOMBSPD15 writes a OMBSPD15 by ID, inserting it when the row is missing.
func UpsertOMBSPD15(ctx context.Context, q Querier, d Dialect, value omb_spd_15.OMBSPD15) error {
	if err := requireId(value.Id, "omb_spd_15 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "omb_spd_15", []string{"id", "name", "definition"}, []any{value.Id.String(), value.Name, value.Definition}, []string{"name", "definition"}); err != nil {
		return err
	}
	return nil
}

// GetOMBSPD15 reads a OMBSPD15 by ID.
func GetOMBSPD15(ctx context.Context, q Querier, d Dialect, key id.ID) (omb_spd_15.OMBSPD15, error) {
	var nameVar string
	var definitionVar string

	found, err := selectColumns(ctx, q, d, "omb_spd_15", key, []string{"name", "definition"}, &nameVar, &definitionVar)

	if err != nil {
		return omb_spd_15.OMBSPD15{}, err
	}

	if !found {
		return omb_spd_15.OMBSPD15{}, ErrNotFound
	}

	actual := omb_spd_15.OMBSPD15{
		Id:         key,
		Name:       nameVar,
		Definition: definitionVar,
	}

	return actual, nil
}

// DeleteOMBSPD15 deletes a OMBSPD15 by ID.
func DeleteOMBSPD15(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "omb_spd_15", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateCDCRaceAndEthnicityTables creates the table holding CDCRaceAndEthnicity rows.
func CreateCDCRaceAndEthnicityTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "cdc_race_and_ethnicity", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "parent_code", Kind: TextColumn},
	}, []Child{})
}

// InsertCDCRaceAndEthnicity writes a CDCRaceAndEthnicity. The caller must supply an ID.
func InsertCDCRaceAndEthnicity(ctx context.Context, q Querier, d Dialect, value cdc_race_and_ethnicity.CDCRaceAndEthnicity) error {
	if err := requireId(value.Id, "cdc_race_and_ethnicity id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "cdc_race_and_ethnicity", []string{"id", "code", "name", "parent_code"}, []any{value.Id.String(), value.Code, value.Name, stringValue(value.ParentCode)}); err != nil {
		return err
	}
	return nil
}

// UpdateCDCRaceAndEthnicity rewrites a CDCRaceAndEthnicity by ID.
func UpdateCDCRaceAndEthnicity(ctx context.Context, q Querier, d Dialect, value cdc_race_and_ethnicity.CDCRaceAndEthnicity) error {
	if err := requireId(value.Id, "cdc_race_and_ethnicity id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "cdc_race_and_ethnicity", value.Id, []string{"code", "name", "parent_code"}, []any{value.Code, value.Name, stringValue(value.ParentCode)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertCDCRaceAndEthnicity writes a CDCRaceAndEthnicity by ID, inserting it when the row is missing.
func UpsertCDCRaceAndEthnicity(ctx context.Context, q Querier, d Dialect, value cdc_race_and_ethnicity.CDCRaceAndEthnicity) error {
	if err := requireId(value.Id, "cdc_race_and_ethnicity id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "cdc_race_and_ethnicity", []string{"id", "code", "name", "parent_code"}, []any{value.Id.String(), value.Code, value.Name, stringValue(value.ParentCode)}, []string{"code", "name", "parent_code"}); err != nil {
		return err
	}
	return nil
}

// GetCDCRaceAndEthnicity reads a CDCRaceAndEthnicity by ID.
func GetCDCRaceAndEthnicity(ctx context.Context, q Querier, d Dialect, key id.ID) (cdc_race_and_ethnicity.CDCRaceAndEthnicity, error) {
	var codeVar string
	var nameVar string
	var parentCodeVar sql.NullString

	found, err := selectColumns(ctx, q, d, "cdc_race_and_ethnicity", key, []string{"code", "name", "parent_code"}, &codeVar, &nameVar, &parentCodeVar)

	if err != nil {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, err
	}

	if !found {
		return cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, ErrNotFound
	}

	actual := cdc_race_and_ethnicity.CDCRaceAndEthnicity{
		Id:         key,
		Code:       codeVar,
		Name:       nameVar,
		ParentCode: stringOption(parentCodeVar),
	}

	return actual, nil
}

// DeleteCDCRaceAndEthnicity deletes a CDCRaceAndEthnicity by ID.
func DeleteCDCRaceAndEthnicity(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "cdc_race_and_ethnicity", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateONSEthnicGroup2021Tables creates the table holding ONSEthnicGroup2021 rows.
func CreateONSEthnicGroup2021Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "ons_ethnic_group_2021", []Column{
		{Name: "code", Kind: IntegerColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "group_code", Kind: IntegerColumn, NotNull: true},
		{Name: "group_name", Kind: TextColumn, NotNull: true},
	}, []Child{})
}

// InsertONSEthnicGroup2021 writes a ONSEthnicGroup2021. The caller must supply an ID.
func InsertONSEthnicGroup2021(ctx context.Context, q Querier, d Dialect, value ons_ethnic_group_2021.ONSEthnicGroup2021) error {
	if err := requireId(value.Id, "ons_ethnic_group_2021 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "ons_ethnic_group_2021", []string{"id", "code", "name", "group_code", "group_name"}, []any{value.Id.String(), int64(value.Code), value.Name, int64(value.GroupCode), value.GroupName}); err != nil {
		return err
	}
	return nil
}

// UpdateONSEthnicGroup2021 rewrites a ONSEthnicGroup2021 by ID.
func UpdateONSEthnicGroup2021(ctx context.Context, q Querier, d Dialect, value ons_ethnic_group_2021.ONSEthnicGroup2021) error {
	if err := requireId(value.Id, "ons_ethnic_group_2021 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "ons_ethnic_group_2021", value.Id, []string{"code", "name", "group_code", "group_name"}, []any{int64(value.Code), value.Name, int64(value.GroupCode), value.GroupName})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertONSEthnicGroup2021 writes a ONSEthnicGroup2021 by ID, inserting it when the row is missing.
func UpsertONSEthnicGroup2021(ctx context.Context, q Querier, d Dialect, value ons_ethnic_group_2021.ONSEthnicGroup2021) error {
	if err := requireId(value.Id, "ons_ethnic_group_2021 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "ons_ethnic_group_2021", []string{"id", "code", "name", "group_code", "group_name"}, []any{value.Id.String(), int64(value.Code), value.Name, int64(value.GroupCode), value.GroupName}, []string{"code", "name", "group_code", "group_name"}); err != nil {
		return err
	}
	return nil
}

// GetONSEthnicGroup2021 reads a ONSEthnicGroup2021 by ID.
func GetONSEthnicGroup2021(ctx context.Context, q Querier, d Dialect, key id.ID) (ons_ethnic_group_2021.ONSEthnicGroup2021, error) {
	var codeVar int64
	var nameVar string
	var groupCodeVar int64
	var groupNameVar string

	found, err := selectColumns(ctx, q, d, "ons_ethnic_group_2021", key, []string{"code", "name", "group_code", "group_name"}, &codeVar, &nameVar, &groupCodeVar, &groupNameVar)

	if err != nil {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, err
	}

	if !found {
		return ons_ethnic_group_2021.ONSEthnicGroup2021{}, ErrNotFound
	}

	actual := ons_ethnic_group_2021.ONSEthnicGroup2021{
		Id:        key,
		Code:      int(codeVar),
		Name:      nameVar,
		GroupCode: int(groupCodeVar),
		GroupName: groupNameVar,
	}

	return actual, nil
}

// DeleteONSEthnicGroup2021 deletes a ONSEthnicGroup2021 by ID.
func DeleteONSEthnicGroup2021(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "ons_ethnic_group_2021", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateCountryCodeTables creates the table holding CountryCode rows.
func CreateCountryCodeTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "country_code", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
	}, []Child{})
}

// InsertCountryCode writes a CountryCode. The caller must supply an ID.
func InsertCountryCode(ctx context.Context, q Querier, d Dialect, value country_code.CountryCode) error {
	if err := requireId(value.Id, "country_code id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "country_code", []string{"id", "code", "name"}, []any{value.Id.String(), value.Code, value.Name}); err != nil {
		return err
	}
	return nil
}

// UpdateCountryCode rewrites a CountryCode by ID.
func UpdateCountryCode(ctx context.Context, q Querier, d Dialect, value country_code.CountryCode) error {
	if err := requireId(value.Id, "country_code id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "country_code", value.Id, []string{"code", "name"}, []any{value.Code, value.Name})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertCountryCode writes a CountryCode by ID, inserting it when the row is missing.
func UpsertCountryCode(ctx context.Context, q Querier, d Dialect, value country_code.CountryCode) error {
	if err := requireId(value.Id, "country_code id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "country_code", []string{"id", "code", "name"}, []any{value.Id.String(), value.Code, value.Name}, []string{"code", "name"}); err != nil {
		return err
	}
	return nil
}

// GetCountryCode reads a CountryCode by ID.
func GetCountryCode(ctx context.Context, q Querier, d Dialect, key id.ID) (country_code.CountryCode, error) {
	var codeVar string
	var nameVar string

	found, err := selectColumns(ctx, q, d, "country_code", key, []string{"code", "name"}, &codeVar, &nameVar)

	if err != nil {
		return country_code.CountryCode{}, err
	}

	if !found {
		return country_code.CountryCode{}, ErrNotFound
	}

	actual := country_code.CountryCode{
		Id:   key,
		Code: codeVar,
		Name: nameVar,
	}

	return actual, nil
}

// DeleteCountryCode deletes a CountryCode by ID.
func DeleteCountryCode(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "country_code", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateNISTHandbook44Tables creates the table holding NISTHandbook44 rows.
func CreateNISTHandbook44Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "nist_handbook_44", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "quantity", Kind: TextColumn, NotNull: true},
		{Name: "system", Kind: TextColumn, NotNull: true},
		{Name: "si_value", Kind: FloatColumn},
		{Name: "si_ratio", Kind: TextColumn},
	}, []Child{
		{Name: "aliases", Kind: ChildStrings},
		{Name: "abbreviations", Kind: ChildStrings},
	})
}

// InsertNISTHandbook44 writes a NISTHandbook44. The caller must supply an ID.
func InsertNISTHandbook44(ctx context.Context, q Querier, d Dialect, value nist_handbook_44.NISTHandbook44) error {
	if err := requireId(value.Id, "nist_handbook_44 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "nist_handbook_44", []string{"id", "name", "quantity", "system", "si_value", "si_ratio"}, []any{value.Id.String(), value.Name, value.Quantity, value.System, floatValue(value.SIValue), stringValue(value.SIRatio)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "nist_handbook_44", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "nist_handbook_44__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "nist_handbook_44__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// UpdateNISTHandbook44 rewrites a NISTHandbook44 by ID.
func UpdateNISTHandbook44(ctx context.Context, q Querier, d Dialect, value nist_handbook_44.NISTHandbook44) error {
	if err := requireId(value.Id, "nist_handbook_44 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "nist_handbook_44", value.Id, []string{"name", "quantity", "system", "si_value", "si_ratio"}, []any{value.Name, value.Quantity, value.System, floatValue(value.SIValue), stringValue(value.SIRatio)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "nist_handbook_44", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "nist_handbook_44__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "nist_handbook_44__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// UpsertNISTHandbook44 writes a NISTHandbook44 by ID, inserting it when the row is missing.
func UpsertNISTHandbook44(ctx context.Context, q Querier, d Dialect, value nist_handbook_44.NISTHandbook44) error {
	if err := requireId(value.Id, "nist_handbook_44 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "nist_handbook_44", []string{"id", "name", "quantity", "system", "si_value", "si_ratio"}, []any{value.Id.String(), value.Name, value.Quantity, value.System, floatValue(value.SIValue), stringValue(value.SIRatio)}, []string{"name", "quantity", "system", "si_value", "si_ratio"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "nist_handbook_44", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "nist_handbook_44__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "nist_handbook_44__abbreviations", rowid, value.Abbreviations); err != nil {
		return err
	}

	return nil
}

// GetNISTHandbook44 reads a NISTHandbook44 by ID.
func GetNISTHandbook44(ctx context.Context, q Querier, d Dialect, key id.ID) (nist_handbook_44.NISTHandbook44, error) {
	var nameVar string
	var quantityVar string
	var systemVar string
	var sIValueVar sql.NullFloat64
	var sIRatioVar sql.NullString

	found, err := selectColumns(ctx, q, d, "nist_handbook_44", key, []string{"name", "quantity", "system", "si_value", "si_ratio"}, &nameVar, &quantityVar, &systemVar, &sIValueVar, &sIRatioVar)

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	if !found {
		return nist_handbook_44.NISTHandbook44{}, ErrNotFound
	}

	actual := nist_handbook_44.NISTHandbook44{
		Id:       key,
		Name:     nameVar,
		Quantity: quantityVar,
		System:   systemVar,
		SIValue:  floatOption(sIValueVar),
		SIRatio:  stringOption(sIRatioVar),
	}

	quotedAliases, err := d.Quote("nist_handbook_44__aliases")

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	aliases, err := childStrings(ctx, q, d, quotedAliases, "nist_handbook_44", key)

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	actual.Aliases = aliases

	quotedAbbreviations, err := d.Quote("nist_handbook_44__abbreviations")

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	abbreviations, err := childStrings(ctx, q, d, quotedAbbreviations, "nist_handbook_44", key)

	if err != nil {
		return nist_handbook_44.NISTHandbook44{}, err
	}

	actual.Abbreviations = abbreviations

	return actual, nil
}

// DeleteNISTHandbook44 deletes a NISTHandbook44 by ID.
func DeleteNISTHandbook44(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "nist_handbook_44", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateUCUMTables creates the table holding UCUM rows.
func CreateUCUMTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "ucum", []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "case_insensitive_code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "quantity", Kind: TextColumn, NotNull: true},
		{Name: "class", Kind: TextColumn, NotNull: true},
		{Name: "metric", Kind: BoolColumn, NotNull: true},
		{Name: "si_value", Kind: FloatColumn},
		{Name: "si_ratio", Kind: TextColumn},
		{Name: "pi_multiple", Kind: BoolColumn},
		{Name: "print_symbol", Kind: TextColumn},
	}, []Child{
		{Name: "aliases", Kind: ChildStrings},
	})
}

// InsertUCUM writes a UCUM. The caller must supply an ID.
func InsertUCUM(ctx context.Context, q Querier, d Dialect, value ucum.UCUM) error {
	if err := requireId(value.Id, "ucum id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "ucum", []string{"id", "code", "case_insensitive_code", "name", "quantity", "class", "metric", "si_value", "si_ratio", "pi_multiple", "print_symbol"}, []any{value.Id.String(), value.Code, value.CaseInsensitiveCode, value.Name, value.Quantity, value.Class, value.Metric, floatValue(value.SIValue), stringValue(value.SIRatio), boolValue(value.PiMultiple), stringValue(value.PrintSymbol)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "ucum", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "ucum__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpdateUCUM rewrites a UCUM by ID.
func UpdateUCUM(ctx context.Context, q Querier, d Dialect, value ucum.UCUM) error {
	if err := requireId(value.Id, "ucum id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "ucum", value.Id, []string{"code", "case_insensitive_code", "name", "quantity", "class", "metric", "si_value", "si_ratio", "pi_multiple", "print_symbol"}, []any{value.Code, value.CaseInsensitiveCode, value.Name, value.Quantity, value.Class, value.Metric, floatValue(value.SIValue), stringValue(value.SIRatio), boolValue(value.PiMultiple), stringValue(value.PrintSymbol)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "ucum", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "ucum__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpsertUCUM writes a UCUM by ID, inserting it when the row is missing.
func UpsertUCUM(ctx context.Context, q Querier, d Dialect, value ucum.UCUM) error {
	if err := requireId(value.Id, "ucum id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "ucum", []string{"id", "code", "case_insensitive_code", "name", "quantity", "class", "metric", "si_value", "si_ratio", "pi_multiple", "print_symbol"}, []any{value.Id.String(), value.Code, value.CaseInsensitiveCode, value.Name, value.Quantity, value.Class, value.Metric, floatValue(value.SIValue), stringValue(value.SIRatio), boolValue(value.PiMultiple), stringValue(value.PrintSymbol)}, []string{"code", "case_insensitive_code", "name", "quantity", "class", "metric", "si_value", "si_ratio", "pi_multiple", "print_symbol"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "ucum", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "ucum__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// GetUCUM reads a UCUM by ID.
func GetUCUM(ctx context.Context, q Querier, d Dialect, key id.ID) (ucum.UCUM, error) {
	var codeVar string
	var caseInsensitiveCodeVar string
	var nameVar string
	var quantityVar string
	var classVar string
	var metricVar bool
	var sIValueVar sql.NullFloat64
	var sIRatioVar sql.NullString
	var piMultipleVar sql.NullBool
	var printSymbolVar sql.NullString

	found, err := selectColumns(ctx, q, d, "ucum", key, []string{"code", "case_insensitive_code", "name", "quantity", "class", "metric", "si_value", "si_ratio", "pi_multiple", "print_symbol"}, &codeVar, &caseInsensitiveCodeVar, &nameVar, &quantityVar, &classVar, &metricVar, &sIValueVar, &sIRatioVar, &piMultipleVar, &printSymbolVar)

	if err != nil {
		return ucum.UCUM{}, err
	}

	if !found {
		return ucum.UCUM{}, ErrNotFound
	}

	actual := ucum.UCUM{
		Id:                  key,
		Code:                codeVar,
		CaseInsensitiveCode: caseInsensitiveCodeVar,
		Name:                nameVar,
		Quantity:            quantityVar,
		Class:               classVar,
		Metric:              metricVar,
		SIValue:             floatOption(sIValueVar),
		SIRatio:             stringOption(sIRatioVar),
		PiMultiple:          boolOption(piMultipleVar),
		PrintSymbol:         stringOption(printSymbolVar),
	}

	quotedAliases, err := d.Quote("ucum__aliases")

	if err != nil {
		return ucum.UCUM{}, err
	}

	aliases, err := childStrings(ctx, q, d, quotedAliases, "ucum", key)

	if err != nil {
		return ucum.UCUM{}, err
	}

	actual.Aliases = aliases

	return actual, nil
}

// DeleteUCUM deletes a UCUM by ID.
func DeleteUCUM(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "ucum", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateUKWeightsAndMeasuresAct1985Tables creates the table holding UKWeightsAndMeasuresAct1985 rows.
func CreateUKWeightsAndMeasuresAct1985Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "uk_weights_and_measures_act_1985", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "definition", Kind: LongTextColumn},
		{Name: "quantity", Kind: TextColumn, NotNull: true},
		{Name: "part", Kind: TextColumn, NotNull: true},
		{Name: "si_value", Kind: FloatColumn},
		{Name: "si_ratio", Kind: TextColumn},
	}, []Child{
		{Name: "aliases", Kind: ChildStrings},
	})
}

// InsertUKWeightsAndMeasuresAct1985 writes a UKWeightsAndMeasuresAct1985. The caller must supply an ID.
func InsertUKWeightsAndMeasuresAct1985(ctx context.Context, q Querier, d Dialect, value uk.UKWeightsAndMeasuresAct1985) error {
	if err := requireId(value.Id, "uk_weights_and_measures_act_1985 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "uk_weights_and_measures_act_1985", []string{"id", "name", "definition", "quantity", "part", "si_value", "si_ratio"}, []any{value.Id.String(), value.Name, value.Definition, value.Quantity, value.Part, floatValue(value.SIValue), stringValue(value.SIRatio)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "uk_weights_and_measures_act_1985", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "uk_weights_and_measures_act_1985__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpdateUKWeightsAndMeasuresAct1985 rewrites a UKWeightsAndMeasuresAct1985 by ID.
func UpdateUKWeightsAndMeasuresAct1985(ctx context.Context, q Querier, d Dialect, value uk.UKWeightsAndMeasuresAct1985) error {
	if err := requireId(value.Id, "uk_weights_and_measures_act_1985 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "uk_weights_and_measures_act_1985", value.Id, []string{"name", "definition", "quantity", "part", "si_value", "si_ratio"}, []any{value.Name, value.Definition, value.Quantity, value.Part, floatValue(value.SIValue), stringValue(value.SIRatio)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "uk_weights_and_measures_act_1985", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "uk_weights_and_measures_act_1985__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// UpsertUKWeightsAndMeasuresAct1985 writes a UKWeightsAndMeasuresAct1985 by ID, inserting it when the row is missing.
func UpsertUKWeightsAndMeasuresAct1985(ctx context.Context, q Querier, d Dialect, value uk.UKWeightsAndMeasuresAct1985) error {
	if err := requireId(value.Id, "uk_weights_and_measures_act_1985 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "uk_weights_and_measures_act_1985", []string{"id", "name", "definition", "quantity", "part", "si_value", "si_ratio"}, []any{value.Id.String(), value.Name, value.Definition, value.Quantity, value.Part, floatValue(value.SIValue), stringValue(value.SIRatio)}, []string{"name", "definition", "quantity", "part", "si_value", "si_ratio"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "uk_weights_and_measures_act_1985", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "uk_weights_and_measures_act_1985__aliases", rowid, value.Aliases); err != nil {
		return err
	}

	return nil
}

// GetUKWeightsAndMeasuresAct1985 reads a UKWeightsAndMeasuresAct1985 by ID.
func GetUKWeightsAndMeasuresAct1985(ctx context.Context, q Querier, d Dialect, key id.ID) (uk.UKWeightsAndMeasuresAct1985, error) {
	var nameVar string
	var definitionVar string
	var quantityVar string
	var partVar string
	var sIValueVar sql.NullFloat64
	var sIRatioVar sql.NullString

	found, err := selectColumns(ctx, q, d, "uk_weights_and_measures_act_1985", key, []string{"name", "definition", "quantity", "part", "si_value", "si_ratio"}, &nameVar, &definitionVar, &quantityVar, &partVar, &sIValueVar, &sIRatioVar)

	if err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	if !found {
		return uk.UKWeightsAndMeasuresAct1985{}, ErrNotFound
	}

	actual := uk.UKWeightsAndMeasuresAct1985{
		Id:         key,
		Name:       nameVar,
		Definition: definitionVar,
		Quantity:   quantityVar,
		Part:       partVar,
		SIValue:    floatOption(sIValueVar),
		SIRatio:    stringOption(sIRatioVar),
	}

	quotedAliases, err := d.Quote("uk_weights_and_measures_act_1985__aliases")

	if err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	aliases, err := childStrings(ctx, q, d, quotedAliases, "uk_weights_and_measures_act_1985", key)

	if err != nil {
		return uk.UKWeightsAndMeasuresAct1985{}, err
	}

	actual.Aliases = aliases

	return actual, nil
}

// DeleteUKWeightsAndMeasuresAct1985 deletes a UKWeightsAndMeasuresAct1985 by ID.
func DeleteUKWeightsAndMeasuresAct1985(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "uk_weights_and_measures_act_1985", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateIEEE2601Tables creates the table holding IEEE2601 rows.
func CreateIEEE2601Tables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "ieee_260_1", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "symbol", Kind: TextColumn, NotNull: true},
		{Name: "quantity", Kind: TextColumn, NotNull: true},
	}, []Child{})
}

// InsertIEEE2601 writes a IEEE2601. The caller must supply an ID.
func InsertIEEE2601(ctx context.Context, q Querier, d Dialect, value ieee_260_1.IEEE2601) error {
	if err := requireId(value.Id, "ieee_260_1 id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "ieee_260_1", []string{"id", "name", "symbol", "quantity"}, []any{value.Id.String(), value.Name, value.Symbol, value.Quantity}); err != nil {
		return err
	}
	return nil
}

// UpdateIEEE2601 rewrites a IEEE2601 by ID.
func UpdateIEEE2601(ctx context.Context, q Querier, d Dialect, value ieee_260_1.IEEE2601) error {
	if err := requireId(value.Id, "ieee_260_1 id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "ieee_260_1", value.Id, []string{"name", "symbol", "quantity"}, []any{value.Name, value.Symbol, value.Quantity})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertIEEE2601 writes a IEEE2601 by ID, inserting it when the row is missing.
func UpsertIEEE2601(ctx context.Context, q Querier, d Dialect, value ieee_260_1.IEEE2601) error {
	if err := requireId(value.Id, "ieee_260_1 id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "ieee_260_1", []string{"id", "name", "symbol", "quantity"}, []any{value.Id.String(), value.Name, value.Symbol, value.Quantity}, []string{"name", "symbol", "quantity"}); err != nil {
		return err
	}
	return nil
}

// GetIEEE2601 reads a IEEE2601 by ID.
func GetIEEE2601(ctx context.Context, q Querier, d Dialect, key id.ID) (ieee_260_1.IEEE2601, error) {
	var nameVar string
	var symbolVar string
	var quantityVar string

	found, err := selectColumns(ctx, q, d, "ieee_260_1", key, []string{"name", "symbol", "quantity"}, &nameVar, &symbolVar, &quantityVar)

	if err != nil {
		return ieee_260_1.IEEE2601{}, err
	}

	if !found {
		return ieee_260_1.IEEE2601{}, ErrNotFound
	}

	actual := ieee_260_1.IEEE2601{
		Id:       key,
		Name:     nameVar,
		Symbol:   symbolVar,
		Quantity: quantityVar,
	}

	return actual, nil
}

// DeleteIEEE2601 deletes a IEEE2601 by ID.
func DeleteIEEE2601(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "ieee_260_1", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

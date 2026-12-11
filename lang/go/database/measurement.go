package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
)

// CreateLengthUnitTables creates the table holding LengthUnit rows and its child tables.
func CreateLengthUnitTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "length_unit", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
		{Name: "ieee_260_1", Kind: ReferenceColumn, Target: "ieee_260_1"},
		{Name: "nist_handbook_44", Kind: ReferenceColumn, Target: "nist_handbook_44"},
		{Name: "uk_weights_and_measures_act_1985", Kind: ReferenceColumn, Target: "uk_weights_and_measures_act_1985"},
		{Name: "ucum", Kind: ReferenceColumn, Target: "ucum"},
	}, []Child{})
}

// InsertLengthUnit writes a LengthUnit. The caller must supply an ID; every reference
// must already be stored.
func InsertLengthUnit(ctx context.Context, q Querier, d Dialect, value length.LengthUnit) error {
	if err := requireId(value.Id, "length_unit id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "length_unit", []string{"id", "name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("ieee_260_1", optioner.Map(value.IEEE, func(v ieee_260_1.IEEE2601) id.ID { return v.Id })), referenceOption("nist_handbook_44", optioner.Map(value.NIST, func(v nist_handbook_44.NISTHandbook44) id.ID { return v.Id })), referenceOption("uk_weights_and_measures_act_1985", optioner.Map(value.UKWeightsAndMeasuresAct, func(v uk.UKWeightsAndMeasuresAct1985) id.ID { return v.Id })), referenceOption("ucum", optioner.Map(value.UCUM, func(v ucum.UCUM) id.ID { return v.Id }))}); err != nil {
		return err
	}
	return nil
}

// UpdateLengthUnit rewrites a LengthUnit by ID, replacing its child rows.
func UpdateLengthUnit(ctx context.Context, q Querier, d Dialect, value length.LengthUnit) error {
	if err := requireId(value.Id, "length_unit id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "length_unit", value.Id, []string{"name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}, []any{stringValue(value.Name), descriptionValue(value.Description), referenceOption("ieee_260_1", optioner.Map(value.IEEE, func(v ieee_260_1.IEEE2601) id.ID { return v.Id })), referenceOption("nist_handbook_44", optioner.Map(value.NIST, func(v nist_handbook_44.NISTHandbook44) id.ID { return v.Id })), referenceOption("uk_weights_and_measures_act_1985", optioner.Map(value.UKWeightsAndMeasuresAct, func(v uk.UKWeightsAndMeasuresAct1985) id.ID { return v.Id })), referenceOption("ucum", optioner.Map(value.UCUM, func(v ucum.UCUM) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertLengthUnit writes a LengthUnit by ID, inserting it when the row is missing.
func UpsertLengthUnit(ctx context.Context, q Querier, d Dialect, value length.LengthUnit) error {
	if err := requireId(value.Id, "length_unit id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "length_unit", []string{"id", "name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("ieee_260_1", optioner.Map(value.IEEE, func(v ieee_260_1.IEEE2601) id.ID { return v.Id })), referenceOption("nist_handbook_44", optioner.Map(value.NIST, func(v nist_handbook_44.NISTHandbook44) id.ID { return v.Id })), referenceOption("uk_weights_and_measures_act_1985", optioner.Map(value.UKWeightsAndMeasuresAct, func(v uk.UKWeightsAndMeasuresAct1985) id.ID { return v.Id })), referenceOption("ucum", optioner.Map(value.UCUM, func(v ucum.UCUM) id.ID { return v.Id }))}, []string{"name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}); err != nil {
		return err
	}
	return nil
}

// LengthUnitRow is a LengthUnit as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type LengthUnitRow struct {
	Id                        id.ID
	Name                      optioner.Option[string]
	Description               optioner.Option[description.Description]
	IEEEId                    optioner.Option[id.ID]
	NISTId                    optioner.Option[id.ID]
	UKWeightsAndMeasuresActId optioner.Option[id.ID]
	UCUMId                    optioner.Option[id.ID]
}

// GetLengthUnit reads a LengthUnit's own values and reference IDs by ID.
func GetLengthUnit(ctx context.Context, q Querier, d Dialect, key id.ID) (LengthUnitRow, error) {
	var nameVar sql.NullString
	var descriptionVar sql.NullString
	var iEEERaw sql.NullString
	var nISTRaw sql.NullString
	var uKWeightsAndMeasuresActRaw sql.NullString
	var uCUMRaw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "length_unit", key, []string{"name", "description"}, []RefColumn{{Column: "ieee_260_1", Target: "ieee_260_1"}, {Column: "nist_handbook_44", Target: "nist_handbook_44"}, {Column: "uk_weights_and_measures_act_1985", Target: "uk_weights_and_measures_act_1985"}, {Column: "ucum", Target: "ucum"}}, &nameVar, &descriptionVar, &iEEERaw, &nISTRaw, &uKWeightsAndMeasuresActRaw, &uCUMRaw)

	if err != nil {
		return LengthUnitRow{}, err
	}

	if !found {
		return LengthUnitRow{}, ErrNotFound
	}

	actual := LengthUnitRow{
		Id:                        key,
		Name:                      stringOption(nameVar),
		Description:               descriptionOption(descriptionVar),
		IEEEId:                    idOption(iEEERaw),
		NISTId:                    idOption(nISTRaw),
		UKWeightsAndMeasuresActId: idOption(uKWeightsAndMeasuresActRaw),
		UCUMId:                    idOption(uCUMRaw),
	}

	return actual, nil
}

// DeleteLengthUnit deletes a LengthUnit by ID. Its children cascade.
func DeleteLengthUnit(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "length_unit", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateMassUnitTables creates the table holding MassUnit rows and its child tables.
func CreateMassUnitTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "mass_unit", []Column{
		{Name: "name", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
		{Name: "ieee_260_1", Kind: ReferenceColumn, Target: "ieee_260_1"},
		{Name: "nist_handbook_44", Kind: ReferenceColumn, Target: "nist_handbook_44"},
		{Name: "uk_weights_and_measures_act_1985", Kind: ReferenceColumn, Target: "uk_weights_and_measures_act_1985"},
		{Name: "ucum", Kind: ReferenceColumn, Target: "ucum"},
	}, []Child{})
}

// InsertMassUnit writes a MassUnit. The caller must supply an ID; every reference
// must already be stored.
func InsertMassUnit(ctx context.Context, q Querier, d Dialect, value mass.MassUnit) error {
	if err := requireId(value.Id, "mass_unit id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "mass_unit", []string{"id", "name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("ieee_260_1", optioner.Map(value.IEEE, func(v ieee_260_1.IEEE2601) id.ID { return v.Id })), referenceOption("nist_handbook_44", optioner.Map(value.NIST, func(v nist_handbook_44.NISTHandbook44) id.ID { return v.Id })), referenceOption("uk_weights_and_measures_act_1985", optioner.Map(value.UKWeightsAndMeasuresAct, func(v uk.UKWeightsAndMeasuresAct1985) id.ID { return v.Id })), referenceOption("ucum", optioner.Map(value.UCUM, func(v ucum.UCUM) id.ID { return v.Id }))}); err != nil {
		return err
	}
	return nil
}

// UpdateMassUnit rewrites a MassUnit by ID, replacing its child rows.
func UpdateMassUnit(ctx context.Context, q Querier, d Dialect, value mass.MassUnit) error {
	if err := requireId(value.Id, "mass_unit id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "mass_unit", value.Id, []string{"name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}, []any{stringValue(value.Name), descriptionValue(value.Description), referenceOption("ieee_260_1", optioner.Map(value.IEEE, func(v ieee_260_1.IEEE2601) id.ID { return v.Id })), referenceOption("nist_handbook_44", optioner.Map(value.NIST, func(v nist_handbook_44.NISTHandbook44) id.ID { return v.Id })), referenceOption("uk_weights_and_measures_act_1985", optioner.Map(value.UKWeightsAndMeasuresAct, func(v uk.UKWeightsAndMeasuresAct1985) id.ID { return v.Id })), referenceOption("ucum", optioner.Map(value.UCUM, func(v ucum.UCUM) id.ID { return v.Id }))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertMassUnit writes a MassUnit by ID, inserting it when the row is missing.
func UpsertMassUnit(ctx context.Context, q Querier, d Dialect, value mass.MassUnit) error {
	if err := requireId(value.Id, "mass_unit id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "mass_unit", []string{"id", "name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}, []any{value.Id.String(), stringValue(value.Name), descriptionValue(value.Description), referenceOption("ieee_260_1", optioner.Map(value.IEEE, func(v ieee_260_1.IEEE2601) id.ID { return v.Id })), referenceOption("nist_handbook_44", optioner.Map(value.NIST, func(v nist_handbook_44.NISTHandbook44) id.ID { return v.Id })), referenceOption("uk_weights_and_measures_act_1985", optioner.Map(value.UKWeightsAndMeasuresAct, func(v uk.UKWeightsAndMeasuresAct1985) id.ID { return v.Id })), referenceOption("ucum", optioner.Map(value.UCUM, func(v ucum.UCUM) id.ID { return v.Id }))}, []string{"name", "description", "ieee_260_1", "nist_handbook_44", "uk_weights_and_measures_act_1985", "ucum"}); err != nil {
		return err
	}
	return nil
}

// MassUnitRow is a MassUnit as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type MassUnitRow struct {
	Id                        id.ID
	Name                      optioner.Option[string]
	Description               optioner.Option[description.Description]
	IEEEId                    optioner.Option[id.ID]
	NISTId                    optioner.Option[id.ID]
	UKWeightsAndMeasuresActId optioner.Option[id.ID]
	UCUMId                    optioner.Option[id.ID]
}

// GetMassUnit reads a MassUnit's own values and reference IDs by ID.
func GetMassUnit(ctx context.Context, q Querier, d Dialect, key id.ID) (MassUnitRow, error) {
	var nameVar sql.NullString
	var descriptionVar sql.NullString
	var iEEERaw sql.NullString
	var nISTRaw sql.NullString
	var uKWeightsAndMeasuresActRaw sql.NullString
	var uCUMRaw sql.NullString

	found, err := selectRefColumns(ctx, q, d, "mass_unit", key, []string{"name", "description"}, []RefColumn{{Column: "ieee_260_1", Target: "ieee_260_1"}, {Column: "nist_handbook_44", Target: "nist_handbook_44"}, {Column: "uk_weights_and_measures_act_1985", Target: "uk_weights_and_measures_act_1985"}, {Column: "ucum", Target: "ucum"}}, &nameVar, &descriptionVar, &iEEERaw, &nISTRaw, &uKWeightsAndMeasuresActRaw, &uCUMRaw)

	if err != nil {
		return MassUnitRow{}, err
	}

	if !found {
		return MassUnitRow{}, ErrNotFound
	}

	actual := MassUnitRow{
		Id:                        key,
		Name:                      stringOption(nameVar),
		Description:               descriptionOption(descriptionVar),
		IEEEId:                    idOption(iEEERaw),
		NISTId:                    idOption(nISTRaw),
		UKWeightsAndMeasuresActId: idOption(uKWeightsAndMeasuresActRaw),
		UCUMId:                    idOption(uCUMRaw),
	}

	return actual, nil
}

// DeleteMassUnit deletes a MassUnit by ID. Its children cascade.
func DeleteMassUnit(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "mass_unit", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/faceprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/fingerprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// biometricLabelIds returns the IDs of the given Labels.
func biometricLabelIds(labels optioner.Option[[]label.Label]) []id.ID {
	if !labels.Defined() {
		return nil
	}

	values := labels.Get()
	ids := make([]id.ID, len(values))

	for i, l := range values {
		ids[i] = l.Id
	}

	return ids
}

// biometricPersonId returns the ID of the given Person, if present.
func biometricPersonId(value optioner.Option[person.Person]) optioner.Option[id.ID] {
	if !value.Defined() {
		return optioner.None[id.ID]()
	}

	return optioner.Some(value.Get().Id)
}

// CreateFaceprintTables creates the table holding Faceprint rows and its child
// tables.
func CreateFaceprintTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "faceprint", []Column{
		{Name: "template", Kind: LongTextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
		{Name: "person", Kind: ReferenceColumn, Target: "person"},
	}, []Child{
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// InsertFaceprint writes a Faceprint. The caller must supply an ID; every
// reference must already be stored.
func InsertFaceprint(ctx context.Context, q Querier, d Dialect, value faceprint.Faceprint) error {
	if err := requireId(value.Id, "faceprint id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "faceprint", []string{"id", "template", "description", "person"}, []any{value.Id.String(), value.Template, descriptionValue(value.Description), referenceOption("person", biometricPersonId(value.Person))}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "faceprint", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "faceprint__labels", "label", rowid, biometricLabelIds(value.Labels))
}

// UpdateFaceprint rewrites a Faceprint by ID, replacing its child rows.
func UpdateFaceprint(ctx context.Context, q Querier, d Dialect, value faceprint.Faceprint) error {
	if err := requireId(value.Id, "faceprint id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "faceprint", value.Id, []string{"template", "description", "person"}, []any{value.Template, descriptionValue(value.Description), referenceOption("person", biometricPersonId(value.Person))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "faceprint", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "faceprint__labels", "label", rowid, biometricLabelIds(value.Labels))
}

// UpsertFaceprint writes a Faceprint by ID, inserting it when the row is missing.
func UpsertFaceprint(ctx context.Context, q Querier, d Dialect, value faceprint.Faceprint) error {
	if err := requireId(value.Id, "faceprint id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "faceprint", []string{"id", "template", "description", "person"}, []any{value.Id.String(), value.Template, descriptionValue(value.Description), referenceOption("person", biometricPersonId(value.Person))}, []string{"template", "description", "person"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "faceprint", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "faceprint__labels", "label", rowid, biometricLabelIds(value.Labels))
}

// FaceprintRow is a Faceprint as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type FaceprintRow struct {
	Id          id.ID
	Template    string
	Description optioner.Option[description.Description]
	PersonId    optioner.Option[id.ID]
	LabelsIds   optioner.Option[[]id.ID]
}

// GetFaceprint reads a Faceprint's own values and reference IDs by ID.
func GetFaceprint(ctx context.Context, q Querier, d Dialect, key id.ID) (FaceprintRow, error) {
	var templateVar string
	var descriptionVar sql.NullString
	var personVar sql.NullString

	found, err := selectRefColumns(ctx, q, d, "faceprint", key, []string{"template", "description"}, []RefColumn{{Column: "person", Target: "person"}}, &templateVar, &descriptionVar, &personVar)

	if err != nil {
		return FaceprintRow{}, err
	}

	if !found {
		return FaceprintRow{}, ErrNotFound
	}

	actual := FaceprintRow{
		Id:          key,
		Template:    templateVar,
		Description: descriptionOption(descriptionVar),
		PersonId:    idOption(personVar),
	}

	labelsIds, err := joinIds(ctx, q, d, "faceprint__labels", "label", "faceprint", key)

	if err != nil {
		return FaceprintRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	return actual, nil
}

// DeleteFaceprint deletes a Faceprint by ID. Its children cascade.
func DeleteFaceprint(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "faceprint", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateFingerprintTables creates the table holding Fingerprint rows and its
// child tables.
func CreateFingerprintTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "fingerprint", []Column{
		{Name: "template", Kind: LongTextColumn, NotNull: true},
		{Name: "description", Kind: LongTextColumn},
		{Name: "person", Kind: ReferenceColumn, Target: "person"},
	}, []Child{
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// InsertFingerprint writes a Fingerprint. The caller must supply an ID; every
// reference must already be stored.
func InsertFingerprint(ctx context.Context, q Querier, d Dialect, value fingerprint.Fingerprint) error {
	if err := requireId(value.Id, "fingerprint id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "fingerprint", []string{"id", "template", "description", "person"}, []any{value.Id.String(), value.Template, descriptionValue(value.Description), referenceOption("person", biometricPersonId(value.Person))}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "fingerprint", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "fingerprint__labels", "label", rowid, biometricLabelIds(value.Labels))
}

// UpdateFingerprint rewrites a Fingerprint by ID, replacing its child rows.
func UpdateFingerprint(ctx context.Context, q Querier, d Dialect, value fingerprint.Fingerprint) error {
	if err := requireId(value.Id, "fingerprint id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "fingerprint", value.Id, []string{"template", "description", "person"}, []any{value.Template, descriptionValue(value.Description), referenceOption("person", biometricPersonId(value.Person))})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "fingerprint", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "fingerprint__labels", "label", rowid, biometricLabelIds(value.Labels))
}

// UpsertFingerprint writes a Fingerprint by ID, inserting it when the row is missing.
func UpsertFingerprint(ctx context.Context, q Querier, d Dialect, value fingerprint.Fingerprint) error {
	if err := requireId(value.Id, "fingerprint id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "fingerprint", []string{"id", "template", "description", "person"}, []any{value.Id.String(), value.Template, descriptionValue(value.Description), referenceOption("person", biometricPersonId(value.Person))}, []string{"template", "description", "person"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "fingerprint", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "fingerprint__labels", "label", rowid, biometricLabelIds(value.Labels))
}

// FingerprintRow is a Fingerprint as stored: its own values plus the IDs of its
// references. The repository resolves those IDs into models.
type FingerprintRow struct {
	Id          id.ID
	Template    string
	Description optioner.Option[description.Description]
	PersonId    optioner.Option[id.ID]
	LabelsIds   optioner.Option[[]id.ID]
}

// GetFingerprint reads a Fingerprint's own values and reference IDs by ID.
func GetFingerprint(ctx context.Context, q Querier, d Dialect, key id.ID) (FingerprintRow, error) {
	var templateVar string
	var descriptionVar sql.NullString
	var personVar sql.NullString

	found, err := selectRefColumns(ctx, q, d, "fingerprint", key, []string{"template", "description"}, []RefColumn{{Column: "person", Target: "person"}}, &templateVar, &descriptionVar, &personVar)

	if err != nil {
		return FingerprintRow{}, err
	}

	if !found {
		return FingerprintRow{}, ErrNotFound
	}

	actual := FingerprintRow{
		Id:          key,
		Template:    templateVar,
		Description: descriptionOption(descriptionVar),
		PersonId:    idOption(personVar),
	}

	labelsIds, err := joinIds(ctx, q, d, "fingerprint__labels", "label", "fingerprint", key)

	if err != nil {
		return FingerprintRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	return actual, nil
}

// DeleteFingerprint deletes a Fingerprint by ID. Its children cascade.
func DeleteFingerprint(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "fingerprint", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

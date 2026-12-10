package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// dateTimeValue returns the string form of an optional Date Time.
func dateTimeValue(value optioner.Option[modeltime.DateTime]) any {
	if !value.Defined() {
		return nil
	}

	return value.Get().String()
}

// dateTimeOption returns an optional Date Time read from a column.
func dateTimeOption(value sql.NullString) optioner.Option[modeltime.DateTime] {
	if !value.Valid {
		return optioner.None[modeltime.DateTime]()
	}

	parsed, err := modeltime.ParseDateTime(value.String)

	if err != nil {
		panic(err)
	}

	return optioner.Some(parsed)
}

// timeRangeOption returns an optional Date Time read from a column, keeping the
// errors of ParseDateTime.
func timeRangeOption(value sql.NullString) (optioner.Option[modeltime.DateTime], error) {
	if !value.Valid {
		return optioner.None[modeltime.DateTime](), nil
	}

	parsed, err := modeltime.ParseDateTime(value.String)

	if err != nil {
		return optioner.None[modeltime.DateTime](), err
	}

	return optioner.Some(parsed), nil
}

// credentialLabelIds returns the IDs of the given Labels.
func credentialLabelIds(labels optioner.Option[[]label.Label]) []id.ID {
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

// CreateAccessTokenTables creates the table holding AccessToken rows and its
// child tables.
func CreateAccessTokenTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "access_token", []Column{
		{Name: "value", Kind: LongTextColumn, NotNull: true},
		{Name: "issued_at", Kind: TextColumn},
		{Name: "expires_at", Kind: TextColumn},
		{Name: "url", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{
		{Name: "scopes", Kind: ChildStrings},
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// InsertAccessToken writes an AccessToken. The caller must supply an ID; every
// reference must already be stored.
func InsertAccessToken(ctx context.Context, q Querier, d Dialect, value accesstoken.AccessToken) error {
	if err := requireId(value.Id, "access_token id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "access_token", []string{"id", "value", "issued_at", "expires_at", "url", "description"}, []any{value.Id.String(), value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "access_token", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "access_token__scopes", rowid, value.Scopes); err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "access_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UpdateAccessToken rewrites an AccessToken by ID, replacing its child rows.
func UpdateAccessToken(ctx context.Context, q Querier, d Dialect, value accesstoken.AccessToken) error {
	if err := requireId(value.Id, "access_token id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "access_token", value.Id, []string{"value", "issued_at", "expires_at", "url", "description"}, []any{value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "access_token", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "access_token__scopes", rowid, value.Scopes); err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "access_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UpsertAccessToken writes an AccessToken by ID, inserting it when the row is
// missing.
func UpsertAccessToken(ctx context.Context, q Querier, d Dialect, value accesstoken.AccessToken) error {
	if err := requireId(value.Id, "access_token id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "access_token", []string{"id", "value", "issued_at", "expires_at", "url", "description"}, []any{value.Id.String(), value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)}, []string{"value", "issued_at", "expires_at", "url", "description"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "access_token", value.Id)

	if err != nil {
		return err
	}

	if err := replaceChildStrings(ctx, q, d, "access_token__scopes", rowid, value.Scopes); err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "access_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// AccessTokenRow is an AccessToken as stored, with its label IDs.
type AccessTokenRow struct {
	Id          id.ID
	Value       string
	IssuedAt    optioner.Option[modeltime.DateTime]
	ExpiresAt   optioner.Option[modeltime.DateTime]
	Scopes      optioner.Option[[]string]
	URL         optioner.Option[url.URL]
	Description optioner.Option[description.Description]
	LabelsIds   optioner.Option[[]id.ID]
}

// GetAccessToken reads an AccessToken's own values and reference IDs by ID.
func GetAccessToken(ctx context.Context, q Querier, d Dialect, key id.ID) (AccessTokenRow, error) {
	var valueVar string
	var issuedAtVar sql.NullString
	var expiresAtVar sql.NullString
	var urlVar sql.NullString
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "access_token", key, []string{"value", "issued_at", "expires_at", "url", "description"}, &valueVar, &issuedAtVar, &expiresAtVar, &urlVar, &descriptionVar)

	if err != nil {
		return AccessTokenRow{}, err
	}

	if !found {
		return AccessTokenRow{}, ErrNotFound
	}

	issuedAt, err := timeRangeOption(issuedAtVar)

	if err != nil {
		return AccessTokenRow{}, err
	}

	expiresAt, err := timeRangeOption(expiresAtVar)

	if err != nil {
		return AccessTokenRow{}, err
	}

	actual := AccessTokenRow{
		Id:          key,
		Value:       valueVar,
		IssuedAt:    issuedAt,
		ExpiresAt:   expiresAt,
		URL:         urlOption(urlVar),
		Description: descriptionOption(descriptionVar),
	}

	quotedScopes, err := d.Quote("access_token__scopes")

	if err != nil {
		return AccessTokenRow{}, err
	}

	scopes, err := childStrings(ctx, q, d, quotedScopes, "access_token", key)

	if err != nil {
		return AccessTokenRow{}, err
	}

	actual.Scopes = scopes

	labelsIds, err := joinIds(ctx, q, d, "access_token__labels", "label", "access_token", key)

	if err != nil {
		return AccessTokenRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	return actual, nil
}

// DeleteAccessToken deletes an AccessToken by ID. Its children cascade.
func DeleteAccessToken(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "access_token", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateBearerTokenTables creates the table holding BearerToken rows and its
// child tables.
func CreateBearerTokenTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "bearer_token", []Column{
		{Name: "value", Kind: LongTextColumn, NotNull: true},
		{Name: "issued_at", Kind: TextColumn},
		{Name: "expires_at", Kind: TextColumn},
		{Name: "url", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// InsertBearerToken writes a BearerToken. The caller must supply an ID; every
// reference must already be stored.
func InsertBearerToken(ctx context.Context, q Querier, d Dialect, value bearertoken.BearerToken) error {
	if err := requireId(value.Id, "bearer_token id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "bearer_token", []string{"id", "value", "issued_at", "expires_at", "url", "description"}, []any{value.Id.String(), value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "bearer_token", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "bearer_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UpdateBearerToken rewrites a BearerToken by ID, replacing its child rows.
func UpdateBearerToken(ctx context.Context, q Querier, d Dialect, value bearertoken.BearerToken) error {
	if err := requireId(value.Id, "bearer_token id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "bearer_token", value.Id, []string{"value", "issued_at", "expires_at", "url", "description"}, []any{value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "bearer_token", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "bearer_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UpsertBearerToken writes a BearerToken by ID, inserting it when the row is
// missing.
func UpsertBearerToken(ctx context.Context, q Querier, d Dialect, value bearertoken.BearerToken) error {
	if err := requireId(value.Id, "bearer_token id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "bearer_token", []string{"id", "value", "issued_at", "expires_at", "url", "description"}, []any{value.Id.String(), value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)}, []string{"value", "issued_at", "expires_at", "url", "description"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "bearer_token", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "bearer_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// BearerTokenRow is a BearerToken as stored, with its label IDs.
type BearerTokenRow struct {
	Id          id.ID
	Value       string
	IssuedAt    optioner.Option[modeltime.DateTime]
	ExpiresAt   optioner.Option[modeltime.DateTime]
	URL         optioner.Option[url.URL]
	Description optioner.Option[description.Description]
	LabelsIds   optioner.Option[[]id.ID]
}

// GetBearerToken reads a BearerToken's own values and reference IDs by ID.
func GetBearerToken(ctx context.Context, q Querier, d Dialect, key id.ID) (BearerTokenRow, error) {
	var valueVar string
	var issuedAtVar sql.NullString
	var expiresAtVar sql.NullString
	var urlVar sql.NullString
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "bearer_token", key, []string{"value", "issued_at", "expires_at", "url", "description"}, &valueVar, &issuedAtVar, &expiresAtVar, &urlVar, &descriptionVar)

	if err != nil {
		return BearerTokenRow{}, err
	}

	if !found {
		return BearerTokenRow{}, ErrNotFound
	}

	issuedAt, err := timeRangeOption(issuedAtVar)

	if err != nil {
		return BearerTokenRow{}, err
	}

	expiresAt, err := timeRangeOption(expiresAtVar)

	if err != nil {
		return BearerTokenRow{}, err
	}

	actual := BearerTokenRow{
		Id:          key,
		Value:       valueVar,
		IssuedAt:    issuedAt,
		ExpiresAt:   expiresAt,
		URL:         urlOption(urlVar),
		Description: descriptionOption(descriptionVar),
	}

	labelsIds, err := joinIds(ctx, q, d, "bearer_token__labels", "label", "bearer_token", key)

	if err != nil {
		return BearerTokenRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	return actual, nil
}

// DeleteBearerToken deletes a BearerToken by ID. Its children cascade.
func DeleteBearerToken(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "bearer_token", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateRefreshTokenTables creates the table holding RefreshToken rows and its
// child tables.
func CreateRefreshTokenTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "refresh_token", []Column{
		{Name: "value", Kind: LongTextColumn, NotNull: true},
		{Name: "issued_at", Kind: TextColumn},
		{Name: "expires_at", Kind: TextColumn},
		{Name: "url", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// InsertRefreshToken writes a RefreshToken. The caller must supply an ID; every
// reference must already be stored.
func InsertRefreshToken(ctx context.Context, q Querier, d Dialect, value refreshtoken.RefreshToken) error {
	if err := requireId(value.Id, "refresh_token id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "refresh_token", []string{"id", "value", "issued_at", "expires_at", "url", "description"}, []any{value.Id.String(), value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "refresh_token", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "refresh_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UpdateRefreshToken rewrites a RefreshToken by ID, replacing its child rows.
func UpdateRefreshToken(ctx context.Context, q Querier, d Dialect, value refreshtoken.RefreshToken) error {
	if err := requireId(value.Id, "refresh_token id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "refresh_token", value.Id, []string{"value", "issued_at", "expires_at", "url", "description"}, []any{value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "refresh_token", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "refresh_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UpsertRefreshToken writes a RefreshToken by ID, inserting it when the row is
// missing.
func UpsertRefreshToken(ctx context.Context, q Querier, d Dialect, value refreshtoken.RefreshToken) error {
	if err := requireId(value.Id, "refresh_token id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "refresh_token", []string{"id", "value", "issued_at", "expires_at", "url", "description"}, []any{value.Id.String(), value.Value, dateTimeValue(value.IssuedAt), dateTimeValue(value.ExpiresAt), urlValue(value.URL), descriptionValue(value.Description)}, []string{"value", "issued_at", "expires_at", "url", "description"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "refresh_token", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "refresh_token__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// RefreshTokenRow is a RefreshToken as stored, with its label IDs.
type RefreshTokenRow struct {
	Id          id.ID
	Value       string
	IssuedAt    optioner.Option[modeltime.DateTime]
	ExpiresAt   optioner.Option[modeltime.DateTime]
	URL         optioner.Option[url.URL]
	Description optioner.Option[description.Description]
	LabelsIds   optioner.Option[[]id.ID]
}

// GetRefreshToken reads a RefreshToken's own values and reference IDs by ID.
func GetRefreshToken(ctx context.Context, q Querier, d Dialect, key id.ID) (RefreshTokenRow, error) {
	var valueVar string
	var issuedAtVar sql.NullString
	var expiresAtVar sql.NullString
	var urlVar sql.NullString
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "refresh_token", key, []string{"value", "issued_at", "expires_at", "url", "description"}, &valueVar, &issuedAtVar, &expiresAtVar, &urlVar, &descriptionVar)

	if err != nil {
		return RefreshTokenRow{}, err
	}

	if !found {
		return RefreshTokenRow{}, ErrNotFound
	}

	issuedAt, err := timeRangeOption(issuedAtVar)

	if err != nil {
		return RefreshTokenRow{}, err
	}

	expiresAt, err := timeRangeOption(expiresAtVar)

	if err != nil {
		return RefreshTokenRow{}, err
	}

	actual := RefreshTokenRow{
		Id:          key,
		Value:       valueVar,
		IssuedAt:    issuedAt,
		ExpiresAt:   expiresAt,
		URL:         urlOption(urlVar),
		Description: descriptionOption(descriptionVar),
	}

	labelsIds, err := joinIds(ctx, q, d, "refresh_token__labels", "label", "refresh_token", key)

	if err != nil {
		return RefreshTokenRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	return actual, nil
}

// DeleteRefreshToken deletes a RefreshToken by ID. Its children cascade.
func DeleteRefreshToken(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "refresh_token", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

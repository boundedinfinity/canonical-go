package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-data"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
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

// CreateChallengeDataTables creates the table holding ChallengeData rows and its
// child tables.
func CreateChallengeDataTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "challenge_data", []Column{
		{Name: "description", Kind: LongTextColumn},
	}, []Child{
		{Name: "questions", Kind: ChildStructs, Columns: []Column{
			{Name: "question", Kind: LongTextColumn, NotNull: true},
			{Name: "answer", Kind: LongTextColumn, NotNull: true},
		}},
	})
}

// replaceChallengeDataQuestions replaces the Questions child rows, in order.
func replaceChallengeDataQuestions(ctx context.Context, q Querier, d Dialect, rowid int64, questions []challengequestion.ChallengeQuestion) error {
	quotedTable, err := d.Quote("challenge_data__questions")

	if err != nil {
		return err
	}

	if err := deleteChildren(ctx, q, d, quotedTable, rowid); err != nil {
		return fmt.Errorf("clearing challenge_data__questions: %w", err)
	}

	for i, question := range questions {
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

		p4, err := d.Placeholder(4)

		if err != nil {
			return err
		}

		if _, err := q.ExecContext(ctx,
			fmt.Sprintf(
				`INSERT INTO %s ("owner_rowid", "position", "question", "answer") VALUES (%s, %s, %s, %s)`,
				quotedTable, p1, p2, p3, p4,
			),
			rowid, i, question.Question, question.Answer,
		); err != nil {
			return fmt.Errorf("inserting challenge_data__questions: %w", err)
		}
	}

	return nil
}

// readChallengeDataQuestions reads the Questions child rows, in position order.
func readChallengeDataQuestions(ctx context.Context, q Querier, d Dialect, key id.ID) ([]challengequestion.ChallengeQuestion, error) {
	quotedTable, err := d.Quote("challenge_data__questions")

	if err != nil {
		return nil, err
	}

	quotedOwner, err := d.Quote("challenge_data")

	if err != nil {
		return nil, err
	}

	p1, err := d.Placeholder(1)

	if err != nil {
		return nil, err
	}

	rows, err := q.QueryContext(ctx,
		fmt.Sprintf(
			`SELECT "question", "answer" FROM %s WHERE "owner_rowid" = (SELECT "rowid" FROM %s WHERE "id" = %s) ORDER BY "position"`,
			quotedTable, quotedOwner, p1,
		), key,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var questions []challengequestion.ChallengeQuestion

	for rows.Next() {
		var question string
		var answer string

		if err := rows.Scan(&question, &answer); err != nil {
			return nil, err
		}

		questions = append(questions, challengequestion.ChallengeQuestion{Question: question, Answer: answer})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return questions, nil
}

// InsertChallengeData writes a ChallengeData. The caller must supply an ID.
func InsertChallengeData(ctx context.Context, q Querier, d Dialect, value challengedata.ChallengeData) error {
	if err := requireId(value.Id, "challenge_data id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "challenge_data", []string{"id", "description"}, []any{value.Id.String(), descriptionValue(value.Description)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "challenge_data", value.Id)

	if err != nil {
		return err
	}

	return replaceChallengeDataQuestions(ctx, q, d, rowid, value.Questions)
}

// UpdateChallengeData rewrites a ChallengeData by ID, replacing its child rows.
func UpdateChallengeData(ctx context.Context, q Querier, d Dialect, value challengedata.ChallengeData) error {
	if err := requireId(value.Id, "challenge_data id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "challenge_data", value.Id, []string{"description"}, []any{descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "challenge_data", value.Id)

	if err != nil {
		return err
	}

	return replaceChallengeDataQuestions(ctx, q, d, rowid, value.Questions)
}

// UpsertChallengeData writes a ChallengeData by ID, inserting it when the row is
// missing.
func UpsertChallengeData(ctx context.Context, q Querier, d Dialect, value challengedata.ChallengeData) error {
	if err := requireId(value.Id, "challenge_data id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "challenge_data", []string{"id", "description"}, []any{value.Id.String(), descriptionValue(value.Description)}, []string{"description"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "challenge_data", value.Id)

	if err != nil {
		return err
	}

	return replaceChallengeDataQuestions(ctx, q, d, rowid, value.Questions)
}

// ChallengeDataRow is a ChallengeData as stored.
type ChallengeDataRow struct {
	Id          id.ID
	Questions   []challengequestion.ChallengeQuestion
	Description optioner.Option[description.Description]
}

// GetChallengeData reads a ChallengeData and its questions by ID.
func GetChallengeData(ctx context.Context, q Querier, d Dialect, key id.ID) (ChallengeDataRow, error) {
	var descriptionVar sql.NullString

	found, err := selectColumns(ctx, q, d, "challenge_data", key, []string{"description"}, &descriptionVar)

	if err != nil {
		return ChallengeDataRow{}, err
	}

	if !found {
		return ChallengeDataRow{}, ErrNotFound
	}

	questions, err := readChallengeDataQuestions(ctx, q, d, key)

	if err != nil {
		return ChallengeDataRow{}, err
	}

	actual := ChallengeDataRow{
		Id:          key,
		Questions:   questions,
		Description: descriptionOption(descriptionVar),
	}

	return actual, nil
}

// DeleteChallengeData deletes a ChallengeData by ID. Its children cascade.
func DeleteChallengeData(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "challenge_data", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// CreateUsernamePasswordTables creates the table holding UsernamePassword rows
// and its child tables.
func CreateUsernamePasswordTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "username_password", []Column{
		{Name: "username", Kind: TextColumn, NotNull: true},
		{Name: "password", Kind: LongTextColumn, NotNull: true},
		{Name: "challenge_data", Kind: ReferenceColumn, Target: "challenge_data"},
		{Name: "backup_email", Kind: ReferenceColumn, Target: "email_address"},
		{Name: "url", Kind: TextColumn},
		{Name: "description", Kind: LongTextColumn},
	}, []Child{
		{Name: "labels", Kind: ChildJoin, Target: "label"},
	})
}

// usernamePasswordReferences returns the two reference IDs of an
// UsernamePassword.
func usernamePasswordReferences(value usernamepassword.UsernamePassword) (any, any) {
	var challengeData any
	var backupEmail any

	if value.ChallengeData.Defined() {
		challengeData = reference("challenge_data", value.ChallengeData.Get().Id)
	}

	if value.BackupEmail.Defined() {
		backupEmail = reference("email_address", value.BackupEmail.Get().Id)
	}

	return challengeData, backupEmail
}

// InsertUsernamePassword writes a UsernamePassword. The caller must supply an
// ID; every reference must already be stored.
func InsertUsernamePassword(ctx context.Context, q Querier, d Dialect, value usernamepassword.UsernamePassword) error {
	if err := requireId(value.Id, "username_password id"); err != nil {
		return err
	}

	challengeData, backupEmail := usernamePasswordReferences(value)

	if err := insertColumns(ctx, q, d, "username_password", []string{"id", "username", "password", "challenge_data", "backup_email", "url", "description"}, []any{value.Id.String(), value.Username, value.Password, challengeData, backupEmail, urlValue(value.URL), descriptionValue(value.Description)}); err != nil {
		return err
	}

	return replaceUsernamePasswordLabels(ctx, q, d, value)
}

// UpdateUsernamePassword rewrites a UsernamePassword by ID, replacing its child
// rows.
func UpdateUsernamePassword(ctx context.Context, q Querier, d Dialect, value usernamepassword.UsernamePassword) error {
	if err := requireId(value.Id, "username_password id"); err != nil {
		return err
	}

	challengeData, backupEmail := usernamePasswordReferences(value)

	affected, err := updateColumns(ctx, q, d, "username_password", value.Id, []string{"username", "password", "challenge_data", "backup_email", "url", "description"}, []any{value.Username, value.Password, challengeData, backupEmail, urlValue(value.URL), descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return replaceUsernamePasswordLabels(ctx, q, d, value)
}

// UpsertUsernamePassword writes a UsernamePassword by ID, inserting it when the
// row is missing.
func UpsertUsernamePassword(ctx context.Context, q Querier, d Dialect, value usernamepassword.UsernamePassword) error {
	if err := requireId(value.Id, "username_password id"); err != nil {
		return err
	}

	challengeData, backupEmail := usernamePasswordReferences(value)

	if err := upsertColumns(ctx, q, d, "username_password", []string{"id", "username", "password", "challenge_data", "backup_email", "url", "description"}, []any{value.Id.String(), value.Username, value.Password, challengeData, backupEmail, urlValue(value.URL), descriptionValue(value.Description)}, []string{"username", "password", "challenge_data", "backup_email", "url", "description"}); err != nil {
		return err
	}

	return replaceUsernamePasswordLabels(ctx, q, d, value)
}

// replaceUsernamePasswordLabels replaces the Labels join rows.
func replaceUsernamePasswordLabels(ctx context.Context, q Querier, d Dialect, value usernamepassword.UsernamePassword) error {
	rowid, err := entityRowid(ctx, q, d, "username_password", value.Id)

	if err != nil {
		return err
	}

	return replaceJoin(ctx, q, d, "username_password__labels", "label", rowid, credentialLabelIds(value.Labels))
}

// UsernamePasswordRow is a UsernamePassword as stored, with its reference IDs.
type UsernamePasswordRow struct {
	Id              id.ID
	Username        string
	Password        string
	ChallengeDataId optioner.Option[id.ID]
	BackupEmailId   optioner.Option[id.ID]
	URL             optioner.Option[url.URL]
	Description     optioner.Option[description.Description]
	LabelsIds       optioner.Option[[]id.ID]
}

// GetUsernamePassword reads a UsernamePassword and its reference IDs by ID.
func GetUsernamePassword(ctx context.Context, q Querier, d Dialect, key id.ID) (UsernamePasswordRow, error) {
	var usernameVar string
	var passwordVar string
	var challengeDataVar sql.NullString
	var backupEmailVar sql.NullString
	var urlVar sql.NullString
	var descriptionVar sql.NullString

	found, err := selectRefColumns(ctx, q, d, "username_password", key, []string{"username", "password", "url", "description"}, []RefColumn{{Column: "challenge_data", Target: "challenge_data"}, {Column: "backup_email", Target: "email_address"}}, &usernameVar, &passwordVar, &urlVar, &descriptionVar, &challengeDataVar, &backupEmailVar)

	if err != nil {
		return UsernamePasswordRow{}, err
	}

	if !found {
		return UsernamePasswordRow{}, ErrNotFound
	}

	actual := UsernamePasswordRow{
		Id:              key,
		Username:        usernameVar,
		Password:        passwordVar,
		ChallengeDataId: idOption(challengeDataVar),
		BackupEmailId:   idOption(backupEmailVar),
		URL:             urlOption(urlVar),
		Description:     descriptionOption(descriptionVar),
	}

	labelsIds, err := joinIds(ctx, q, d, "username_password__labels", "label", "username_password", key)

	if err != nil {
		return UsernamePasswordRow{}, err
	}

	if len(labelsIds) > 0 {
		actual.LabelsIds = optioner.Some(labelsIds)
	} else {
		actual.LabelsIds = optioner.None[[]id.ID]()
	}

	return actual, nil
}

// DeleteUsernamePassword deletes a UsernamePassword by ID. Its children cascade.
func DeleteUsernamePassword(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "username_password", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

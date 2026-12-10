package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// accessTokenRepository is the AccessToken operations reachable through
// Repository.Credential().AccessToken().
type accessTokenRepository struct {
	store
}

var _ accesstoken.Resolver[id.ID, accesstoken.AccessToken] = (*accessTokenRepository)(nil)

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *accessTokenRepository) Save(ctx context.Context, value accesstoken.AccessToken) (accesstoken.AccessToken, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *accessTokenRepository) insert(ctx context.Context, value accesstoken.AccessToken) (accesstoken.AccessToken, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return accesstoken.AccessToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertAccessToken(ctx, q, this.dialect, value)
	})

	if err != nil {
		return accesstoken.AccessToken{}, err
	}

	return value, nil
}

func (this *accessTokenRepository) update(ctx context.Context, value accesstoken.AccessToken) (accesstoken.AccessToken, error) {
	if value.Id.IsZero() {
		return accesstoken.AccessToken{}, errInvalidIdFn("AccessToken id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return accesstoken.AccessToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateAccessToken(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return accesstoken.AccessToken{}, errNotFoundFn("AccessToken %s", value.Id)
	}

	if err != nil {
		return accesstoken.AccessToken{}, err
	}

	return value, nil
}

// Get reads an AccessToken by ID, resolves its labels, and validates it.
func (this *accessTokenRepository) Get(ctx context.Context, key id.ID) (accesstoken.AccessToken, error) {
	return readAccessToken(ctx, this.db, this.dialect, key)
}

// Delete deletes an AccessToken by ID.
func (this *accessTokenRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteAccessToken(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("AccessToken %s", key)
	}

	return err
}

// Resolve implements the accesstoken.Resolver interface.
func (this *accessTokenRepository) Resolve(key id.ID) (accesstoken.AccessToken, error) {
	return this.Get(context.Background(), key)
}

func (this *accessTokenRepository) requireRefs(ctx context.Context, q database.Querier, value accesstoken.AccessToken) error {
	return requireLabelRefs(ctx, q, this.dialect, value.Labels)
}

// readAccessToken reads an AccessToken by ID, resolves its labels, and validates
// it.
func readAccessToken(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (accesstoken.AccessToken, error) {
	row, err := database.GetAccessToken(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return accesstoken.AccessToken{}, errNotFoundFn("AccessToken %s", key)
	}

	if err != nil {
		return accesstoken.AccessToken{}, err
	}

	labels, err := readLabels(ctx, q, d, row.LabelsIds)

	if err != nil {
		return accesstoken.AccessToken{}, err
	}

	actual := accesstoken.AccessToken{
		Id:          row.Id,
		Value:       row.Value,
		IssuedAt:    row.IssuedAt,
		ExpiresAt:   row.ExpiresAt,
		Scopes:      row.Scopes,
		URL:         row.URL,
		Description: row.Description,
		Labels:      labels,
	}

	if err := actual.Validate(); err != nil {
		return accesstoken.AccessToken{}, errInvalidStoredFn("AccessToken %s: %w", key, err)
	}

	return actual, nil
}

// bearerTokenRepository is the BearerToken operations reachable through
// Repository.Credential().BearerToken().
type bearerTokenRepository struct {
	store
}

var _ bearertoken.Resolver[id.ID, bearertoken.BearerToken] = (*bearerTokenRepository)(nil)

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *bearerTokenRepository) Save(ctx context.Context, value bearertoken.BearerToken) (bearertoken.BearerToken, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *bearerTokenRepository) insert(ctx context.Context, value bearertoken.BearerToken) (bearertoken.BearerToken, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return bearertoken.BearerToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertBearerToken(ctx, q, this.dialect, value)
	})

	if err != nil {
		return bearertoken.BearerToken{}, err
	}

	return value, nil
}

func (this *bearerTokenRepository) update(ctx context.Context, value bearertoken.BearerToken) (bearertoken.BearerToken, error) {
	if value.Id.IsZero() {
		return bearertoken.BearerToken{}, errInvalidIdFn("BearerToken id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return bearertoken.BearerToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateBearerToken(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return bearertoken.BearerToken{}, errNotFoundFn("BearerToken %s", value.Id)
	}

	if err != nil {
		return bearertoken.BearerToken{}, err
	}

	return value, nil
}

// Get reads a BearerToken by ID, resolves its labels, and validates it.
func (this *bearerTokenRepository) Get(ctx context.Context, key id.ID) (bearertoken.BearerToken, error) {
	return readBearerToken(ctx, this.db, this.dialect, key)
}

// Delete deletes a BearerToken by ID.
func (this *bearerTokenRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteBearerToken(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("BearerToken %s", key)
	}

	return err
}

// Resolve implements the bearertoken.Resolver interface.
func (this *bearerTokenRepository) Resolve(key id.ID) (bearertoken.BearerToken, error) {
	return this.Get(context.Background(), key)
}

func (this *bearerTokenRepository) requireRefs(ctx context.Context, q database.Querier, value bearertoken.BearerToken) error {
	return requireLabelRefs(ctx, q, this.dialect, value.Labels)
}

// readBearerToken reads a BearerToken by ID, resolves its labels, and validates
// it.
func readBearerToken(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (bearertoken.BearerToken, error) {
	row, err := database.GetBearerToken(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return bearertoken.BearerToken{}, errNotFoundFn("BearerToken %s", key)
	}

	if err != nil {
		return bearertoken.BearerToken{}, err
	}

	labels, err := readLabels(ctx, q, d, row.LabelsIds)

	if err != nil {
		return bearertoken.BearerToken{}, err
	}

	actual := bearertoken.BearerToken{
		Id:          row.Id,
		Value:       row.Value,
		IssuedAt:    row.IssuedAt,
		ExpiresAt:   row.ExpiresAt,
		URL:         row.URL,
		Description: row.Description,
		Labels:      labels,
	}

	if err := actual.Validate(); err != nil {
		return bearertoken.BearerToken{}, errInvalidStoredFn("BearerToken %s: %w", key, err)
	}

	return actual, nil
}

// refreshTokenRepository is the RefreshToken operations reachable through
// Repository.Credential().RefreshToken().
type refreshTokenRepository struct {
	store
}

var _ refreshtoken.Resolver[id.ID, refreshtoken.RefreshToken] = (*refreshTokenRepository)(nil)

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *refreshTokenRepository) Save(ctx context.Context, value refreshtoken.RefreshToken) (refreshtoken.RefreshToken, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *refreshTokenRepository) insert(ctx context.Context, value refreshtoken.RefreshToken) (refreshtoken.RefreshToken, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return refreshtoken.RefreshToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertRefreshToken(ctx, q, this.dialect, value)
	})

	if err != nil {
		return refreshtoken.RefreshToken{}, err
	}

	return value, nil
}

func (this *refreshTokenRepository) update(ctx context.Context, value refreshtoken.RefreshToken) (refreshtoken.RefreshToken, error) {
	if value.Id.IsZero() {
		return refreshtoken.RefreshToken{}, errInvalidIdFn("RefreshToken id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return refreshtoken.RefreshToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateRefreshToken(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return refreshtoken.RefreshToken{}, errNotFoundFn("RefreshToken %s", value.Id)
	}

	if err != nil {
		return refreshtoken.RefreshToken{}, err
	}

	return value, nil
}

// Get reads a RefreshToken by ID, resolves its labels, and validates it.
func (this *refreshTokenRepository) Get(ctx context.Context, key id.ID) (refreshtoken.RefreshToken, error) {
	return readRefreshToken(ctx, this.db, this.dialect, key)
}

// Delete deletes a RefreshToken by ID.
func (this *refreshTokenRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteRefreshToken(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("RefreshToken %s", key)
	}

	return err
}

// Resolve implements the refreshtoken.Resolver interface.
func (this *refreshTokenRepository) Resolve(key id.ID) (refreshtoken.RefreshToken, error) {
	return this.Get(context.Background(), key)
}

func (this *refreshTokenRepository) requireRefs(ctx context.Context, q database.Querier, value refreshtoken.RefreshToken) error {
	return requireLabelRefs(ctx, q, this.dialect, value.Labels)
}

// readRefreshToken reads a RefreshToken by ID, resolves its labels, and
// validates it.
func readRefreshToken(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (refreshtoken.RefreshToken, error) {
	row, err := database.GetRefreshToken(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return refreshtoken.RefreshToken{}, errNotFoundFn("RefreshToken %s", key)
	}

	if err != nil {
		return refreshtoken.RefreshToken{}, err
	}

	labels, err := readLabels(ctx, q, d, row.LabelsIds)

	if err != nil {
		return refreshtoken.RefreshToken{}, err
	}

	actual := refreshtoken.RefreshToken{
		Id:          row.Id,
		Value:       row.Value,
		IssuedAt:    row.IssuedAt,
		ExpiresAt:   row.ExpiresAt,
		URL:         row.URL,
		Description: row.Description,
		Labels:      labels,
	}

	if err := actual.Validate(); err != nil {
		return refreshtoken.RefreshToken{}, errInvalidStoredFn("RefreshToken %s: %w", key, err)
	}

	return actual, nil
}

// requireLabelRefs reports the first Label that isn't stored.
func requireLabelRefs(ctx context.Context, q database.Querier, d database.Dialect, labels optioner.Option[[]label.Label]) error {
	if !labels.Defined() {
		return nil
	}

	for _, referenced := range labels.Get() {
		if _, err := database.GetLabel(ctx, q, d, referenced.Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("Label %s", referenced.Id)
			}

			return err
		}
	}

	return nil
}

// readLabels resolves the given Label IDs into models.
func readLabels(ctx context.Context, q database.Querier, d database.Dialect, ids optioner.Option[[]id.ID]) (optioner.Option[[]label.Label], error) {
	if !ids.Defined() {
		return optioner.None[[]label.Label](), nil
	}

	values := make([]label.Label, 0, len(ids.Get()))

	for _, referenced := range ids.Get() {
		value, err := readLabel(ctx, q, d, referenced)

		if err != nil {
			return optioner.None[[]label.Label](), err
		}

		values = append(values, value)
	}

	return optioner.Some(values), nil
}

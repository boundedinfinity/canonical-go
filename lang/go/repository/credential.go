package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-data"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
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

// challengeDataRepository is the ChallengeData operations reachable through
// Repository.Credential().Digital().ChallengeData().
type challengeDataRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *challengeDataRepository) Save(ctx context.Context, value challengedata.ChallengeData) (challengedata.ChallengeData, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *challengeDataRepository) insert(ctx context.Context, value challengedata.ChallengeData) (challengedata.ChallengeData, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return challengedata.ChallengeData{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertChallengeData(ctx, q, this.dialect, value)
	})

	if err != nil {
		return challengedata.ChallengeData{}, err
	}

	return value, nil
}

func (this *challengeDataRepository) update(ctx context.Context, value challengedata.ChallengeData) (challengedata.ChallengeData, error) {
	if value.Id.IsZero() {
		return challengedata.ChallengeData{}, errInvalidIdFn("ChallengeData id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return challengedata.ChallengeData{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateChallengeData(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return challengedata.ChallengeData{}, errNotFoundFn("ChallengeData %s", value.Id)
	}

	if err != nil {
		return challengedata.ChallengeData{}, err
	}

	return value, nil
}

// Get reads a ChallengeData by ID and validates it.
func (this *challengeDataRepository) Get(ctx context.Context, key id.ID) (challengedata.ChallengeData, error) {
	return readChallengeData(ctx, this.db, this.dialect, key)
}

// Delete deletes a ChallengeData by ID.
func (this *challengeDataRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteChallengeData(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("ChallengeData %s", key)
	}

	return err
}

// readChallengeData reads a ChallengeData by ID and validates it.
func readChallengeData(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (challengedata.ChallengeData, error) {
	row, err := database.GetChallengeData(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return challengedata.ChallengeData{}, errNotFoundFn("ChallengeData %s", key)
	}

	if err != nil {
		return challengedata.ChallengeData{}, err
	}

	actual := challengedata.ChallengeData{
		Id:          row.Id,
		Questions:   row.Questions,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return challengedata.ChallengeData{}, errInvalidStoredFn("ChallengeData %s: %w", key, err)
	}

	return actual, nil
}

// usernamePasswordRepository is the UsernamePassword operations reachable
// through Repository.Credential().Digital().UsernamePassword().
type usernamePasswordRepository struct {
	store
}

var _ usernamepassword.Resolver[id.ID, usernamepassword.UsernamePassword] = (*usernamePasswordRepository)(nil)

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *usernamePasswordRepository) Save(ctx context.Context, value usernamepassword.UsernamePassword) (usernamepassword.UsernamePassword, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *usernamePasswordRepository) insert(ctx context.Context, value usernamepassword.UsernamePassword) (usernamepassword.UsernamePassword, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return usernamepassword.UsernamePassword{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertUsernamePassword(ctx, q, this.dialect, value)
	})

	if err != nil {
		return usernamepassword.UsernamePassword{}, err
	}

	return value, nil
}

func (this *usernamePasswordRepository) update(ctx context.Context, value usernamepassword.UsernamePassword) (usernamepassword.UsernamePassword, error) {
	if value.Id.IsZero() {
		return usernamepassword.UsernamePassword{}, errInvalidIdFn("UsernamePassword id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return usernamepassword.UsernamePassword{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateUsernamePassword(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return usernamepassword.UsernamePassword{}, errNotFoundFn("UsernamePassword %s", value.Id)
	}

	if err != nil {
		return usernamepassword.UsernamePassword{}, err
	}

	return value, nil
}

// Get reads a UsernamePassword by ID, resolves its references, and validates it.
func (this *usernamePasswordRepository) Get(ctx context.Context, key id.ID) (usernamepassword.UsernamePassword, error) {
	return readUsernamePassword(ctx, this.db, this.dialect, key)
}

// Delete deletes a UsernamePassword by ID.
func (this *usernamePasswordRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteUsernamePassword(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("UsernamePassword %s", key)
	}

	return err
}

// Resolve implements the usernamepassword.Resolver interface.
func (this *usernamePasswordRepository) Resolve(key id.ID) (usernamepassword.UsernamePassword, error) {
	return this.Get(context.Background(), key)
}

func (this *usernamePasswordRepository) requireRefs(ctx context.Context, q database.Querier, value usernamepassword.UsernamePassword) error {
	if value.ChallengeData.Defined() {
		if _, err := database.GetChallengeData(ctx, q, this.dialect, value.ChallengeData.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("ChallengeData %s", value.ChallengeData.Get().Id)
			}

			return err
		}
	}

	if value.BackupEmail.Defined() {
		if _, err := database.GetEmailAddress(ctx, q, this.dialect, value.BackupEmail.Get().Id); err != nil {
			if errors.Is(err, database.ErrNotFound) {
				return errNotFoundFn("EmailAddress %s", value.BackupEmail.Get().Id)
			}

			return err
		}
	}

	return requireLabelRefs(ctx, q, this.dialect, value.Labels)
}

// readUsernamePassword reads a UsernamePassword by ID, resolves its references,
// and validates it.
func readUsernamePassword(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (usernamepassword.UsernamePassword, error) {
	row, err := database.GetUsernamePassword(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return usernamepassword.UsernamePassword{}, errNotFoundFn("UsernamePassword %s", key)
	}

	if err != nil {
		return usernamepassword.UsernamePassword{}, err
	}

	actual := usernamepassword.UsernamePassword{
		Id:            row.Id,
		Username:      row.Username,
		Password:      row.Password,
		URL:           row.URL,
		Description:   row.Description,
		ChallengeData: optioner.None[challengedata.ChallengeData](),
		BackupEmail:   optioner.None[emailaddress.EmailAddress](),
		Labels:        optioner.None[[]label.Label](),
	}

	if row.ChallengeDataId.Defined() {
		value, err := readChallengeData(ctx, q, d, row.ChallengeDataId.Get())

		if err != nil {
			return usernamepassword.UsernamePassword{}, err
		}

		actual.ChallengeData = optioner.Some(value)
	}

	if row.BackupEmailId.Defined() {
		value, err := readEmailAddress(ctx, q, d, row.BackupEmailId.Get())

		if err != nil {
			return usernamepassword.UsernamePassword{}, err
		}

		actual.BackupEmail = optioner.Some(value)
	}

	labels, err := readLabels(ctx, q, d, row.LabelsIds)

	if err != nil {
		return usernamepassword.UsernamePassword{}, err
	}

	actual.Labels = labels

	if err := actual.Validate(); err != nil {
		return usernamepassword.UsernamePassword{}, errInvalidStoredFn("UsernamePassword %s: %w", key, err)
	}

	return actual, nil
}

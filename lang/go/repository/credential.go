package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/access-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/bearer-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/refresh-token"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// accessTokenRepository is the AccessToken operations reachable through
// Repository.Credential().AccessToken().
var _ resolve.Resolver[id.ID, access_token.AccessToken] = (*accessTokenRepository)(nil)

type accessTokenRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *accessTokenRepository) Save(ctx context.Context, value access_token.AccessToken) (access_token.AccessToken, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *accessTokenRepository) insert(ctx context.Context, value access_token.AccessToken) (access_token.AccessToken, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return access_token.AccessToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertAccessToken(ctx, q, this.dialect, value)
	})

	if err != nil {
		return access_token.AccessToken{}, err
	}

	return value, nil
}

func (this *accessTokenRepository) update(ctx context.Context, value access_token.AccessToken) (access_token.AccessToken, error) {
	if value.Id.IsZero() {
		return access_token.AccessToken{}, errInvalidIdFn("AccessToken id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return access_token.AccessToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateAccessToken(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return access_token.AccessToken{}, errNotFoundFn("AccessToken %s", value.Id)
	}

	if err != nil {
		return access_token.AccessToken{}, err
	}

	return value, nil
}

// Get reads an AccessToken by ID and validates it.
func (this *accessTokenRepository) Get(ctx context.Context, key id.ID) (access_token.AccessToken, error) {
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

// Resolve implements the access_token.Resolver interface.
func (this *accessTokenRepository) Resolve(key id.ID) (access_token.AccessToken, error) {
	return this.Get(context.Background(), key)
}

func (this *accessTokenRepository) requireRefs(ctx context.Context, q database.Querier, value access_token.AccessToken) error {
	return nil
}

// readAccessToken reads an AccessToken by ID and validates it.
func readAccessToken(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (access_token.AccessToken, error) {
	row, err := database.GetAccessToken(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return access_token.AccessToken{}, errNotFoundFn("AccessToken %s", key)
	}

	if err != nil {
		return access_token.AccessToken{}, err
	}

	actual := access_token.AccessToken{
		Id:          row.Id,
		Value:       row.Value,
		IssuedAt:    row.IssuedAt,
		ExpiresAt:   row.ExpiresAt,
		Scopes:      row.Scopes,
		URL:         row.URL,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return access_token.AccessToken{}, errInvalidStoredFn("AccessToken %s: %w", key, err)
	}

	return actual, nil
}

// bearerTokenRepository is the BearerToken operations reachable through
// Repository.Credential().BearerToken().
var _ resolve.Resolver[id.ID, bearer_token.BearerToken] = (*bearerTokenRepository)(nil)

type bearerTokenRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *bearerTokenRepository) Save(ctx context.Context, value bearer_token.BearerToken) (bearer_token.BearerToken, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *bearerTokenRepository) insert(ctx context.Context, value bearer_token.BearerToken) (bearer_token.BearerToken, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return bearer_token.BearerToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertBearerToken(ctx, q, this.dialect, value)
	})

	if err != nil {
		return bearer_token.BearerToken{}, err
	}

	return value, nil
}

func (this *bearerTokenRepository) update(ctx context.Context, value bearer_token.BearerToken) (bearer_token.BearerToken, error) {
	if value.Id.IsZero() {
		return bearer_token.BearerToken{}, errInvalidIdFn("BearerToken id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return bearer_token.BearerToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateBearerToken(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return bearer_token.BearerToken{}, errNotFoundFn("BearerToken %s", value.Id)
	}

	if err != nil {
		return bearer_token.BearerToken{}, err
	}

	return value, nil
}

// Get reads a BearerToken by ID and validates it.
func (this *bearerTokenRepository) Get(ctx context.Context, key id.ID) (bearer_token.BearerToken, error) {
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

// Resolve implements the bearer_token.Resolver interface.
func (this *bearerTokenRepository) Resolve(key id.ID) (bearer_token.BearerToken, error) {
	return this.Get(context.Background(), key)
}

func (this *bearerTokenRepository) requireRefs(ctx context.Context, q database.Querier, value bearer_token.BearerToken) error {
	return nil
}

// readBearerToken reads a BearerToken by ID and validates it.
func readBearerToken(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (bearer_token.BearerToken, error) {
	row, err := database.GetBearerToken(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return bearer_token.BearerToken{}, errNotFoundFn("BearerToken %s", key)
	}

	if err != nil {
		return bearer_token.BearerToken{}, err
	}

	actual := bearer_token.BearerToken{
		Id:          row.Id,
		Value:       row.Value,
		IssuedAt:    row.IssuedAt,
		ExpiresAt:   row.ExpiresAt,
		URL:         row.URL,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return bearer_token.BearerToken{}, errInvalidStoredFn("BearerToken %s: %w", key, err)
	}

	return actual, nil
}

// refreshTokenRepository is the RefreshToken operations reachable through
// Repository.Credential().RefreshToken().
var _ resolve.Resolver[id.ID, refresh_token.RefreshToken] = (*refreshTokenRepository)(nil)

type refreshTokenRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *refreshTokenRepository) Save(ctx context.Context, value refresh_token.RefreshToken) (refresh_token.RefreshToken, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *refreshTokenRepository) insert(ctx context.Context, value refresh_token.RefreshToken) (refresh_token.RefreshToken, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return refresh_token.RefreshToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertRefreshToken(ctx, q, this.dialect, value)
	})

	if err != nil {
		return refresh_token.RefreshToken{}, err
	}

	return value, nil
}

func (this *refreshTokenRepository) update(ctx context.Context, value refresh_token.RefreshToken) (refresh_token.RefreshToken, error) {
	if value.Id.IsZero() {
		return refresh_token.RefreshToken{}, errInvalidIdFn("RefreshToken id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return refresh_token.RefreshToken{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateRefreshToken(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return refresh_token.RefreshToken{}, errNotFoundFn("RefreshToken %s", value.Id)
	}

	if err != nil {
		return refresh_token.RefreshToken{}, err
	}

	return value, nil
}

// Get reads a RefreshToken by ID and validates it.
func (this *refreshTokenRepository) Get(ctx context.Context, key id.ID) (refresh_token.RefreshToken, error) {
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

// Resolve implements the refresh_token.Resolver interface.
func (this *refreshTokenRepository) Resolve(key id.ID) (refresh_token.RefreshToken, error) {
	return this.Get(context.Background(), key)
}

func (this *refreshTokenRepository) requireRefs(ctx context.Context, q database.Querier, value refresh_token.RefreshToken) error {
	return nil
}

// readRefreshToken reads a RefreshToken by ID and validates it.
func readRefreshToken(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (refresh_token.RefreshToken, error) {
	row, err := database.GetRefreshToken(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return refresh_token.RefreshToken{}, errNotFoundFn("RefreshToken %s", key)
	}

	if err != nil {
		return refresh_token.RefreshToken{}, err
	}

	actual := refresh_token.RefreshToken{
		Id:          row.Id,
		Value:       row.Value,
		IssuedAt:    row.IssuedAt,
		ExpiresAt:   row.ExpiresAt,
		URL:         row.URL,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return refresh_token.RefreshToken{}, errInvalidStoredFn("RefreshToken %s: %w", key, err)
	}

	return actual, nil
}

// challengeDataRepository is the ChallengeData operations reachable through
// Repository.Credential().Digital().ChallengeData().
type challengeDataRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *challengeDataRepository) Save(ctx context.Context, value challenge_question.ChallengeData) (challenge_question.ChallengeData, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *challengeDataRepository) insert(ctx context.Context, value challenge_question.ChallengeData) (challenge_question.ChallengeData, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return challenge_question.ChallengeData{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertChallengeData(ctx, q, this.dialect, value)
	})

	if err != nil {
		return challenge_question.ChallengeData{}, err
	}

	return value, nil
}

func (this *challengeDataRepository) update(ctx context.Context, value challenge_question.ChallengeData) (challenge_question.ChallengeData, error) {
	if value.Id.IsZero() {
		return challenge_question.ChallengeData{}, errInvalidIdFn("ChallengeData id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return challenge_question.ChallengeData{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateChallengeData(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return challenge_question.ChallengeData{}, errNotFoundFn("ChallengeData %s", value.Id)
	}

	if err != nil {
		return challenge_question.ChallengeData{}, err
	}

	return value, nil
}

// Get reads a ChallengeData by ID and validates it.
func (this *challengeDataRepository) Get(ctx context.Context, key id.ID) (challenge_question.ChallengeData, error) {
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
func readChallengeData(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (challenge_question.ChallengeData, error) {
	row, err := database.GetChallengeData(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return challenge_question.ChallengeData{}, errNotFoundFn("ChallengeData %s", key)
	}

	if err != nil {
		return challenge_question.ChallengeData{}, err
	}

	actual := challenge_question.ChallengeData{
		Id:          row.Id,
		Questions:   row.Questions,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return challenge_question.ChallengeData{}, errInvalidStoredFn("ChallengeData %s: %w", key, err)
	}

	return actual, nil
}

// usernamePasswordRepository is the UsernamePassword operations reachable
// through Repository.Credential().Digital().UsernamePassword().
type usernamePasswordRepository struct {
	store
}

var _ resolve.Resolver[id.ID, username_password.UsernamePassword] = (*usernamePasswordRepository)(nil)

// Save validates the model, assigns an ID when it is Nil, and writes it.
func (this *usernamePasswordRepository) Save(ctx context.Context, value username_password.UsernamePassword) (username_password.UsernamePassword, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *usernamePasswordRepository) insert(ctx context.Context, value username_password.UsernamePassword) (username_password.UsernamePassword, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return username_password.UsernamePassword{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertUsernamePassword(ctx, q, this.dialect, value)
	})

	if err != nil {
		return username_password.UsernamePassword{}, err
	}

	return value, nil
}

func (this *usernamePasswordRepository) update(ctx context.Context, value username_password.UsernamePassword) (username_password.UsernamePassword, error) {
	if value.Id.IsZero() {
		return username_password.UsernamePassword{}, errInvalidIdFn("UsernamePassword id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return username_password.UsernamePassword{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateUsernamePassword(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return username_password.UsernamePassword{}, errNotFoundFn("UsernamePassword %s", value.Id)
	}

	if err != nil {
		return username_password.UsernamePassword{}, err
	}

	return value, nil
}

// Get reads a UsernamePassword by ID, resolves its references, and validates it.
func (this *usernamePasswordRepository) Get(ctx context.Context, key id.ID) (username_password.UsernamePassword, error) {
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

// Resolve implements the username_password.Resolver interface.
func (this *usernamePasswordRepository) Resolve(key id.ID) (username_password.UsernamePassword, error) {
	return this.Get(context.Background(), key)
}

func (this *usernamePasswordRepository) requireRefs(ctx context.Context, q database.Querier, value username_password.UsernamePassword) error {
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

	return nil
}

// readUsernamePassword reads a UsernamePassword by ID, resolves its references,
// and validates it.
func readUsernamePassword(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (username_password.UsernamePassword, error) {
	row, err := database.GetUsernamePassword(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return username_password.UsernamePassword{}, errNotFoundFn("UsernamePassword %s", key)
	}

	if err != nil {
		return username_password.UsernamePassword{}, err
	}

	actual := username_password.UsernamePassword{
		Id:            row.Id,
		Username:      row.Username,
		Password:      row.Password,
		URL:           row.URL,
		Description:   row.Description,
		ChallengeData: optioner.None[challenge_question.ChallengeData](),
		BackupEmail:   optioner.None[email_address.EmailAddress](),
	}

	if row.ChallengeDataId.Defined() {
		value, err := readChallengeData(ctx, q, d, row.ChallengeDataId.Get())

		if err != nil {
			return username_password.UsernamePassword{}, err
		}

		actual.ChallengeData = optioner.Some(value)
	}

	if row.BackupEmailId.Defined() {
		value, err := readEmailAddress(ctx, q, d, row.BackupEmailId.Get())

		if err != nil {
			return username_password.UsernamePassword{}, err
		}

		actual.BackupEmail = optioner.Some(value)
	}

	if err := actual.Validate(); err != nil {
		return username_password.UsernamePassword{}, errInvalidStoredFn("UsernamePassword %s: %w", key, err)
	}

	return actual, nil
}

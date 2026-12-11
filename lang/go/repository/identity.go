package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
)

// identityProviderRepository is the IdentityProvider operations reachable through
// Repository.Identity().IdentityProvider().
var _ resolve.Resolver[id.ID, identity_provider.IdentityProvider] = (*identityProviderRepository)(nil)

type identityProviderRepository struct {
	store
}

// Save validates the model, assigns an ID when it is Nil, and writes the model
// under its ID, inserting the row when it is missing.
func (this *identityProviderRepository) Save(ctx context.Context, value identity_provider.IdentityProvider) (identity_provider.IdentityProvider, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *identityProviderRepository) insert(ctx context.Context, value identity_provider.IdentityProvider) (identity_provider.IdentityProvider, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return identity_provider.IdentityProvider{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.InsertIdentityProvider(ctx, q, this.dialect, value)
	})

	if err != nil {
		return identity_provider.IdentityProvider{}, err
	}

	return value, nil
}

func (this *identityProviderRepository) update(ctx context.Context, value identity_provider.IdentityProvider) (identity_provider.IdentityProvider, error) {
	if value.Id.IsZero() {
		return identity_provider.IdentityProvider{}, errInvalidIdFn("IdentityProvider id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return identity_provider.IdentityProvider{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpdateIdentityProvider(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return identity_provider.IdentityProvider{}, errNotFoundFn("IdentityProvider %s", value.Id)
	}

	if err != nil {
		return identity_provider.IdentityProvider{}, err
	}

	return value, nil
}

// Get reads an IdentityProvider by ID and validates it.
func (this *identityProviderRepository) Get(ctx context.Context, key id.ID) (identity_provider.IdentityProvider, error) {
	return readIdentityProvider(ctx, this.db, this.dialect, key)
}

// Delete deletes an IdentityProvider by ID.
func (this *identityProviderRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteIdentityProvider(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("IdentityProvider %s", key)
	}

	return err
}

// Load saves the embedded data set. It never deletes.
func (this *identityProviderRepository) Load(ctx context.Context) error {
	for _, value := range identity_provider.IdentityProviders {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

// Resolve returns the identity provider with the given ID.
func (this *identityProviderRepository) Resolve(key id.ID) (identity_provider.IdentityProvider, error) {
	return this.Get(context.Background(), key)
}

// readIdentityProvider reads an IdentityProvider by ID and validates it.
func readIdentityProvider(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (identity_provider.IdentityProvider, error) {
	row, err := database.GetIdentityProvider(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return identity_provider.IdentityProvider{}, errNotFoundFn("IdentityProvider %s", key)
	}

	if err != nil {
		return identity_provider.IdentityProvider{}, err
	}

	actual := identity_provider.IdentityProvider{
		Id:          row.Id,
		Name:        row.Name,
		Issuer:      row.Issuer,
		Protocols:   row.Protocols,
		MetadataURL: row.MetadataURL,
	}

	if err := actual.Validate(); err != nil {
		return identity_provider.IdentityProvider{}, errInvalidStoredFn("IdentityProvider %s: %w", key, err)
	}

	return actual, nil
}

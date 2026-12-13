package repository

// Source of truth: docs/adr/0006-repository-mirrors-package-hierarchy.md

import (
	"context"
	"errors"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/database"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
)

// -------------------------------------------------------------------------------------------------
// Pretty Good Privacy key algorithm
// -------------------------------------------------------------------------------------------------

// prettyGoodPrivacyKeyAlgorithmRepository is the PrettyGoodPrivacyKeyAlgorithm
// operations reachable through
// Repository.Credential().Digital().PrettyGoodPrivacyKeyAlgorithm().
var _ resolve.Resolver[id.ID, pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm] = (*prettyGoodPrivacyKeyAlgorithmRepository)(nil)

type prettyGoodPrivacyKeyAlgorithmRepository struct {
	store
}

// Save validates the algorithm, assigns an ID when it is zero, and writes it.
func (this *prettyGoodPrivacyKeyAlgorithmRepository) Save(ctx context.Context, value pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm) (pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpsertPrettyGoodPrivacyKeyAlgorithm(ctx, q, this.dialect, value)
	})

	if err != nil {
		return pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm{}, err
	}

	return value, nil
}

// Load writes every algorithm in the embedded data set. The IDs are fixed, so a
// second Load rewrites the same rows instead of duplicating them.
func (this *prettyGoodPrivacyKeyAlgorithmRepository) Load(ctx context.Context) error {
	for _, value := range pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithms {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

// Get reads an algorithm by ID.
func (this *prettyGoodPrivacyKeyAlgorithmRepository) Get(ctx context.Context, key id.ID) (pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm, error) {
	return readPrettyGoodPrivacyKeyAlgorithm(ctx, this.db, this.dialect, key)
}

// Delete removes an algorithm by ID.
func (this *prettyGoodPrivacyKeyAlgorithmRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeletePrettyGoodPrivacyKeyAlgorithm(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("PrettyGoodPrivacyKeyAlgorithm %s", key)
	}

	return err
}

// Resolve implements the pretty_good_privacy_key_algorithm.Resolver interface.
func (this *prettyGoodPrivacyKeyAlgorithmRepository) Resolve(key id.ID) (pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm, error) {
	return this.Get(context.Background(), key)
}

func readPrettyGoodPrivacyKeyAlgorithm(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm, error) {
	row, err := database.GetPrettyGoodPrivacyKeyAlgorithm(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm{}, errNotFoundFn("PrettyGoodPrivacyKeyAlgorithm %s", key)
	}

	if err != nil {
		return pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm{}, err
	}

	actual := pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm{
		Id:          row.Id,
		Code:        row.Code,
		Name:        row.Name,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return pretty_good_privacy_key_algorithm.PrettyGoodPrivacyKeyAlgorithm{}, errInvalidStoredFn("PrettyGoodPrivacyKeyAlgorithm %s: %w", key, err)
	}

	return actual, nil
}

// -------------------------------------------------------------------------------------------------
// Secure Shell key algorithm
// -------------------------------------------------------------------------------------------------

// secureShellKeyAlgorithmRepository is the SecureShellKeyAlgorithm operations
// reachable through Repository.Credential().Digital().SecureShellKeyAlgorithm().
var _ resolve.Resolver[id.ID, secure_shell_key_algorithm.SecureShellKeyAlgorithm] = (*secureShellKeyAlgorithmRepository)(nil)

type secureShellKeyAlgorithmRepository struct {
	store
}

// Save validates the algorithm, assigns an ID when it is zero, and writes it.
func (this *secureShellKeyAlgorithmRepository) Save(ctx context.Context, value secure_shell_key_algorithm.SecureShellKeyAlgorithm) (secure_shell_key_algorithm.SecureShellKeyAlgorithm, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return secure_shell_key_algorithm.SecureShellKeyAlgorithm{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		return database.UpsertSecureShellKeyAlgorithm(ctx, q, this.dialect, value)
	})

	if err != nil {
		return secure_shell_key_algorithm.SecureShellKeyAlgorithm{}, err
	}

	return value, nil
}

// Load writes every algorithm in the embedded data set. The IDs are fixed, so a
// second Load rewrites the same rows instead of duplicating them.
func (this *secureShellKeyAlgorithmRepository) Load(ctx context.Context) error {
	for _, value := range secure_shell_key_algorithm.SecureShellKeyAlgorithms {
		if _, err := this.Save(ctx, value); err != nil {
			return err
		}
	}

	return nil
}

// Get reads an algorithm by ID.
func (this *secureShellKeyAlgorithmRepository) Get(ctx context.Context, key id.ID) (secure_shell_key_algorithm.SecureShellKeyAlgorithm, error) {
	return readSecureShellKeyAlgorithm(ctx, this.db, this.dialect, key)
}

// Delete removes an algorithm by ID.
func (this *secureShellKeyAlgorithmRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteSecureShellKeyAlgorithm(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("SecureShellKeyAlgorithm %s", key)
	}

	return err
}

// Resolve implements the secure_shell_key_algorithm.Resolver interface.
func (this *secureShellKeyAlgorithmRepository) Resolve(key id.ID) (secure_shell_key_algorithm.SecureShellKeyAlgorithm, error) {
	return this.Get(context.Background(), key)
}

func readSecureShellKeyAlgorithm(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (secure_shell_key_algorithm.SecureShellKeyAlgorithm, error) {
	row, err := database.GetSecureShellKeyAlgorithm(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return secure_shell_key_algorithm.SecureShellKeyAlgorithm{}, errNotFoundFn("SecureShellKeyAlgorithm %s", key)
	}

	if err != nil {
		return secure_shell_key_algorithm.SecureShellKeyAlgorithm{}, err
	}

	actual := secure_shell_key_algorithm.SecureShellKeyAlgorithm{
		Id:          row.Id,
		Code:        row.Code,
		Name:        row.Name,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return secure_shell_key_algorithm.SecureShellKeyAlgorithm{}, errInvalidStoredFn("SecureShellKeyAlgorithm %s: %w", key, err)
	}

	return actual, nil
}

// -------------------------------------------------------------------------------------------------
// Pretty Good Privacy key pair
// -------------------------------------------------------------------------------------------------

// prettyGoodPrivacyKeyPairRepository is the PrettyGoodPrivacyKeyPair operations
// reachable through Repository.Credential().Digital().PrettyGoodPrivacyKeyPair().
var _ resolve.Resolver[id.ID, pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair] = (*prettyGoodPrivacyKeyPairRepository)(nil)

type prettyGoodPrivacyKeyPairRepository struct {
	store
}

// Save validates the key pair, assigns an ID when it is zero, and writes it.
func (this *prettyGoodPrivacyKeyPairRepository) Save(ctx context.Context, value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair) (pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *prettyGoodPrivacyKeyPairRepository) insert(ctx context.Context, value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair) (pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertPrettyGoodPrivacyKeyPair(ctx, q, this.dialect, value)
	})

	if err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, err
	}

	return value, nil
}

func (this *prettyGoodPrivacyKeyPairRepository) update(ctx context.Context, value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair) (pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair, error) {
	if value.Id.IsZero() {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, errInvalidIdFn("PrettyGoodPrivacyKeyPair id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdatePrettyGoodPrivacyKeyPair(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, errNotFoundFn("PrettyGoodPrivacyKeyPair %s", value.Id)
	}

	if err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, err
	}

	return value, nil
}

// Get reads a key pair by ID, resolving its algorithm.
func (this *prettyGoodPrivacyKeyPairRepository) Get(ctx context.Context, key id.ID) (pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair, error) {
	return readPrettyGoodPrivacyKeyPair(ctx, this.db, this.dialect, key)
}

// Delete removes a key pair by ID.
func (this *prettyGoodPrivacyKeyPairRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeletePrettyGoodPrivacyKeyPair(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("PrettyGoodPrivacyKeyPair %s", key)
	}

	return err
}

// Resolve implements the pretty_good_privacy_key_pair.Resolver interface.
func (this *prettyGoodPrivacyKeyPairRepository) Resolve(key id.ID) (pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair, error) {
	return this.Get(context.Background(), key)
}

func (this *prettyGoodPrivacyKeyPairRepository) requireRefs(ctx context.Context, q database.Querier, value pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair) error {
	if _, err := database.GetPrettyGoodPrivacyKeyAlgorithm(ctx, q, this.dialect, value.Algorithm.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("PrettyGoodPrivacyKeyAlgorithm %s", value.Algorithm.Id)
		}

		return err
	}

	return nil
}

func readPrettyGoodPrivacyKeyPair(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair, error) {
	row, err := database.GetPrettyGoodPrivacyKeyPair(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, errNotFoundFn("PrettyGoodPrivacyKeyPair %s", key)
	}

	if err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, err
	}

	algorithm, err := readPrettyGoodPrivacyKeyAlgorithm(ctx, q, d, row.AlgorithmId)

	if err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, err
	}

	actual := pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{
		Id:          row.Id,
		Algorithm:   algorithm,
		PublicKey:   row.PublicKey,
		PrivateKey:  row.PrivateKey,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return pretty_good_privacy_key_pair.PrettyGoodPrivacyKeyPair{}, errInvalidStoredFn("PrettyGoodPrivacyKeyPair %s: %w", key, err)
	}

	return actual, nil
}

// -------------------------------------------------------------------------------------------------
// Secure Shell key pair
// -------------------------------------------------------------------------------------------------

// secureShellKeyPairRepository is the SecureShellKeyPair operations reachable
// through Repository.Credential().Digital().SecureShellKeyPair().
var _ resolve.Resolver[id.ID, secure_shell_key_pair.SecureShellKeyPair] = (*secureShellKeyPairRepository)(nil)

type secureShellKeyPairRepository struct {
	store
}

// Save validates the key pair, assigns an ID when it is zero, and writes it.
func (this *secureShellKeyPairRepository) Save(ctx context.Context, value secure_shell_key_pair.SecureShellKeyPair) (secure_shell_key_pair.SecureShellKeyPair, error) {
	if value.Id.IsZero() {
		return this.insert(ctx, value)
	}

	saved, err := this.update(ctx, value)

	if errors.Is(err, ErrNotFound) {
		return this.insert(ctx, value)
	}

	return saved, err
}

func (this *secureShellKeyPairRepository) insert(ctx context.Context, value secure_shell_key_pair.SecureShellKeyPair) (secure_shell_key_pair.SecureShellKeyPair, error) {
	if value.Id.IsZero() {
		value.Id = id.Random()
	}

	if err := value.Validate(); err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.InsertSecureShellKeyPair(ctx, q, this.dialect, value)
	})

	if err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, err
	}

	return value, nil
}

func (this *secureShellKeyPairRepository) update(ctx context.Context, value secure_shell_key_pair.SecureShellKeyPair) (secure_shell_key_pair.SecureShellKeyPair, error) {
	if value.Id.IsZero() {
		return secure_shell_key_pair.SecureShellKeyPair{}, errInvalidIdFn("SecureShellKeyPair id is not assigned")
	}

	if err := value.Validate(); err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, err
	}

	err := this.withTx(ctx, func(q database.Querier) error {
		if err := this.requireRefs(ctx, q, value); err != nil {
			return err
		}

		return database.UpdateSecureShellKeyPair(ctx, q, this.dialect, value)
	})

	if errors.Is(err, database.ErrNotFound) {
		return secure_shell_key_pair.SecureShellKeyPair{}, errNotFoundFn("SecureShellKeyPair %s", value.Id)
	}

	if err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, err
	}

	return value, nil
}

// Get reads a key pair by ID, resolving its algorithm.
func (this *secureShellKeyPairRepository) Get(ctx context.Context, key id.ID) (secure_shell_key_pair.SecureShellKeyPair, error) {
	return readSecureShellKeyPair(ctx, this.db, this.dialect, key)
}

// Delete removes a key pair by ID.
func (this *secureShellKeyPairRepository) Delete(ctx context.Context, key id.ID) error {
	err := this.withTx(ctx, func(q database.Querier) error {
		return database.DeleteSecureShellKeyPair(ctx, q, this.dialect, key)
	})

	if errors.Is(err, database.ErrNotFound) {
		return errNotFoundFn("SecureShellKeyPair %s", key)
	}

	return err
}

// Resolve implements the secure_shell_key_pair.Resolver interface.
func (this *secureShellKeyPairRepository) Resolve(key id.ID) (secure_shell_key_pair.SecureShellKeyPair, error) {
	return this.Get(context.Background(), key)
}

func (this *secureShellKeyPairRepository) requireRefs(ctx context.Context, q database.Querier, value secure_shell_key_pair.SecureShellKeyPair) error {
	if _, err := database.GetSecureShellKeyAlgorithm(ctx, q, this.dialect, value.Algorithm.Id); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return errNotFoundFn("SecureShellKeyAlgorithm %s", value.Algorithm.Id)
		}

		return err
	}

	return nil
}

func readSecureShellKeyPair(ctx context.Context, q database.Querier, d database.Dialect, key id.ID) (secure_shell_key_pair.SecureShellKeyPair, error) {
	row, err := database.GetSecureShellKeyPair(ctx, q, d, key)

	if errors.Is(err, database.ErrNotFound) {
		return secure_shell_key_pair.SecureShellKeyPair{}, errNotFoundFn("SecureShellKeyPair %s", key)
	}

	if err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, err
	}

	algorithm, err := readSecureShellKeyAlgorithm(ctx, q, d, row.AlgorithmId)

	if err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, err
	}

	actual := secure_shell_key_pair.SecureShellKeyPair{
		Id:          row.Id,
		Algorithm:   algorithm,
		PublicKey:   row.PublicKey,
		PrivateKey:  row.PrivateKey,
		Description: row.Description,
	}

	if err := actual.Validate(); err != nil {
		return secure_shell_key_pair.SecureShellKeyPair{}, errInvalidStoredFn("SecureShellKeyPair %s: %w", key, err)
	}

	return actual, nil
}

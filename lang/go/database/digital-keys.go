package database

// Source of truth: docs/global-notes/sql.md,
// canonical-entities/docs/canonical/credential/digital/ (the four documents this
// file stores)

import (
	"context"
	"database/sql"

	pgpalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-algorithm"
	pgpkeypair "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/pretty-good-privacy-key-pair"
	sshalgorithm "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-algorithm"
	sshkeypair "github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/secure-shell-key-pair"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// The four digital-key tables. Each algorithm table holds one code set; each key
// pair table references its algorithm by rowid.
const (
	pgpAlgorithmTable = "pretty_good_privacy_key_algorithm"
	pgpKeyPairTable   = "pretty_good_privacy_key_pair"
	sshAlgorithmTable = "secure_shell_key_algorithm"
	sshKeyPairTable   = "secure_shell_key_pair"
)

// -------------------------------------------------------------------------------------------------
// Pretty Good Privacy key algorithm
// -------------------------------------------------------------------------------------------------

// CreatePrettyGoodPrivacyKeyAlgorithmTables creates the table holding
// PrettyGoodPrivacyKeyAlgorithm rows.
func CreatePrettyGoodPrivacyKeyAlgorithmTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, pgpAlgorithmTable, []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn},
		{Name: "description", Kind: TextColumn},
	}, nil)
}

// InsertPrettyGoodPrivacyKeyAlgorithm writes an algorithm. The caller must
// supply an ID.
func InsertPrettyGoodPrivacyKeyAlgorithm(ctx context.Context, q Querier, d Dialect, value pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm) error {
	if err := requireId(value.Id, "pretty good privacy key algorithm id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, pgpAlgorithmTable,
		[]string{"id", "code", "name", "description"},
		[]any{value.Id.String(), value.Code, stringValue(value.Name), descriptionValue(value.Description)})
}

// UpdatePrettyGoodPrivacyKeyAlgorithm rewrites an algorithm by ID.
func UpdatePrettyGoodPrivacyKeyAlgorithm(ctx context.Context, q Querier, d Dialect, value pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm) error {
	if err := requireId(value.Id, "pretty good privacy key algorithm id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, pgpAlgorithmTable, value.Id,
		[]string{"code", "name", "description"},
		[]any{value.Code, stringValue(value.Name), descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertPrettyGoodPrivacyKeyAlgorithm writes an algorithm by ID, inserting it
// when the row is missing.
func UpsertPrettyGoodPrivacyKeyAlgorithm(ctx context.Context, q Querier, d Dialect, value pgpalgorithm.PrettyGoodPrivacyKeyAlgorithm) error {
	if err := requireId(value.Id, "pretty good privacy key algorithm id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, pgpAlgorithmTable,
		[]string{"id", "code", "name", "description"},
		[]any{value.Id.String(), value.Code, stringValue(value.Name), descriptionValue(value.Description)},
		[]string{"code", "name", "description"})
}

// PrettyGoodPrivacyKeyAlgorithmRow is an algorithm as stored.
type PrettyGoodPrivacyKeyAlgorithmRow struct {
	Id          id.ID
	Code        string
	Name        optioner.Option[string]
	Description optioner.Option[description.Description]
}

// GetPrettyGoodPrivacyKeyAlgorithm reads an algorithm by ID.
func GetPrettyGoodPrivacyKeyAlgorithm(ctx context.Context, q Querier, d Dialect, key id.ID) (PrettyGoodPrivacyKeyAlgorithmRow, error) {
	var code, name, remarks sql.NullString

	found, err := selectRefColumns(ctx, q, d, pgpAlgorithmTable, key,
		[]string{"code", "name", "description"}, nil,
		&code, &name, &remarks)

	if err != nil {
		return PrettyGoodPrivacyKeyAlgorithmRow{}, err
	}

	if !found {
		return PrettyGoodPrivacyKeyAlgorithmRow{}, ErrNotFound
	}

	return PrettyGoodPrivacyKeyAlgorithmRow{
		Id:          key,
		Code:        code.String,
		Name:        stringOption(name),
		Description: descriptionOption(remarks),
	}, nil
}

// DeletePrettyGoodPrivacyKeyAlgorithm deletes an algorithm by ID.
func DeletePrettyGoodPrivacyKeyAlgorithm(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, pgpAlgorithmTable, key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// -------------------------------------------------------------------------------------------------
// Secure Shell key algorithm
// -------------------------------------------------------------------------------------------------

// CreateSecureShellKeyAlgorithmTables creates the table holding
// SecureShellKeyAlgorithm rows.
func CreateSecureShellKeyAlgorithmTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, sshAlgorithmTable, []Column{
		{Name: "code", Kind: TextColumn, NotNull: true},
		{Name: "name", Kind: TextColumn},
		{Name: "description", Kind: TextColumn},
	}, nil)
}

// InsertSecureShellKeyAlgorithm writes an algorithm. The caller must supply an
// ID.
func InsertSecureShellKeyAlgorithm(ctx context.Context, q Querier, d Dialect, value sshalgorithm.SecureShellKeyAlgorithm) error {
	if err := requireId(value.Id, "secure shell key algorithm id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, sshAlgorithmTable,
		[]string{"id", "code", "name", "description"},
		[]any{value.Id.String(), value.Code, stringValue(value.Name), descriptionValue(value.Description)})
}

// UpdateSecureShellKeyAlgorithm rewrites an algorithm by ID.
func UpdateSecureShellKeyAlgorithm(ctx context.Context, q Querier, d Dialect, value sshalgorithm.SecureShellKeyAlgorithm) error {
	if err := requireId(value.Id, "secure shell key algorithm id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, sshAlgorithmTable, value.Id,
		[]string{"code", "name", "description"},
		[]any{value.Code, stringValue(value.Name), descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertSecureShellKeyAlgorithm writes an algorithm by ID, inserting it when the
// row is missing.
func UpsertSecureShellKeyAlgorithm(ctx context.Context, q Querier, d Dialect, value sshalgorithm.SecureShellKeyAlgorithm) error {
	if err := requireId(value.Id, "secure shell key algorithm id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, sshAlgorithmTable,
		[]string{"id", "code", "name", "description"},
		[]any{value.Id.String(), value.Code, stringValue(value.Name), descriptionValue(value.Description)},
		[]string{"code", "name", "description"})
}

// SecureShellKeyAlgorithmRow is an algorithm as stored.
type SecureShellKeyAlgorithmRow struct {
	Id          id.ID
	Code        string
	Name        optioner.Option[string]
	Description optioner.Option[description.Description]
}

// GetSecureShellKeyAlgorithm reads an algorithm by ID.
func GetSecureShellKeyAlgorithm(ctx context.Context, q Querier, d Dialect, key id.ID) (SecureShellKeyAlgorithmRow, error) {
	var code, name, remarks sql.NullString

	found, err := selectRefColumns(ctx, q, d, sshAlgorithmTable, key,
		[]string{"code", "name", "description"}, nil,
		&code, &name, &remarks)

	if err != nil {
		return SecureShellKeyAlgorithmRow{}, err
	}

	if !found {
		return SecureShellKeyAlgorithmRow{}, ErrNotFound
	}

	return SecureShellKeyAlgorithmRow{
		Id:          key,
		Code:        code.String,
		Name:        stringOption(name),
		Description: descriptionOption(remarks),
	}, nil
}

// DeleteSecureShellKeyAlgorithm deletes an algorithm by ID.
func DeleteSecureShellKeyAlgorithm(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, sshAlgorithmTable, key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// -------------------------------------------------------------------------------------------------
// Pretty Good Privacy key pair
// -------------------------------------------------------------------------------------------------

// CreatePrettyGoodPrivacyKeyPairTables creates the table holding
// PrettyGoodPrivacyKeyPair rows.
func CreatePrettyGoodPrivacyKeyPairTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, pgpKeyPairTable, []Column{
		{Name: "algorithm_rowid", Kind: ReferenceColumn, Target: pgpAlgorithmTable, NotNull: true},
		{Name: "public_key", Kind: TextColumn, NotNull: true},
		{Name: "private_key", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: TextColumn},
	}, nil)
}

// InsertPrettyGoodPrivacyKeyPair writes a key pair. The caller must supply an ID
// and the algorithm must already be stored.
func InsertPrettyGoodPrivacyKeyPair(ctx context.Context, q Querier, d Dialect, value pgpkeypair.PrettyGoodPrivacyKeyPair) error {
	if err := requireId(value.Id, "pretty good privacy key pair id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, pgpKeyPairTable,
		[]string{"id", "algorithm_rowid", "public_key", "private_key", "description"},
		[]any{value.Id.String(), reference(pgpAlgorithmTable, value.Algorithm.Id), value.PublicKey, value.PrivateKey, descriptionValue(value.Description)})
}

// UpdatePrettyGoodPrivacyKeyPair rewrites a key pair by ID.
func UpdatePrettyGoodPrivacyKeyPair(ctx context.Context, q Querier, d Dialect, value pgpkeypair.PrettyGoodPrivacyKeyPair) error {
	if err := requireId(value.Id, "pretty good privacy key pair id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, pgpKeyPairTable, value.Id,
		[]string{"algorithm_rowid", "public_key", "private_key", "description"},
		[]any{reference(pgpAlgorithmTable, value.Algorithm.Id), value.PublicKey, value.PrivateKey, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertPrettyGoodPrivacyKeyPair writes a key pair by ID, inserting it when the
// row is missing.
func UpsertPrettyGoodPrivacyKeyPair(ctx context.Context, q Querier, d Dialect, value pgpkeypair.PrettyGoodPrivacyKeyPair) error {
	if err := requireId(value.Id, "pretty good privacy key pair id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, pgpKeyPairTable,
		[]string{"id", "algorithm_rowid", "public_key", "private_key", "description"},
		[]any{value.Id.String(), reference(pgpAlgorithmTable, value.Algorithm.Id), value.PublicKey, value.PrivateKey, descriptionValue(value.Description)},
		[]string{"algorithm_rowid", "public_key", "private_key", "description"})
}

// PrettyGoodPrivacyKeyPairRow is a key pair as stored, with its algorithm as an
// ID.
type PrettyGoodPrivacyKeyPairRow struct {
	Id          id.ID
	AlgorithmId id.ID
	PublicKey   string
	PrivateKey  string
	Description optioner.Option[description.Description]
}

// GetPrettyGoodPrivacyKeyPair reads a key pair by ID.
func GetPrettyGoodPrivacyKeyPair(ctx context.Context, q Querier, d Dialect, key id.ID) (PrettyGoodPrivacyKeyPairRow, error) {
	var algorithmRaw string
	var publicKey, privateKey string
	var remarks sql.NullString

	found, err := selectRefColumns(ctx, q, d, pgpKeyPairTable, key,
		[]string{"public_key", "private_key", "description"},
		[]RefColumn{{Column: "algorithm_rowid", Target: pgpAlgorithmTable}},
		&publicKey, &privateKey, &remarks, &algorithmRaw)

	if err != nil {
		return PrettyGoodPrivacyKeyPairRow{}, err
	}

	if !found {
		return PrettyGoodPrivacyKeyPairRow{}, ErrNotFound
	}

	return PrettyGoodPrivacyKeyPairRow{
		Id:          key,
		AlgorithmId: mustId(algorithmRaw),
		PublicKey:   publicKey,
		PrivateKey:  privateKey,
		Description: descriptionOption(remarks),
	}, nil
}

// DeletePrettyGoodPrivacyKeyPair deletes a key pair by ID.
func DeletePrettyGoodPrivacyKeyPair(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, pgpKeyPairTable, key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// -------------------------------------------------------------------------------------------------
// Secure Shell key pair
// -------------------------------------------------------------------------------------------------

// CreateSecureShellKeyPairTables creates the table holding SecureShellKeyPair
// rows.
func CreateSecureShellKeyPairTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, sshKeyPairTable, []Column{
		{Name: "algorithm_rowid", Kind: ReferenceColumn, Target: sshAlgorithmTable, NotNull: true},
		{Name: "public_key", Kind: TextColumn, NotNull: true},
		{Name: "private_key", Kind: TextColumn, NotNull: true},
		{Name: "description", Kind: TextColumn},
	}, nil)
}

// InsertSecureShellKeyPair writes a key pair. The caller must supply an ID and
// the algorithm must already be stored.
func InsertSecureShellKeyPair(ctx context.Context, q Querier, d Dialect, value sshkeypair.SecureShellKeyPair) error {
	if err := requireId(value.Id, "secure shell key pair id"); err != nil {
		return err
	}

	return insertColumns(ctx, q, d, sshKeyPairTable,
		[]string{"id", "algorithm_rowid", "public_key", "private_key", "description"},
		[]any{value.Id.String(), reference(sshAlgorithmTable, value.Algorithm.Id), value.PublicKey, value.PrivateKey, descriptionValue(value.Description)})
}

// UpdateSecureShellKeyPair rewrites a key pair by ID.
func UpdateSecureShellKeyPair(ctx context.Context, q Querier, d Dialect, value sshkeypair.SecureShellKeyPair) error {
	if err := requireId(value.Id, "secure shell key pair id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, sshKeyPairTable, value.Id,
		[]string{"algorithm_rowid", "public_key", "private_key", "description"},
		[]any{reference(sshAlgorithmTable, value.Algorithm.Id), value.PublicKey, value.PrivateKey, descriptionValue(value.Description)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// UpsertSecureShellKeyPair writes a key pair by ID, inserting it when the row is
// missing.
func UpsertSecureShellKeyPair(ctx context.Context, q Querier, d Dialect, value sshkeypair.SecureShellKeyPair) error {
	if err := requireId(value.Id, "secure shell key pair id"); err != nil {
		return err
	}

	return upsertColumns(ctx, q, d, sshKeyPairTable,
		[]string{"id", "algorithm_rowid", "public_key", "private_key", "description"},
		[]any{value.Id.String(), reference(sshAlgorithmTable, value.Algorithm.Id), value.PublicKey, value.PrivateKey, descriptionValue(value.Description)},
		[]string{"algorithm_rowid", "public_key", "private_key", "description"})
}

// SecureShellKeyPairRow is a key pair as stored, with its algorithm as an ID.
type SecureShellKeyPairRow struct {
	Id          id.ID
	AlgorithmId id.ID
	PublicKey   string
	PrivateKey  string
	Description optioner.Option[description.Description]
}

// GetSecureShellKeyPair reads a key pair by ID.
func GetSecureShellKeyPair(ctx context.Context, q Querier, d Dialect, key id.ID) (SecureShellKeyPairRow, error) {
	var algorithmRaw string
	var publicKey, privateKey string
	var remarks sql.NullString

	found, err := selectRefColumns(ctx, q, d, sshKeyPairTable, key,
		[]string{"public_key", "private_key", "description"},
		[]RefColumn{{Column: "algorithm_rowid", Target: sshAlgorithmTable}},
		&publicKey, &privateKey, &remarks, &algorithmRaw)

	if err != nil {
		return SecureShellKeyPairRow{}, err
	}

	if !found {
		return SecureShellKeyPairRow{}, ErrNotFound
	}

	return SecureShellKeyPairRow{
		Id:          key,
		AlgorithmId: mustId(algorithmRaw),
		PublicKey:   publicKey,
		PrivateKey:  privateKey,
		Description: descriptionOption(remarks),
	}, nil
}

// DeleteSecureShellKeyPair deletes a key pair by ID.
func DeleteSecureShellKeyPair(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, sshKeyPairTable, key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// optioner.Option[description.Description] and optioner.Option[string] are the stored forms of the two
// optional fields these tables hold. They alias the model types so the row
// structs read the same way as the models.

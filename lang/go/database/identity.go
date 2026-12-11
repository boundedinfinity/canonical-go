package database

// Source of truth: docs/global-notes/sql.md

import (
	"context"
	"database/sql"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/identity/identity-provider"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// uriValue returns the string form of an optional URI.
func uriValue(value optioner.Option[id.URI]) any {
	if !value.Defined() {
		return nil
	}

	return value.Get().String()
}

// uriOption returns an optional URI read from a column.
func uriOption(value sql.NullString) optioner.Option[id.URI] {
	if !value.Valid {
		return optioner.None[id.URI]()
	}

	parsed, err := id.ParseURI(value.String)

	if err != nil {
		panic(err)
	}

	return optioner.Some(parsed)
}

// urlValue returns the string form of an optional URL.
func urlValue(value optioner.Option[url.URL]) any {
	if !value.Defined() {
		return nil
	}

	return value.Get().String()
}

// urlOption returns an optional URL read from a column.
func urlOption(value sql.NullString) optioner.Option[url.URL] {
	if !value.Valid {
		return optioner.None[url.URL]()
	}

	parsed, err := url.Parse(value.String)

	if err != nil {
		panic(err)
	}

	return optioner.Some(parsed)
}

// CreateIdentityProviderTables creates the table holding IdentityProvider rows
// and its child tables.
func CreateIdentityProviderTables(ctx context.Context, q Querier, d Dialect) error {
	return createEntityTables(ctx, q, d, "identity_provider", []Column{
		{Name: "name", Kind: TextColumn, NotNull: true},
		{Name: "issuer", Kind: TextColumn},
		{Name: "metadata_url", Kind: TextColumn},
	}, []Child{
		{Name: "protocols", Kind: ChildStrings},
	})
}

// InsertIdentityProvider writes an IdentityProvider. The caller must supply an
// ID.
func InsertIdentityProvider(ctx context.Context, q Querier, d Dialect, value identity_provider.IdentityProvider) error {
	if err := requireId(value.Id, "identity_provider id"); err != nil {
		return err
	}

	if err := insertColumns(ctx, q, d, "identity_provider", []string{"id", "name", "issuer", "metadata_url"}, []any{value.Id.String(), value.Name, uriValue(value.Issuer), urlValue(value.MetadataURL)}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "identity_provider", value.Id)

	if err != nil {
		return err
	}

	return replaceChildStrings(ctx, q, d, "identity_provider__protocols", rowid, value.Protocols)
}

// UpdateIdentityProvider rewrites an IdentityProvider by ID, replacing its child
// rows.
func UpdateIdentityProvider(ctx context.Context, q Querier, d Dialect, value identity_provider.IdentityProvider) error {
	if err := requireId(value.Id, "identity_provider id"); err != nil {
		return err
	}

	affected, err := updateColumns(ctx, q, d, "identity_provider", value.Id, []string{"name", "issuer", "metadata_url"}, []any{value.Name, uriValue(value.Issuer), urlValue(value.MetadataURL)})

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	rowid, err := entityRowid(ctx, q, d, "identity_provider", value.Id)

	if err != nil {
		return err
	}

	return replaceChildStrings(ctx, q, d, "identity_provider__protocols", rowid, value.Protocols)
}

// UpsertIdentityProvider writes an IdentityProvider by ID, inserting it when the
// row is missing.
func UpsertIdentityProvider(ctx context.Context, q Querier, d Dialect, value identity_provider.IdentityProvider) error {
	if err := requireId(value.Id, "identity_provider id"); err != nil {
		return err
	}

	if err := upsertColumns(ctx, q, d, "identity_provider", []string{"id", "name", "issuer", "metadata_url"}, []any{value.Id.String(), value.Name, uriValue(value.Issuer), urlValue(value.MetadataURL)}, []string{"name", "issuer", "metadata_url"}); err != nil {
		return err
	}

	rowid, err := entityRowid(ctx, q, d, "identity_provider", value.Id)

	if err != nil {
		return err
	}

	return replaceChildStrings(ctx, q, d, "identity_provider__protocols", rowid, value.Protocols)
}

// IdentityProviderRow is an IdentityProvider as stored.
type IdentityProviderRow struct {
	Id          id.ID
	Name        string
	Issuer      optioner.Option[id.URI]
	Protocols   optioner.Option[[]string]
	MetadataURL optioner.Option[url.URL]
}

// GetIdentityProvider reads an IdentityProvider's own values and protocols by
// ID.
func GetIdentityProvider(ctx context.Context, q Querier, d Dialect, key id.ID) (IdentityProviderRow, error) {
	var nameVar string
	var issuerVar sql.NullString
	var metadataUrlVar sql.NullString

	found, err := selectColumns(ctx, q, d, "identity_provider", key, []string{"name", "issuer", "metadata_url"}, &nameVar, &issuerVar, &metadataUrlVar)

	if err != nil {
		return IdentityProviderRow{}, err
	}

	if !found {
		return IdentityProviderRow{}, ErrNotFound
	}

	actual := IdentityProviderRow{
		Id:          key,
		Name:        nameVar,
		Issuer:      uriOption(issuerVar),
		MetadataURL: urlOption(metadataUrlVar),
	}

	quotedProtocols, err := d.Quote("identity_provider__protocols")

	if err != nil {
		return IdentityProviderRow{}, err
	}

	protocols, err := childStrings(ctx, q, d, quotedProtocols, "identity_provider", key)

	if err != nil {
		return IdentityProviderRow{}, err
	}

	actual.Protocols = protocols

	return actual, nil
}

// DeleteIdentityProvider deletes an IdentityProvider by ID. Its children
// cascade.
func DeleteIdentityProvider(ctx context.Context, q Querier, d Dialect, key id.ID) error {
	affected, err := deleteRow(ctx, q, d, "identity_provider", key)

	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

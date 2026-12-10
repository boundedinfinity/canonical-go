// Package accesstoken implements the Access Token entity.
//
// Source of truth: canonical-entities/docs/credential/digital/access-token.md
package accesstoken

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	valueValidation  = validation.String[string]("value").Min(1)
	scopeValidation  = validation.String[string]("").Min(1).Max(100)
	scopesValidation = validation.Slice[string]("scopes").Min(1).Each(scopeValidation)
	labelsValidation = validation.Slice[label.Label]("labels").Min(1)

	// ErrInvalid is wrapped by every AccessToken validation error.
	ErrInvalid     = errorer.New("invalid access token")
	ErrId          = id.ErrInvalid
	ErrValue       = errorer.New("value")
	ErrIssuedAt    = errorer.New("issued-at")
	ErrExpiresAt   = errorer.New("expires-at")
	ErrScopes      = errorer.New("scopes")
	ErrUrl         = errorer.New("url")
	ErrDescription = errorer.New("description")
	ErrLabels      = errorer.New("labels")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errValueFn       = errorer.Func(ErrInvalid, ErrValue)
	errIssuedAtFn    = errorer.Func(ErrInvalid, ErrIssuedAt)
	errExpiresAtFn   = errorer.Func(ErrInvalid, ErrExpiresAt)
	errScopesFn      = errorer.Func(ErrInvalid, ErrScopes)
	errUrlFn         = errorer.Func(ErrInvalid, ErrUrl)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
	errLabelsFn      = errorer.Func(ErrInvalid, ErrLabels)
)

// AccessToken is a token that lets a client call a resource server's API, e.g.
// an OAuth 2.0 access token.
type AccessToken struct {
	Id          id.ID                                    `json:"id"`
	Value       string                                   `json:"value"`
	IssuedAt    optioner.Option[time.DateTime]           `json:"issued-at,omitzero"`
	ExpiresAt   optioner.Option[time.DateTime]           `json:"expires-at,omitzero"`
	Scopes      optioner.Option[[]string]                `json:"scopes,omitzero"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]label.Label]           `json:"labels,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. When both times are
// present, Expires At must be after Issued At.
func (this AccessToken) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := valueValidation.Validate(this.Value); err != nil {
		errs = append(errs, errValueFn("%w", err))
	}

	if this.IssuedAt.Defined() {
		if err := this.IssuedAt.Get().Validate(); err != nil {
			errs = append(errs, errIssuedAtFn("%w", err))
		}
	}

	if this.ExpiresAt.Defined() {
		if err := this.ExpiresAt.Get().Validate(); err != nil {
			errs = append(errs, errExpiresAtFn("%w", err))
		}
	}

	if this.IssuedAt.Defined() && this.ExpiresAt.Defined() && this.ExpiresAt.Get().Compare(this.IssuedAt.Get()) <= 0 {
		errs = append(errs, errExpiresAtFn("expires-at must be after issued-at"))
	}

	if this.Scopes.Defined() {
		if err := scopesValidation.Validate(this.Scopes.Get()); err != nil {
			errs = append(errs, errScopesFn("%w", err))
		}
	}

	if this.URL.Defined() {
		if err := this.URL.Get().Validate(); err != nil {
			errs = append(errs, errUrlFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	if this.Labels.Defined() {
		labels := this.Labels.Get()

		if err := labelsValidation.Validate(labels); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, l := range labels {
			if err := l.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[l.Id]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[l.Id] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AccessToken) MarshalJSON() ([]byte, error) {
	type alias AccessToken
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AccessToken. The receiver is unchanged on error or JSON null.
func (this *AccessToken) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AccessToken
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := AccessToken(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated AccessToken with a new ID.
func New(value string, issuedAt, expiresAt optioner.Option[time.DateTime], scopes []string, pageUrl optioner.Option[url.URL], desc string, labels []label.Label) (AccessToken, error) {
	return Create(id.Random(), value, issuedAt, expiresAt, scopes, pageUrl, desc, labels)
}

// Create returns a validated AccessToken with the given ID. An empty
// description is treated as not present.
func Create(identifier id.ID, value string, issuedAt, expiresAt optioner.Option[time.DateTime], scopes []string, pageUrl optioner.Option[url.URL], desc string, labels []label.Label) (AccessToken, error) {
	token := AccessToken{
		Id:          identifier,
		Value:       value,
		IssuedAt:    issuedAt,
		ExpiresAt:   expiresAt,
		Scopes:      optioner.OfSlice(scopes),
		URL:         pageUrl,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Labels:      optioner.OfSlice(labels),
	}

	if err := token.Validate(); err != nil {
		return AccessToken{}, err
	}

	return token, nil
}

// MustNew is like New but panics if the AccessToken is invalid.
func MustNew(value string, issuedAt, expiresAt optioner.Option[time.DateTime], scopes []string, pageUrl optioner.Option[url.URL], desc string, labels []label.Label) AccessToken {
	token, err := New(value, issuedAt, expiresAt, scopes, pageUrl, desc, labels)

	if err != nil {
		panic(err)
	}

	return token
}

// MustCreate is like Create but panics if the AccessToken is invalid.
func MustCreate(identifier id.ID, value string, issuedAt, expiresAt optioner.Option[time.DateTime], scopes []string, pageUrl optioner.Option[url.URL], desc string, labels []label.Label) AccessToken {
	token, err := Create(identifier, value, issuedAt, expiresAt, scopes, pageUrl, desc, labels)

	if err != nil {
		panic(err)
	}

	return token
}

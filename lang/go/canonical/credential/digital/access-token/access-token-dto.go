package accesstoken

// Source of truth: canonical-entities/docs/credential/digital/access-token.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var labelIdValidation = validation.Slice[id.ID]("labels").Min(1)

// AccessTokenDto is the data transfer object for AccessToken. Labels holds the
// IDs of the label.Label records instead of the records. Issued At, Expires At
// and URL are values, so they are copied as-is.
type AccessTokenDto struct {
	Id          id.ID                                    `json:"id"`
	Value       string                                   `json:"value"`
	IssuedAt    optioner.Option[time.DateTime]           `json:"issued-at,omitzero"`
	ExpiresAt   optioner.Option[time.DateTime]           `json:"expires-at,omitzero"`
	Scopes      optioner.Option[[]string]                `json:"scopes,omitzero"`
	URL         optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the AccessToken rules, with Labels checked as IDs.
func (this AccessTokenDto) Validate() error {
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

		if err := labelIdValidation.Validate(labels); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, labelId := range labels {
			if err := labelId.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[labelId]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[labelId] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AccessTokenDto) MarshalJSON() ([]byte, error) {
	type alias AccessTokenDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AccessTokenDto. The receiver is unchanged on error or JSON null.
func (this *AccessTokenDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AccessTokenDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AccessTokenDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Labels and returns the validated AccessToken.
func (this AccessTokenDto) ToModel(labels Resolver[id.ID, label.Label]) (AccessToken, error) {
	if err := this.Validate(); err != nil {
		return AccessToken{}, err
	}

	resolved, err := resolveOptionAll(labels, this.Labels)

	if err != nil {
		return AccessToken{}, fmt.Errorf("labels %w", err)
	}

	token := AccessToken{
		Id:          this.Id,
		Value:       this.Value,
		IssuedAt:    this.IssuedAt,
		ExpiresAt:   this.ExpiresAt,
		Scopes:      this.Scopes,
		URL:         this.URL,
		Description: this.Description,
		Labels:      resolved,
	}

	if err := token.Validate(); err != nil {
		return AccessToken{}, err
	}

	return token, nil
}

// ToDto returns the AccessTokenDto for this AccessToken.
func (this AccessToken) ToDto() AccessTokenDto {
	return AccessTokenDto{
		Id:          this.Id,
		Value:       this.Value,
		IssuedAt:    this.IssuedAt,
		ExpiresAt:   this.ExpiresAt,
		Scopes:      this.Scopes,
		URL:         this.URL,
		Description: this.Description,
		Labels:      optioner.Map(this.Labels, func(l []label.Label) []id.ID { return labelIds(l) }),
	}
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}

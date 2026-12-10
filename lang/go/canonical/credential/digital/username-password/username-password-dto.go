package usernamepassword

// Source of truth: canonical-entities/docs/credential/digital/username-password.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-data"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var labelIdValidation = validation.Slice[id.ID]("labels").Min(1)

// UsernamePasswordDto is the data transfer object for UsernamePassword.
// ChallengeData, BackupEmail and Labels hold the IDs of the records instead of
// the records.
type UsernamePasswordDto struct {
	Id            id.ID                                    `json:"id"`
	Username      string                                   `json:"username"`
	Password      string                                   `json:"password"`
	ChallengeData optioner.Option[id.ID]                   `json:"challenge-data,omitzero"`
	BackupEmail   optioner.Option[id.ID]                   `json:"backup-email,omitzero"`
	URL           optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description   optioner.Option[description.Description] `json:"description,omitzero"`
	Labels        optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the UsernamePassword rules, with the references checked as
// IDs. A failure on Password never repeats the value.
func (this UsernamePasswordDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := usernameValidation.Validate(this.Username); err != nil {
		errs = append(errs, errUsernameFn("%w", err))
	}

	if err := passwordValidation.Validate(this.Password); err != nil {
		errs = append(errs, errPasswordFn("password must be between 1 and 1024 characters"))
	}

	if this.ChallengeData.Defined() {
		if err := this.ChallengeData.Get().Validate(); err != nil {
			errs = append(errs, errChallengeDataFn("%w", err))
		}
	}

	if this.BackupEmail.Defined() {
		if err := this.BackupEmail.Get().Validate(); err != nil {
			errs = append(errs, errBackupEmailFn("%w", err))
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
func (this UsernamePasswordDto) MarshalJSON() ([]byte, error) {
	type alias UsernamePasswordDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// UsernamePasswordDto. The receiver is unchanged on error or JSON null.
func (this *UsernamePasswordDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias UsernamePasswordDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := UsernamePasswordDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves ChallengeData, BackupEmail and Labels in field order and
// returns the validated UsernamePassword. Every resolution failure is reported
// and wraps ErrResolve.
func (this UsernamePasswordDto) ToModel(
	challengeData Resolver[id.ID, challengedata.ChallengeData],
	emails Resolver[id.ID, emailaddress.EmailAddress],
	labels Resolver[id.ID, label.Label],
) (UsernamePassword, error) {
	if err := this.Validate(); err != nil {
		return UsernamePassword{}, err
	}

	var errs []error

	resolvedChallenge, err := resolveOption(challengeData, this.ChallengeData)

	if err != nil {
		errs = append(errs, fmt.Errorf("challenge-data %w", err))
	}

	resolvedEmail, err := resolveOption(emails, this.BackupEmail)

	if err != nil {
		errs = append(errs, fmt.Errorf("backup-email %w", err))
	}

	resolvedLabels, err := resolveOptionAll(labels, this.Labels)

	if err != nil {
		errs = append(errs, fmt.Errorf("labels %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return UsernamePassword{}, err
	}

	value := UsernamePassword{
		Id:            this.Id,
		Username:      this.Username,
		Password:      this.Password,
		ChallengeData: resolvedChallenge,
		BackupEmail:   resolvedEmail,
		URL:           this.URL,
		Description:   this.Description,
		Labels:        resolvedLabels,
	}

	if err := value.Validate(); err != nil {
		return UsernamePassword{}, err
	}

	return value, nil
}

// ToDto returns the UsernamePasswordDto for this UsernamePassword.
func (this UsernamePassword) ToDto() UsernamePasswordDto {
	return UsernamePasswordDto{
		Id:            this.Id,
		Username:      this.Username,
		Password:      this.Password,
		ChallengeData: optioner.Map(this.ChallengeData, func(c challengedata.ChallengeData) id.ID { return c.Id }),
		BackupEmail:   optioner.Map(this.BackupEmail, func(e emailaddress.EmailAddress) id.ID { return e.Id }),
		URL:           this.URL,
		Description:   this.Description,
		Labels:        optioner.Map(this.Labels, func(l []label.Label) []id.ID { return labelIds(l) }),
	}
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}

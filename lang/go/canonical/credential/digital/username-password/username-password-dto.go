package username_password

// Source of truth: canonical-entities/docs/credential/digital/username-password.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// UsernamePasswordDto is the data transfer object for UsernamePassword.
// ChallengeData and BackupEmail hold the IDs of the records instead of
// the records.
type UsernamePasswordDto struct {
	Id            id.ID                                    `json:"id"`
	Username      string                                   `json:"username"`
	Password      string                                   `json:"password"`
	ChallengeData optioner.Option[id.ID]                   `json:"challenge-data,omitzero"`
	BackupEmail   optioner.Option[id.ID]                   `json:"backup-email,omitzero"`
	URL           optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description   optioner.Option[description.Description] `json:"description,omitzero"`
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

// ToModel resolves ChallengeData and BackupEmail in field order and
// returns the validated UsernamePassword. Every resolution failure is reported
// and wraps resolve.ErrResolve.
func (this UsernamePasswordDto) ToModel(
	challengeData resolve.Resolver[id.ID, challenge_question.ChallengeData],
	emails resolve.Resolver[id.ID, email_address.EmailAddress],
) (UsernamePassword, error) {
	if err := this.Validate(); err != nil {
		return UsernamePassword{}, err
	}

	var errs []error

	resolvedChallenge, err := resolve.Option(challengeData, this.ChallengeData)

	if err != nil {
		errs = append(errs, fmt.Errorf("challenge-data %w", err))
	}

	resolvedEmail, err := resolve.Option(emails, this.BackupEmail)

	if err != nil {
		errs = append(errs, fmt.Errorf("backup-email %w", err))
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
		ChallengeData: optioner.Map(this.ChallengeData, func(c challenge_question.ChallengeData) id.ID { return c.Id }),
		BackupEmail:   optioner.Map(this.BackupEmail, func(e email_address.EmailAddress) id.ID { return e.Id }),
		URL:           this.URL,
		Description:   this.Description,
	}
}

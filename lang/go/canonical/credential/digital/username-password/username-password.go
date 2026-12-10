package usernamepassword

// Source of truth: canonical-entities/docs/credential/digital/username-password.md

import (
	"encoding/json"
	"strings"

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

var (
	usernameValidation = validation.String[string]("username").Min(1).Max(254)
	passwordValidation = validation.String[string]("password").Min(1).Max(1024)
	labelsValidation   = validation.Slice[label.Label]("labels").Min(1)

	// ErrInvalid is wrapped by every UsernamePassword validation error.
	ErrInvalid       = errorer.New("invalid username password")
	ErrId            = id.ErrInvalid
	ErrUsername      = errorer.New("username")
	ErrPassword      = errorer.New("password")
	ErrChallengeData = errorer.New("challenge-data")
	ErrBackupEmail   = errorer.New("backup-email")
	ErrUrl           = errorer.New("url")
	ErrDescription   = errorer.New("description")
	ErrLabels        = errorer.New("labels")

	errIdFn            = errorer.Func(ErrInvalid, id.ErrInvalid)
	errUsernameFn      = errorer.Func(ErrInvalid, ErrUsername)
	errPasswordFn      = errorer.Func(ErrInvalid, ErrPassword)
	errChallengeDataFn = errorer.Func(ErrInvalid, ErrChallengeData)
	errBackupEmailFn   = errorer.Func(ErrInvalid, ErrBackupEmail)
	errUrlFn           = errorer.Func(ErrInvalid, ErrUrl)
	errDescriptionFn   = errorer.Func(ErrInvalid, ErrDescription)
	errLabelsFn        = errorer.Func(ErrInvalid, ErrLabels)
)

// UsernamePassword is a username and password that sign in to an account, e.g.
// an entry in a password manager. The Password is a secret: it is never logged
// or repeated in an error message, and it is not trimmed.
type UsernamePassword struct {
	Id            id.ID                                        `json:"id"`
	Username      string                                       `json:"username"`
	Password      string                                       `json:"password"`
	ChallengeData optioner.Option[challengedata.ChallengeData] `json:"challenge-data,omitzero"`
	BackupEmail   optioner.Option[emailaddress.EmailAddress]   `json:"backup-email,omitzero"`
	URL           optioner.Option[url.URL]                     `json:"url,omitzero"`
	Description   optioner.Option[description.Description]     `json:"description,omitzero"`
	Labels        optioner.Option[[]label.Label]               `json:"labels,omitzero"`
}

// Validate checks every field and returns all failures joined together. Lengths
// count characters, not bytes. A failure on Password never repeats the value.
func (this UsernamePassword) Validate() error {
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
func (this UsernamePassword) MarshalJSON() ([]byte, error) {
	type alias UsernamePassword
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// UsernamePassword. The receiver is unchanged on error or JSON null.
func (this *UsernamePassword) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias UsernamePassword
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := UsernamePassword(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated UsernamePassword with a new ID. The username is
// trimmed; the password is kept exactly as given.
func New(username, password string, challengeData optioner.Option[challengedata.ChallengeData], backupEmail optioner.Option[emailaddress.EmailAddress], pageUrl optioner.Option[url.URL], desc string, labels []label.Label) (UsernamePassword, error) {
	return Create(id.Random(), username, password, challengeData, backupEmail, pageUrl, desc, labels)
}

// Create returns a validated UsernamePassword with the given ID.
func Create(identifier id.ID, username, password string, challengeData optioner.Option[challengedata.ChallengeData], backupEmail optioner.Option[emailaddress.EmailAddress], pageUrl optioner.Option[url.URL], desc string, labels []label.Label) (UsernamePassword, error) {
	value := UsernamePassword{
		Id:            identifier,
		Username:      strings.TrimSpace(username),
		Password:      password,
		ChallengeData: challengeData,
		BackupEmail:   backupEmail,
		URL:           pageUrl,
		Description:   optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Labels:        optioner.OfSlice(labels),
	}

	if err := value.Validate(); err != nil {
		return UsernamePassword{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the UsernamePassword is invalid.
func MustNew(username, password string, challengeData optioner.Option[challengedata.ChallengeData], backupEmail optioner.Option[emailaddress.EmailAddress], pageUrl optioner.Option[url.URL], desc string, labels []label.Label) UsernamePassword {
	value, err := New(username, password, challengeData, backupEmail, pageUrl, desc, labels)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the UsernamePassword is invalid.
func MustCreate(identifier id.ID, username, password string, challengeData optioner.Option[challengedata.ChallengeData], backupEmail optioner.Option[emailaddress.EmailAddress], pageUrl optioner.Option[url.URL], desc string, labels []label.Label) UsernamePassword {
	value, err := Create(identifier, username, password, challengeData, backupEmail, pageUrl, desc, labels)

	if err != nil {
		panic(err)
	}

	return value
}

// Package email_address implements the EmailAddress entity.
//
// Source of truth: canonical-entities/docs/address/email-address.md
package email_address

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// addressPattern is WHATWG HTML's valid email address pattern. It accepts
	// only ASCII.
	addressPattern = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")

	addressValidation = validation.String[string]("address").Min(3).Max(254).Match(addressPattern)
	nameValidation    = validation.String[string]("name").Min(1).Max(100)
	labelsValidation  = validation.Slice[label.Label]("labels").Min(1)

	// ErrInvalid is wrapped by every EmailAddress validation error.
	ErrInvalid = errorer.New("invalid email address")
	ErrId      = id.ErrInvalid
	ErrAddress = errorer.New("address")
	ErrName    = errorer.New("name")
	ErrLabels  = errorer.New("labels")

	// ErrActivePeriod is the Active Period field of EmailAddress.
	ErrActivePeriod = errorer.New("active-period")

	errIdFn           = errorer.Func(ErrInvalid, id.ErrInvalid)
	errAddressFn      = errorer.Func(ErrInvalid, ErrAddress)
	errNameFn         = errorer.Func(ErrInvalid, ErrName)
	errLabelsFn       = errorer.Func(ErrInvalid, ErrLabels)
	errActivePeriodFn = errorer.Func(ErrInvalid, ErrActivePeriod)
)

// EmailAddress is an email address such as name@example.com, with an optional
// display name. The part before @ may be case-sensitive, so it is kept as
// entered; the domain is compared ignoring case.
type EmailAddress struct {
	Id           id.ID                               `json:"id"`
	Address      string                              `json:"address"`
	Name         optioner.Option[string]             `json:"name,omitzero"`
	Labels       optioner.Option[[]label.Label]      `json:"labels,omitzero"`
	ActivePeriod optioner.Option[time.DateTimeRange] `json:"active-period,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Lengths are counted in
// characters (runes), not bytes. The part before @ has at most 64 characters.
func (this EmailAddress) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := addressValidation.Validate(this.Address); err != nil {
		errs = append(errs, errAddressFn("%w", err))
	}

	if at := strings.LastIndex(this.Address, "@"); at >= 0 && len([]rune(this.Address[:at])) > 64 {
		errs = append(errs, errAddressFn("the part before @ must be at most 64 characters"))
	}

	if this.Name.Defined() {
		if err := nameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errNameFn("%w", err))
		}
	}

	if this.Labels.Defined() {
		if err := labelsValidation.Validate(this.Labels.Get()); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, l := range this.Labels.Get() {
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

	if this.ActivePeriod.Defined() {
		if err := this.ActivePeriod.Get().Validate(); err != nil {
			errs = append(errs, errActivePeriodFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this EmailAddress) MarshalJSON() ([]byte, error) {
	type alias EmailAddress
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// EmailAddress. The receiver is unchanged on error or JSON null.
func (this *EmailAddress) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias EmailAddress
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	address := EmailAddress(decoded)

	if err := address.Validate(); err != nil {
		return err
	}

	*this = address
	return nil
}

// New returns a validated EmailAddress with a new ID. An empty name is
// treated as not present. Pass optioner.None for an unknown Active Period.
func New(address, name string, labels []label.Label, activePeriod optioner.Option[time.DateTimeRange]) (EmailAddress, error) {
	return Create(id.Random(), address, name, labels, activePeriod)
}

// Create returns a validated EmailAddress with the given ID.
func Create(identifier id.ID, address, name string, labels []label.Label, activePeriod optioner.Option[time.DateTimeRange]) (EmailAddress, error) {
	email := EmailAddress{
		Id:           identifier,
		Address:      address,
		Name:         optioner.OfZero(name),
		Labels:       optioner.OfSlice(labels),
		ActivePeriod: activePeriod,
	}

	if err := email.Validate(); err != nil {
		return EmailAddress{}, err
	}

	return email, nil
}

// MustNew is like New but panics if the EmailAddress is invalid.
func MustNew(address, name string, labels []label.Label, activePeriod optioner.Option[time.DateTimeRange]) EmailAddress {
	email, err := New(address, name, labels, activePeriod)

	if err != nil {
		panic(err)
	}

	return email
}

// MustCreate is like Create but panics if the EmailAddress is invalid.
func MustCreate(identifier id.ID, address, name string, labels []label.Label, activePeriod optioner.Option[time.DateTimeRange]) EmailAddress {
	email, err := Create(identifier, address, name, labels, activePeriod)

	if err != nil {
		panic(err)
	}

	return email
}

// Package insurance implements the Insurance entity.
//
// Source of truth: canonical-entities/docs/insurance/insurance.md
package insurance

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	providerValidation     = validation.String[string]("provider").Min(1).Max(100)
	policyNumberValidation = validation.String[string]("policy-number").Min(1).Max(50)

	// ErrInvalid is wrapped by every Insurance validation error.
	ErrInvalid      = errorer.New("invalid insurance")
	ErrProvider     = errorer.New("provider")
	ErrPolicyNumber = errorer.New("policy-number")
	ErrPeriod       = errorer.New("period")

	errIdFn           = errorer.Func(ErrInvalid, id.ErrInvalid)
	errProviderFn     = errorer.Func(ErrInvalid, ErrProvider)
	errPolicyNumberFn = errorer.Func(ErrInvalid, ErrPolicyNumber)
	errPeriodFn       = errorer.Func(ErrInvalid, ErrPeriod)
)

// Insurance is cover bought from a provider, such as health, home or car
// insurance, identified by the provider's policy number and running over a
// period of time. A policy number is unique only within its provider.
type Insurance struct {
	Id           id.ID                           `json:"id"`
	Provider     string                          `json:"provider"`
	PolicyNumber string                          `json:"policy-number"`
	Period       optioner.Option[time.DateRange] `json:"period,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this Insurance) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := providerValidation.Validate(this.Provider); err != nil {
		errs = append(errs, errProviderFn("%w", err))
	}

	if err := policyNumberValidation.Validate(this.PolicyNumber); err != nil {
		errs = append(errs, errPolicyNumberFn("%w", err))
	}

	if this.Period.Defined() {
		if err := this.Period.Get().Validate(); err != nil {
			errs = append(errs, errPeriodFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Insurance) MarshalJSON() ([]byte, error) {
	type alias Insurance
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Insurance. The receiver is unchanged on error or JSON null.
func (this *Insurance) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Insurance
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	insurance := Insurance(decoded)

	if err := insurance.Validate(); err != nil {
		return err
	}

	*this = insurance
	return nil
}

// New returns a validated Insurance with a new ID. Pass optioner.None for a
// period that isn't recorded.
func New(provider, policyNumber string, period optioner.Option[time.DateRange]) (Insurance, error) {
	insurance := Insurance{
		Id:           id.Random(),
		Provider:     provider,
		PolicyNumber: policyNumber,
		Period:       period,
	}

	if err := insurance.Validate(); err != nil {
		return Insurance{}, err
	}

	return insurance, nil
}

// MustNew is like New but panics if the Insurance is invalid.
func MustNew(provider, policyNumber string, period optioner.Option[time.DateRange]) Insurance {
	insurance, err := New(provider, policyNumber, period)

	if err != nil {
		panic(err)
	}

	return insurance
}

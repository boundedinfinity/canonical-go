// Package mailing_address implements the MailingAddress entity.
//
// Source of truth: canonical-entities/docs/address/mailing-address.md
package mailing_address

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation              = validation.String[string]("name").Min(1).Max(100)
	organizationValidation      = validation.String[string]("organization").Min(1).Max(100)
	addressLineValidation       = validation.String[string]("").Min(1).Max(100)
	addressLinesValidation      = validation.Slice[string]("address-lines").Min(1).Max(4).Each(addressLineValidation)
	dependentLocalityValidation = validation.String[string]("dependent-locality").Min(1).Max(100)
	localityValidation          = validation.String[string]("locality").Min(1).Max(100)
	postalCodeValidation        = validation.String[string]("postal-code").Min(1).Max(20).Match(regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 -]*$`))
	sortingCodeValidation       = validation.String[string]("sorting-code").Min(1).Max(20)
	instructionValidation       = validation.String[string]("").Min(1).Max(250)
	instructionsValidation      = validation.Slice[string]("delivery-instructions").Min(1).Each(instructionValidation)
	labelsValidation            = validation.Slice[label.Label]("labels").Min(1)

	// ErrInvalid is wrapped by every MailingAddress validation error.
	ErrInvalid              = errorer.New("invalid mailing address")
	ErrId                   = id.ErrInvalid
	ErrName                 = errorer.New("name")
	ErrOrganization         = errorer.New("organization")
	ErrAddressLines         = errorer.New("address-lines")
	ErrDependentLocality    = errorer.New("dependent-locality")
	ErrLocality             = errorer.New("locality")
	ErrSubdivision          = errorer.New("subdivision")
	ErrPostalCode           = errorer.New("postal-code")
	ErrSortingCode          = errorer.New("sorting-code")
	ErrCountry              = errorer.New("country")
	ErrDeliveryInstructions = errorer.New("delivery-instructions")
	ErrLabels               = errorer.New("labels")
	ErrSubdivisionCountry   = errorer.New("subdivision country")

	// ErrActivePeriod is the Active Period field of MailingAddress.
	ErrActivePeriod = errorer.New("active-period")

	errIdFn                   = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn                 = errorer.Func(ErrInvalid, ErrName)
	errOrganizationFn         = errorer.Func(ErrInvalid, ErrOrganization)
	errAddressLinesFn         = errorer.Func(ErrInvalid, ErrAddressLines)
	errDependentLocalityFn    = errorer.Func(ErrInvalid, ErrDependentLocality)
	errLocalityFn             = errorer.Func(ErrInvalid, ErrLocality)
	errSubdivisionFn          = errorer.Func(ErrInvalid, ErrSubdivision)
	errPostalCodeFn           = errorer.Func(ErrInvalid, ErrPostalCode)
	errSortingCodeFn          = errorer.Func(ErrInvalid, ErrSortingCode)
	errCountryFn              = errorer.Func(ErrInvalid, ErrCountry)
	errDeliveryInstructionsFn = errorer.Func(ErrInvalid, ErrDeliveryInstructions)
	errLabelsFn               = errorer.Func(ErrInvalid, ErrLabels)
	errSubdivisionCountryFn   = errorer.Func(ErrInvalid, ErrSubdivisionCountry)
	errActivePeriodFn         = errorer.Func(ErrInvalid, ErrActivePeriod)
)

// MailingAddress is a postal address for sending mail, in a form that works
// for addresses in any country. It owns nothing: the Country, Subdivision and
// Labels exist on their own.
type MailingAddress struct {
	Id                   id.ID                                       `json:"id"`
	Name                 optioner.Option[string]                     `json:"name,omitzero"`
	Organization         optioner.Option[string]                     `json:"organization,omitzero"`
	AddressLines         []string                                    `json:"address-lines"`
	DependentLocality    optioner.Option[string]                     `json:"dependent-locality,omitzero"`
	Locality             optioner.Option[string]                     `json:"locality,omitzero"`
	Subdivision          optioner.Option[country.CountrySubdivision] `json:"subdivision,omitzero"`
	PostalCode           optioner.Option[string]                     `json:"postal-code,omitzero"`
	SortingCode          optioner.Option[string]                     `json:"sorting-code,omitzero"`
	Country              country.Country                             `json:"country"`
	DeliveryInstructions optioner.Option[[]string]                   `json:"delivery-instructions,omitzero"`
	Labels               optioner.Option[[]label.Label]              `json:"labels,omitzero"`
	ActivePeriod         optioner.Option[time.DateTimeRange]         `json:"active-period,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Subdivision, when present,
// must have a Country equal to the address's Country. Lengths are counted in
// characters (runes), not bytes.
func (this MailingAddress) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.Name.Defined() {
		if err := nameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errNameFn("%w", err))
		}
	}

	if this.Organization.Defined() {
		if err := organizationValidation.Validate(this.Organization.Get()); err != nil {
			errs = append(errs, errOrganizationFn("%w", err))
		}
	}

	if err := addressLinesValidation.Validate(this.AddressLines); err != nil {
		errs = append(errs, errAddressLinesFn("%w", err))
	}

	if this.DependentLocality.Defined() {
		if err := dependentLocalityValidation.Validate(this.DependentLocality.Get()); err != nil {
			errs = append(errs, errDependentLocalityFn("%w", err))
		}
	}

	if this.Locality.Defined() {
		if err := localityValidation.Validate(this.Locality.Get()); err != nil {
			errs = append(errs, errLocalityFn("%w", err))
		}
	}

	if this.Subdivision.Defined() {
		if err := this.Subdivision.Get().Validate(); err != nil {
			errs = append(errs, errSubdivisionFn("%w", err))
		}
	}

	if this.PostalCode.Defined() {
		if err := postalCodeValidation.Validate(this.PostalCode.Get()); err != nil {
			errs = append(errs, errPostalCodeFn("%w", err))
		}
	}

	if this.SortingCode.Defined() {
		if err := sortingCodeValidation.Validate(this.SortingCode.Get()); err != nil {
			errs = append(errs, errSortingCodeFn("%w", err))
		}
	}

	if err := this.Country.Validate(); err != nil {
		errs = append(errs, errCountryFn("%w", err))
	}

	if this.DeliveryInstructions.Defined() {
		if err := instructionsValidation.Validate(this.DeliveryInstructions.Get()); err != nil {
			errs = append(errs, errDeliveryInstructionsFn("%w", err))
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

	if this.ActivePeriod.Defined() {
		if err := this.ActivePeriod.Get().Validate(); err != nil {
			errs = append(errs, errActivePeriodFn("%w", err))
		}
	}

	if this.Subdivision.Defined() && this.Subdivision.Get().Country.Id != this.Country.Id {
		errs = append(errs, errSubdivisionCountryFn("subdivision country differs from the address country"))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this MailingAddress) MarshalJSON() ([]byte, error) {
	type alias MailingAddress
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// MailingAddress. The receiver is unchanged on error or JSON null.
func (this *MailingAddress) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MailingAddress
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	address := MailingAddress(decoded)

	if err := address.Validate(); err != nil {
		return err
	}

	*this = address
	return nil
}

// New returns a validated MailingAddress with a new ID. Pass nil for address
// lines, and optioner.None for any optional part that is not present.
func New(
	addressLines []string,
	country country.Country,
	name optioner.Option[string],
	organization optioner.Option[string],
	dependentLocality optioner.Option[string],
	locality optioner.Option[string],
	subdivision optioner.Option[country.CountrySubdivision],
	postalCode optioner.Option[string],
	sortingCode optioner.Option[string],
	deliveryInstructions optioner.Option[[]string],
	labels optioner.Option[[]label.Label],
	activePeriod optioner.Option[time.DateTimeRange],
) (MailingAddress, error) {
	address := MailingAddress{
		Id:                   id.Random(),
		Name:                 name,
		Organization:         organization,
		AddressLines:         addressLines,
		DependentLocality:    dependentLocality,
		Locality:             locality,
		Subdivision:          subdivision,
		PostalCode:           postalCode,
		SortingCode:          sortingCode,
		Country:              country,
		DeliveryInstructions: deliveryInstructions,
		Labels:               labels,
		ActivePeriod:         activePeriod,
	}

	if err := address.Validate(); err != nil {
		return MailingAddress{}, err
	}

	return address, nil
}

// MustNew is like New but panics if the MailingAddress is invalid.
func MustNew(
	addressLines []string,
	country country.Country,
	name optioner.Option[string],
	organization optioner.Option[string],
	dependentLocality optioner.Option[string],
	locality optioner.Option[string],
	subdivision optioner.Option[country.CountrySubdivision],
	postalCode optioner.Option[string],
	sortingCode optioner.Option[string],
	deliveryInstructions optioner.Option[[]string],
	labels optioner.Option[[]label.Label],
	activePeriod optioner.Option[time.DateTimeRange],
) MailingAddress {
	address, err := New(addressLines, country, name, organization, dependentLocality, locality, subdivision, postalCode, sortingCode, deliveryInstructions, labels, activePeriod)

	if err != nil {
		panic(err)
	}

	return address
}

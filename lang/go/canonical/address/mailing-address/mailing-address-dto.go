package mailing_address

// Source of truth: canonical-entities/docs/address/mailing-address.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var labelIdValidation = validation.Slice[id.ID]("labels").Min(1)

// MailingAddressDto is the data transfer object for MailingAddress.
// Subdivision, Country and Labels hold the IDs of the CountrySubdivision,
// Country and label.Label records instead of the records. Active Period is a
// Date Time Range, which holds no entity references, so it is copied as-is.
type MailingAddressDto struct {
	Id                   id.ID                               `json:"id"`
	Name                 optioner.Option[string]             `json:"name,omitzero"`
	Organization         optioner.Option[string]             `json:"organization,omitzero"`
	AddressLines         []string                            `json:"address-lines"`
	DependentLocality    optioner.Option[string]             `json:"dependent-locality,omitzero"`
	Locality             optioner.Option[string]             `json:"locality,omitzero"`
	Subdivision          optioner.Option[id.ID]              `json:"subdivision,omitzero"`
	PostalCode           optioner.Option[string]             `json:"postal-code,omitzero"`
	SortingCode          optioner.Option[string]             `json:"sorting-code,omitzero"`
	Country              id.ID                               `json:"country"`
	DeliveryInstructions optioner.Option[[]string]           `json:"delivery-instructions,omitzero"`
	Labels               optioner.Option[[]id.ID]            `json:"labels,omitzero"`
	ActivePeriod         optioner.Option[time.DateTimeRange] `json:"active-period,omitzero"`
}

// Validate applies the MailingAddress rules, with Subdivision, Country and
// Labels checked as IDs. The cross-field country rule is checked in ToModel,
// after the references are resolved.
func (this MailingAddressDto) Validate() error {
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

	if this.ActivePeriod.Defined() {
		if err := this.ActivePeriod.Get().Validate(); err != nil {
			errs = append(errs, errActivePeriodFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this MailingAddressDto) MarshalJSON() ([]byte, error) {
	type alias MailingAddressDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// MailingAddressDto. The receiver is unchanged on error or JSON null.
func (this *MailingAddressDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MailingAddressDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := MailingAddressDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Subdivision, Country and Labels in field order, then checks
// the cross-field country rule and validates the rebuilt MailingAddress. Every
// resolution failure is reported and wraps resolve.ErrResolve. Resolvers are
// only called when their field is present, so Subdivision's and Labels' may be
// nil otherwise.
func (this MailingAddressDto) ToModel(
	subdivisions resolve.Resolver[id.ID, country.CountrySubdivision],
	countries resolve.Resolver[id.ID, country.Country],
	labels resolve.Resolver[id.ID, label.Label],
) (MailingAddress, error) {
	if err := this.Validate(); err != nil {
		return MailingAddress{}, err
	}

	var errs []error

	subdivision, err := resolve.Option(subdivisions, this.Subdivision)

	if err != nil {
		errs = append(errs, fmt.Errorf("subdivision %w", err))
	}

	resolvedCountry, err := resolve.One(countries, this.Country)

	if err != nil {
		errs = append(errs, fmt.Errorf("country %w", err))
	}

	resolvedLabels, err := resolve.OptionAll(labels, this.Labels)

	if err != nil {
		errs = append(errs, fmt.Errorf("labels %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return MailingAddress{}, err
	}

	address := MailingAddress{
		Id:                   this.Id,
		Name:                 this.Name,
		Organization:         this.Organization,
		AddressLines:         this.AddressLines,
		DependentLocality:    this.DependentLocality,
		Locality:             this.Locality,
		Subdivision:          subdivision,
		PostalCode:           this.PostalCode,
		SortingCode:          this.SortingCode,
		Country:              resolvedCountry,
		DeliveryInstructions: this.DeliveryInstructions,
		Labels:               resolvedLabels,
		ActivePeriod:         this.ActivePeriod,
	}

	if err := address.Validate(); err != nil {
		return MailingAddress{}, err
	}

	return address, nil
}

// ToDto returns the MailingAddressDto for this MailingAddress.
func (this MailingAddress) ToDto() MailingAddressDto {
	return MailingAddressDto{
		Id:                   this.Id,
		Name:                 this.Name,
		Organization:         this.Organization,
		AddressLines:         this.AddressLines,
		DependentLocality:    this.DependentLocality,
		Locality:             this.Locality,
		Subdivision:          optioner.Map(this.Subdivision, func(s country.CountrySubdivision) id.ID { return s.Id }),
		PostalCode:           this.PostalCode,
		SortingCode:          this.SortingCode,
		Country:              this.Country.Id,
		DeliveryInstructions: this.DeliveryInstructions,
		Labels:               optioner.Map(this.Labels, func(l []label.Label) []id.ID { return labelIds(l) }),
		ActivePeriod:         this.ActivePeriod,
	}
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}

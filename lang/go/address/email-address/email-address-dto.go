package emailaddress

// Source of truth: canonical-entities/docs/address/email-address.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/label"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var labelIdValidation = validation.Slice[id.ID]("labels").Min(1)

// EmailAddressDto is the data transfer object for EmailAddress. Labels holds
// the IDs of the label.Label records instead of the records.
type EmailAddressDto struct {
	Id      id.ID                    `json:"id"`
	Address string                   `json:"address"`
	Name    optioner.Option[string]  `json:"name,omitzero"`
	Labels  optioner.Option[[]id.ID] `json:"labels,omitzero"`
}

// Validate applies the EmailAddress rules, with Labels checked as IDs.
func (this EmailAddressDto) Validate() error {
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
		if err := labelIdValidation.Validate(this.Labels.Get()); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, labelId := range this.Labels.Get() {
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
func (this EmailAddressDto) MarshalJSON() ([]byte, error) {
	type alias EmailAddressDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// EmailAddressDto. The receiver is unchanged on error or JSON null.
func (this *EmailAddressDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias EmailAddressDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := EmailAddressDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Labels and returns the validated EmailAddress. A resolver
// is only called when Labels is present, so it may be nil otherwise.
func (this EmailAddressDto) ToModel(labels resolver.Resolver[id.ID, label.Label]) (EmailAddress, error) {
	if err := this.Validate(); err != nil {
		return EmailAddress{}, err
	}

	resolved, err := resolver.OptionAll(labels, this.Labels)

	if err != nil {
		return EmailAddress{}, fmt.Errorf("labels %w", err)
	}

	address := EmailAddress{
		Id:      this.Id,
		Address: this.Address,
		Name:    this.Name,
		Labels:  resolved,
	}

	if err := address.Validate(); err != nil {
		return EmailAddress{}, err
	}

	return address, nil
}

// ToDto returns the EmailAddressDto for this EmailAddress.
func (this EmailAddress) ToDto() EmailAddressDto {
	return EmailAddressDto{
		Id:      this.Id,
		Address: this.Address,
		Name:    this.Name,
		Labels:  optioner.Map(this.Labels, labelIds),
	}
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}

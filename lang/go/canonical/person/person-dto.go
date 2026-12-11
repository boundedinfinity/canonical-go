package person

// Source of truth: canonical-entities/docs/person/person.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/mass"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameIdsValidation           = validation.Slice[id.ID]("names").Min(1)
	dateIdsValidation           = validation.Slice[id.ID]("dates").Min(1)
	languageIdsValidation       = validation.Slice[id.ID]("languages").Min(1)
	emailAddressIdsValidation   = validation.Slice[id.ID]("email-addresses").Min(1)
	mailingAddressIdsValidation = validation.Slice[id.ID]("mailing-addresses").Min(1)
	labelIdsValidation          = validation.Slice[id.ID]("labels").Min(1)
)

// PersonDto is the data transfer object for Person. Every reference holds the
// ID of its record instead of the record, at any depth; BodyMeasurement becomes
// a BodyMeasurementDto.
type PersonDto struct {
	Id                      id.ID                                    `json:"id"`
	Names                   []id.ID                                  `json:"names"`
	PreferredName           optioner.Option[int]                     `json:"preferred-name,omitzero"`
	Sex                     optioner.Option[id.ID]                   `json:"sex,omitzero"`
	Ethnicity               optioner.Option[id.ID]                   `json:"ethnicity,omitzero"`
	Dates                   optioner.Option[[]id.ID]                 `json:"dates,omitzero"`
	BodyMeasurement         optioner.Option[BodyMeasurementDto]      `json:"body-measurement,omitzero"`
	Languages               optioner.Option[[]id.ID]                 `json:"languages,omitzero"`
	PreferredLanguage       optioner.Option[int]                     `json:"preferred-language,omitzero"`
	EmailAddresses          optioner.Option[[]id.ID]                 `json:"email-addresses,omitzero"`
	PreferredEmailAddress   optioner.Option[int]                     `json:"preferred-email-address,omitzero"`
	MailingAddresses        optioner.Option[[]id.ID]                 `json:"mailing-addresses,omitzero"`
	PreferredMailingAddress optioner.Option[int]                     `json:"preferred-mailing-address,omitzero"`
	Description             optioner.Option[description.Description] `json:"description,omitzero"`
	Labels                  optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the Person rules, with every reference checked as an ID.
// The Birth/Death date rule can only be checked after the references are
// resolved, in ToModel.
func (this PersonDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameIdsValidation.Validate(this.Names); err != nil {
		errs = append(errs, errNamesFn("%w", err))
	}

	seenNames := map[id.ID]int{}

	for i, nameId := range this.Names {
		if err := nameId.Validate(); err != nil {
			errs = append(errs, errNamesFn("[%d] %w", i, err))
		}

		if j, ok := seenNames[nameId]; ok {
			errs = append(errs, errNamesFn("[%d] repeats [%d]", i, j))
		} else {
			seenNames[nameId] = i
		}
	}

	if this.PreferredName.Defined() {
		if err := preferredNameValidation.Validate(this.PreferredName.Get()); err != nil {
			errs = append(errs, errPreferredNameFn("%w", err))
		}

		if this.PreferredName.Get() >= len(this.Names) {
			errs = append(errs, errPreferredNameFn("%d is not less than the number of names %d", this.PreferredName.Get(), len(this.Names)))
		}
	}

	if this.Sex.Defined() {
		if err := this.Sex.Get().Validate(); err != nil {
			errs = append(errs, errSexFn("%w", err))
		}
	}

	if this.Ethnicity.Defined() {
		if err := this.Ethnicity.Get().Validate(); err != nil {
			errs = append(errs, errEthnicityFn("%w", err))
		}
	}

	if this.Dates.Defined() {
		if err := dateIdsValidation.Validate(this.Dates.Get()); err != nil {
			errs = append(errs, errDatesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, dateId := range this.Dates.Get() {
			if err := dateId.Validate(); err != nil {
				errs = append(errs, errDatesFn("[%d] %w", i, err))
			}

			if j, ok := seen[dateId]; ok {
				errs = append(errs, errDatesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[dateId] = i
			}
		}
	}

	if this.BodyMeasurement.Defined() {
		if err := this.BodyMeasurement.Get().Validate(); err != nil {
			errs = append(errs, errBodyMeasurementFn("%w", err))
		}
	}

	if this.Languages.Defined() {
		if err := languageIdsValidation.Validate(this.Languages.Get()); err != nil {
			errs = append(errs, errLanguagesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, languageId := range this.Languages.Get() {
			if err := languageId.Validate(); err != nil {
				errs = append(errs, errLanguagesFn("[%d] %w", i, err))
			}

			if j, ok := seen[languageId]; ok {
				errs = append(errs, errLanguagesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[languageId] = i
			}
		}
	}

	if this.PreferredLanguage.Defined() {
		if err := preferredLanguageValidation.Validate(this.PreferredLanguage.Get()); err != nil {
			errs = append(errs, errPreferredLanguageFn("%w", err))
		}

		if this.Languages.Empty() {
			errs = append(errs, errPreferredLanguageFn("requires languages"))
		} else if this.PreferredLanguage.Get() >= len(this.Languages.Get()) {
			errs = append(errs, errPreferredLanguageFn("%d is not less than the number of languages %d", this.PreferredLanguage.Get(), len(this.Languages.Get())))
		}
	}

	if this.EmailAddresses.Defined() {
		if err := emailAddressIdsValidation.Validate(this.EmailAddresses.Get()); err != nil {
			errs = append(errs, errEmailAddressesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, addressId := range this.EmailAddresses.Get() {
			if err := addressId.Validate(); err != nil {
				errs = append(errs, errEmailAddressesFn("[%d] %w", i, err))
			}

			if j, ok := seen[addressId]; ok {
				errs = append(errs, errEmailAddressesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[addressId] = i
			}
		}
	}

	if this.PreferredEmailAddress.Defined() {
		if err := preferredEmailAddressValidation.Validate(this.PreferredEmailAddress.Get()); err != nil {
			errs = append(errs, errPreferredEmailAddressFn("%w", err))
		}

		if this.EmailAddresses.Empty() {
			errs = append(errs, errPreferredEmailAddressFn("requires email-addresses"))
		} else if this.PreferredEmailAddress.Get() >= len(this.EmailAddresses.Get()) {
			errs = append(errs, errPreferredEmailAddressFn("%d is not less than the number of email addresses %d", this.PreferredEmailAddress.Get(), len(this.EmailAddresses.Get())))
		}
	}

	if this.MailingAddresses.Defined() {
		if err := mailingAddressIdsValidation.Validate(this.MailingAddresses.Get()); err != nil {
			errs = append(errs, errMailingAddressesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, addressId := range this.MailingAddresses.Get() {
			if err := addressId.Validate(); err != nil {
				errs = append(errs, errMailingAddressesFn("[%d] %w", i, err))
			}

			if j, ok := seen[addressId]; ok {
				errs = append(errs, errMailingAddressesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[addressId] = i
			}
		}
	}

	if this.PreferredMailingAddress.Defined() {
		if err := preferredMailingAddressValidation.Validate(this.PreferredMailingAddress.Get()); err != nil {
			errs = append(errs, errPreferredMailingAddressFn("%w", err))
		}

		if this.MailingAddresses.Empty() {
			errs = append(errs, errPreferredMailingAddressFn("requires mailing-addresses"))
		} else if this.PreferredMailingAddress.Get() >= len(this.MailingAddresses.Get()) {
			errs = append(errs, errPreferredMailingAddressFn("%d is not less than the number of mailing addresses %d", this.PreferredMailingAddress.Get(), len(this.MailingAddresses.Get())))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	if this.Labels.Defined() {
		if err := labelIdsValidation.Validate(this.Labels.Get()); err != nil {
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
func (this PersonDto) MarshalJSON() ([]byte, error) {
	type alias PersonDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PersonDto. The receiver is unchanged on error or JSON null.
func (this *PersonDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PersonDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PersonDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves every reference in field order and returns the validated
// Person. Every resolution failure is reported and wraps resolve.ErrResolve.
// Resolvers are only called when their field is present, so optional ones may
// be nil otherwise.
func (this PersonDto) ToModel(
	names resolve.Resolver[id.ID, name.CategorizedName],
	sexes resolve.Resolver[id.ID, Sex],
	ethnicities resolve.Resolver[id.ID, Ethnicity],
	dates resolve.Resolver[id.ID, time.CategorizedDate],
	lengthUnits resolve.Resolver[id.ID, length.LengthUnit],
	massUnits resolve.Resolver[id.ID, mass.MassUnit],
	languages resolve.Resolver[id.ID, language.Language],
	emailAddresses resolve.Resolver[id.ID, email_address.EmailAddress],
	mailingAddresses resolve.Resolver[id.ID, mailing_address.MailingAddress],
	labels resolve.Resolver[id.ID, label.Label],
) (Person, error) {
	if err := this.Validate(); err != nil {
		return Person{}, err
	}

	var errs []error

	resolvedNames, err := resolve.All(names, this.Names)

	if err != nil {
		errs = append(errs, fmt.Errorf("names %w", err))
	}

	resolvedSex, err := resolve.Option(sexes, this.Sex)

	if err != nil {
		errs = append(errs, fmt.Errorf("sex %w", err))
	}

	resolvedEthnicity, err := resolve.Option(ethnicities, this.Ethnicity)

	if err != nil {
		errs = append(errs, fmt.Errorf("ethnicity %w", err))
	}

	resolvedDates, err := resolve.OptionAll(dates, this.Dates)

	if err != nil {
		errs = append(errs, fmt.Errorf("dates %w", err))
	}

	var measurement optioner.Option[BodyMeasurement]

	if this.BodyMeasurement.Defined() {
		value, err := this.BodyMeasurement.Get().ToModel(lengthUnits, massUnits)

		if err != nil {
			errs = append(errs, fmt.Errorf("body-measurement %w", err))
		} else {
			measurement = optioner.Some(value)
		}
	} else {
		measurement = optioner.None[BodyMeasurement]()
	}

	resolvedLanguages, err := resolve.OptionAll(languages, this.Languages)

	if err != nil {
		errs = append(errs, fmt.Errorf("languages %w", err))
	}

	resolvedEmails, err := resolve.OptionAll(emailAddresses, this.EmailAddresses)

	if err != nil {
		errs = append(errs, fmt.Errorf("email-addresses %w", err))
	}

	resolvedMailings, err := resolve.OptionAll(mailingAddresses, this.MailingAddresses)

	if err != nil {
		errs = append(errs, fmt.Errorf("mailing-addresses %w", err))
	}

	resolvedLabels, err := resolve.OptionAll(labels, this.Labels)

	if err != nil {
		errs = append(errs, fmt.Errorf("labels %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Person{}, err
	}

	person := Person{
		Id:                      this.Id,
		Names:                   resolvedNames,
		PreferredName:           this.PreferredName,
		Sex:                     resolvedSex,
		Ethnicity:               resolvedEthnicity,
		Dates:                   resolvedDates,
		BodyMeasurement:         measurement,
		Languages:               resolvedLanguages,
		PreferredLanguage:       this.PreferredLanguage,
		EmailAddresses:          resolvedEmails,
		PreferredEmailAddress:   this.PreferredEmailAddress,
		MailingAddresses:        resolvedMailings,
		PreferredMailingAddress: this.PreferredMailingAddress,
		Description:             this.Description,
		Labels:                  resolvedLabels,
	}

	if err := person.Validate(); err != nil {
		return Person{}, err
	}

	return person, nil
}

// ToDto returns the PersonDto for this Person.
func (this Person) ToDto() PersonDto {
	return PersonDto{
		Id:                      this.Id,
		Names:                   nameIds(this.Names),
		PreferredName:           this.PreferredName,
		Sex:                     optioner.Map(this.Sex, func(s Sex) id.ID { return s.Id }),
		Ethnicity:               optioner.Map(this.Ethnicity, func(e Ethnicity) id.ID { return e.Id }),
		Dates:                   optioner.Map(this.Dates, dateIds),
		BodyMeasurement:         optioner.Map(this.BodyMeasurement, func(m BodyMeasurement) BodyMeasurementDto { return m.ToDto() }),
		Languages:               optioner.Map(this.Languages, languageIds),
		PreferredLanguage:       this.PreferredLanguage,
		EmailAddresses:          optioner.Map(this.EmailAddresses, emailAddressIds),
		PreferredEmailAddress:   this.PreferredEmailAddress,
		MailingAddresses:        optioner.Map(this.MailingAddresses, mailingAddressIds),
		PreferredMailingAddress: this.PreferredMailingAddress,
		Description:             this.Description,
		Labels:                  optioner.Map(this.Labels, labelIdsOf),
	}
}

func nameIds(names []name.CategorizedName) []id.ID {
	ids := make([]id.ID, len(names))

	for i, n := range names {
		ids[i] = n.Id
	}

	return ids
}

func dateIds(dates []time.CategorizedDate) []id.ID {
	ids := make([]id.ID, len(dates))

	for i, d := range dates {
		ids[i] = d.Id
	}

	return ids
}

func languageIds(languages []language.Language) []id.ID {
	ids := make([]id.ID, len(languages))

	for i, l := range languages {
		ids[i] = l.Id
	}

	return ids
}

func emailAddressIds(addresses []email_address.EmailAddress) []id.ID {
	ids := make([]id.ID, len(addresses))

	for i, a := range addresses {
		ids[i] = a.Id
	}

	return ids
}

func mailingAddressIds(addresses []mailing_address.MailingAddress) []id.ID {
	ids := make([]id.ID, len(addresses))

	for i, a := range addresses {
		ids[i] = a.Id
	}

	return ids
}

func labelIdsOf(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}

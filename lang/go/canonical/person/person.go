package person

// Source of truth: canonical-entities/docs/person/person.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	namesValidation            = validation.Slice[name.CategorizedName]("names").Min(1)
	datesValidation            = validation.Slice[time.CategorizedDate]("dates").Min(1)
	languagesValidation        = validation.Slice[language.Language]("languages").Min(1)
	emailAddressesValidation   = validation.Slice[email_address.EmailAddress]("email-addresses").Min(1)
	mailingAddressesValidation = validation.Slice[mailing_address.MailingAddress]("mailing-addresses").Min(1)
	labelsValidation           = validation.Slice[label.Label]("labels").Min(1)

	preferredNameValidation           = validation.Integer[int]("preferred-name").Min(0)
	preferredLanguageValidation       = validation.Integer[int]("preferred-language").Min(0)
	preferredEmailAddressValidation   = validation.Integer[int]("preferred-email-address").Min(0)
	preferredMailingAddressValidation = validation.Integer[int]("preferred-mailing-address").Min(0)

	// ErrInvalid is wrapped by every Person validation error.
	ErrInvalid = errorer.New("invalid person")
	ErrId      = id.ErrInvalid

	ErrNames                   = errorer.New("names")
	ErrPreferredName           = errorer.New("preferred-name")
	ErrSex                     = errorer.New("sex")
	ErrEthnicity               = errorer.New("ethnicity")
	ErrDates                   = errorer.New("dates")
	ErrBodyMeasurement         = errorer.New("body-measurement")
	ErrLanguages               = errorer.New("languages")
	ErrPreferredLanguage       = errorer.New("preferred-language")
	ErrEmailAddresses          = errorer.New("email-addresses")
	ErrPreferredEmailAddress   = errorer.New("preferred-email-address")
	ErrMailingAddresses        = errorer.New("mailing-addresses")
	ErrPreferredMailingAddress = errorer.New("preferred-mailing-address")
	ErrLabels                  = errorer.New("labels")

	errIdFn                      = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNamesFn                   = errorer.Func(ErrInvalid, ErrNames)
	errPreferredNameFn           = errorer.Func(ErrInvalid, ErrPreferredName)
	errSexFn                     = errorer.Func(ErrInvalid, ErrSex)
	errEthnicityFn               = errorer.Func(ErrInvalid, ErrEthnicity)
	errDatesFn                   = errorer.Func(ErrInvalid, ErrDates)
	errBodyMeasurementFn         = errorer.Func(ErrInvalid, ErrBodyMeasurement)
	errLanguagesFn               = errorer.Func(ErrInvalid, ErrLanguages)
	errPreferredLanguageFn       = errorer.Func(ErrInvalid, ErrPreferredLanguage)
	errEmailAddressesFn          = errorer.Func(ErrInvalid, ErrEmailAddresses)
	errPreferredEmailAddressFn   = errorer.Func(ErrInvalid, ErrPreferredEmailAddress)
	errMailingAddressesFn        = errorer.Func(ErrInvalid, ErrMailingAddresses)
	errPreferredMailingAddressFn = errorer.Func(ErrInvalid, ErrPreferredMailingAddress)
	errLabelsFn                  = errorer.Func(ErrInvalid, ErrLabels)
	errDescriptionFn             = errorer.Func(ErrInvalid, ErrDescription)
)

// Person is a person: the Categorized Names they go by, their Sex and
// Ethnicity, the Dates in their life, their Body Measurement, the Languages
// they speak, their Email and Mailing Addresses, a Description and Labels.
//
// When a Preferred field is missing, the first element of its list is
// preferred.
type Person struct {
	Id                      id.ID                                             `json:"id"`
	Names                   []name.CategorizedName                            `json:"names"`
	PreferredName           optioner.Option[int]                              `json:"preferred-name,omitzero"`
	Sex                     optioner.Option[Sex]                              `json:"sex,omitzero"`
	Ethnicity               optioner.Option[Ethnicity]                        `json:"ethnicity,omitzero"`
	Dates                   optioner.Option[[]time.CategorizedDate]           `json:"dates,omitzero"`
	BodyMeasurement         optioner.Option[BodyMeasurement]                  `json:"body-measurement,omitzero"`
	Languages               optioner.Option[[]language.Language]              `json:"languages,omitzero"`
	PreferredLanguage       optioner.Option[int]                              `json:"preferred-language,omitzero"`
	EmailAddresses          optioner.Option[[]email_address.EmailAddress]     `json:"email-addresses,omitzero"`
	PreferredEmailAddress   optioner.Option[int]                              `json:"preferred-email-address,omitzero"`
	MailingAddresses        optioner.Option[[]mailing_address.MailingAddress] `json:"mailing-addresses,omitzero"`
	PreferredMailingAddress optioner.Option[int]                              `json:"preferred-mailing-address,omitzero"`
	Description             optioner.Option[description.Description]          `json:"description,omitzero"`
	Labels                  optioner.Option[[]label.Label]                    `json:"labels,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Required fields must be
// present, list elements must be unique, and each Preferred field must be less
// than the length of its list, which must then be present. At most one Date may
// be a Birth date and at most one a Death date.
func (this Person) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := namesValidation.Validate(this.Names); err != nil {
		errs = append(errs, errNamesFn("%w", err))
	}

	seenNames := map[id.ID]int{}

	for i, categorized := range this.Names {
		if err := categorized.Validate(); err != nil {
			errs = append(errs, errNamesFn("[%d] %w", i, err))
		}

		if j, ok := seenNames[categorized.Id]; ok {
			errs = append(errs, errNamesFn("[%d] repeats [%d]", i, j))
		} else {
			seenNames[categorized.Id] = i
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
		dates := this.Dates.Get()

		if err := datesValidation.Validate(dates); err != nil {
			errs = append(errs, errDatesFn("%w", err))
		}

		seen := map[id.ID]int{}
		births, deaths := 0, 0

		for i, date := range dates {
			if err := date.Validate(); err != nil {
				errs = append(errs, errDatesFn("[%d] %w", i, err))
			}

			if j, ok := seen[date.Id]; ok {
				errs = append(errs, errDatesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[date.Id] = i
			}

			switch date.Category.Name {
			case "Birth":
				births++
			case "Death":
				deaths++
			}
		}

		if births > 1 {
			errs = append(errs, errDatesFn("%d Birth dates, at most 1 allowed", births))
		}

		if deaths > 1 {
			errs = append(errs, errDatesFn("%d Death dates, at most 1 allowed", deaths))
		}
	}

	if this.BodyMeasurement.Defined() {
		if err := this.BodyMeasurement.Get().Validate(); err != nil {
			errs = append(errs, errBodyMeasurementFn("%w", err))
		}
	}

	if this.Languages.Defined() {
		languages := this.Languages.Get()

		if err := languagesValidation.Validate(languages); err != nil {
			errs = append(errs, errLanguagesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, l := range languages {
			if err := l.Validate(); err != nil {
				errs = append(errs, errLanguagesFn("[%d] %w", i, err))
			}

			if j, ok := seen[l.Id]; ok {
				errs = append(errs, errLanguagesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[l.Id] = i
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
		addresses := this.EmailAddresses.Get()

		if err := emailAddressesValidation.Validate(addresses); err != nil {
			errs = append(errs, errEmailAddressesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, address := range addresses {
			if err := address.Validate(); err != nil {
				errs = append(errs, errEmailAddressesFn("[%d] %w", i, err))
			}

			if j, ok := seen[address.Id]; ok {
				errs = append(errs, errEmailAddressesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[address.Id] = i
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
		addresses := this.MailingAddresses.Get()

		if err := mailingAddressesValidation.Validate(addresses); err != nil {
			errs = append(errs, errMailingAddressesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, address := range addresses {
			if err := address.Validate(); err != nil {
				errs = append(errs, errMailingAddressesFn("[%d] %w", i, err))
			}

			if j, ok := seen[address.Id]; ok {
				errs = append(errs, errMailingAddressesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[address.Id] = i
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
func (this Person) MarshalJSON() ([]byte, error) {
	type alias Person
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Person.
// The receiver is unchanged on error or JSON null.
func (this *Person) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Person
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	person := Person(decoded)

	if err := person.Validate(); err != nil {
		return err
	}

	*this = person
	return nil
}

// New returns a validated Person with a new ID. Names is required. Pass
// optioner.None for any optional part that is not present.
func New(
	names []name.CategorizedName,
	preferredName optioner.Option[int],
	sex optioner.Option[Sex],
	ethnicity optioner.Option[Ethnicity],
	dates optioner.Option[[]time.CategorizedDate],
	bodyMeasurement optioner.Option[BodyMeasurement],
	languages optioner.Option[[]language.Language],
	preferredLanguage optioner.Option[int],
	emailAddresses optioner.Option[[]email_address.EmailAddress],
	preferredEmailAddress optioner.Option[int],
	mailingAddresses optioner.Option[[]mailing_address.MailingAddress],
	preferredMailingAddress optioner.Option[int],
	desc optioner.Option[description.Description],
	labels optioner.Option[[]label.Label],
) (Person, error) {
	person := Person{
		Id:                      id.Random(),
		Names:                   names,
		PreferredName:           preferredName,
		Sex:                     sex,
		Ethnicity:               ethnicity,
		Dates:                   dates,
		BodyMeasurement:         bodyMeasurement,
		Languages:               languages,
		PreferredLanguage:       preferredLanguage,
		EmailAddresses:          emailAddresses,
		PreferredEmailAddress:   preferredEmailAddress,
		MailingAddresses:        mailingAddresses,
		PreferredMailingAddress: preferredMailingAddress,
		Description:             desc,
		Labels:                  labels,
	}

	if err := person.Validate(); err != nil {
		return Person{}, err
	}

	return person, nil
}

// MustNew is like New but panics if the Person is invalid.
func MustNew(
	names []name.CategorizedName,
	preferredName optioner.Option[int],
	sex optioner.Option[Sex],
	ethnicity optioner.Option[Ethnicity],
	dates optioner.Option[[]time.CategorizedDate],
	bodyMeasurement optioner.Option[BodyMeasurement],
	languages optioner.Option[[]language.Language],
	preferredLanguage optioner.Option[int],
	emailAddresses optioner.Option[[]email_address.EmailAddress],
	preferredEmailAddress optioner.Option[int],
	mailingAddresses optioner.Option[[]mailing_address.MailingAddress],
	preferredMailingAddress optioner.Option[int],
	desc optioner.Option[description.Description],
	labels optioner.Option[[]label.Label],
) Person {
	person, err := New(names, preferredName, sex, ethnicity, dates, bodyMeasurement, languages, preferredLanguage, emailAddresses, preferredEmailAddress, mailingAddresses, preferredMailingAddress, desc, labels)

	if err != nil {
		panic(err)
	}

	return person
}

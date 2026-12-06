package person

// Source of truth: domain-model/person/person.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameIdsValidation = validation.Slice[id.ID]("names").Min(1)
	dateIdsValidation = validation.Slice[id.ID]("dates").Min(1)
)

// PersonDto is the data transfer object for Person. Names and Dates hold the
// IDs of the name.NameRange and time.NamedDate records instead of the
// records.
type PersonDto struct {
	Id    id.ID                    `json:"id"`
	Names optioner.Option[[]id.ID] `json:"names,omitzero"`
	Dates optioner.Option[[]id.ID] `json:"dates,omitzero"`
}

// Validate applies the Person rules, with Names and Dates checked as IDs.
// Each failure wraps ErrInvalid and the field's sentinel (ErrId, ErrNames, or
// ErrDates).
func (this PersonDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.Names.Defined() {
		if err := nameIdsValidation.Validate(this.Names.Get()); err != nil {
			errs = append(errs, errNamesFn("%w", err))
		}

		for i, nameId := range this.Names.Get() {
			if err := nameId.Validate(); err != nil {
				errs = append(errs, errNamesFn("[%d] %w", i, err))
			}
		}
	}

	if this.Dates.Defined() {
		if err := dateIdsValidation.Validate(this.Dates.Get()); err != nil {
			errs = append(errs, errDatesFn("%w", err))
		}

		for i, dateId := range this.Dates.Get() {
			if err := dateId.Validate(); err != nil {
				errs = append(errs, errDatesFn("[%d] %w", i, err))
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
// PersonDto. A JSON null leaves the PersonDto unchanged.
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

// ToModel resolves Names and Dates and returns the validated Person.
// Every resolution failure is reported and wraps resolver.ErrResolve.
// A resolver is only called when its field is present, so it may be nil
// otherwise.
func (this PersonDto) ToModel(
	names resolver.Resolver[id.ID, name.NameRange],
	dates resolver.Resolver[id.ID, time.NamedDate],
) (Person, error) {
	if err := this.Validate(); err != nil {
		return Person{}, err
	}

	var errs []error

	resolvedNames, err := resolver.OptionAll(names, this.Names)

	if err != nil {
		errs = append(errs, fmt.Errorf("names %w", err))
	}

	resolvedDates, err := resolver.OptionAll(dates, this.Dates)

	if err != nil {
		errs = append(errs, fmt.Errorf("dates %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Person{}, err
	}

	person := Person{
		Id:    this.Id,
		Names: resolvedNames,
		Dates: resolvedDates,
	}

	if err := person.Validate(); err != nil {
		return Person{}, err
	}

	return person, nil
}

// ToDto returns the PersonDto for this Person.
func (this Person) ToDto() PersonDto {
	return PersonDto{
		Id:    this.Id,
		Names: optioner.Map(this.Names, nameRangeIds),
		Dates: optioner.Map(this.Dates, namedDateIds),
	}
}

func nameRangeIds(nameRanges []name.NameRange) []id.ID {
	ids := make([]id.ID, len(nameRanges))

	for i, nameRange := range nameRanges {
		ids[i] = nameRange.Id
	}

	return ids
}

func namedDateIds(dates []time.NamedDate) []id.ID {
	ids := make([]id.ID, len(dates))

	for i, date := range dates {
		ids[i] = date.Id
	}

	return ids
}

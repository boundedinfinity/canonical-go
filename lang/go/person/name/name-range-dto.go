package name

// Source of truth: domain-model/person/name/name-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// NameRangeDto is the data transfer object for NameRange. Name and Range hold
// the IDs of the Name and time.DateRange records instead of the records.
type NameRangeDto struct {
	Id    id.ID                  `json:"id"`
	Name  id.ID                  `json:"name"`
	Range optioner.Option[id.ID] `json:"range,omitzero"`
}

// Validate applies the NameRange rules, with Name and Range checked as IDs.
// Each failure wraps ErrInvalidNameRange and the field's sentinel (ErrId,
// ErrName, or ErrRange).
func (this NameRangeDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errNameRangeIdFn("%w", err))
	}

	if err := this.Name.Validate(); err != nil {
		errs = append(errs, errNameRangeNameFn("%w", err))
	}

	if this.Range.Defined() {
		if err := this.Range.Get().Validate(); err != nil {
			errs = append(errs, errNameRangeRangeFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this NameRangeDto) MarshalJSON() ([]byte, error) {
	type alias NameRangeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NameRangeDto. A JSON null leaves the NameRangeDto unchanged.
func (this *NameRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameRangeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := NameRangeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Name and Range and returns the validated NameRange.
// Every resolution failure is reported and wraps resolver.ErrResolve.
// The ranges resolver is only called when Range is present, so it may be nil
// otherwise.
func (this NameRangeDto) ToModel(
	names resolver.Resolver[id.ID, Name],
	ranges resolver.Resolver[id.ID, time.DateRange],
) (NameRange, error) {
	if err := this.Validate(); err != nil {
		return NameRange{}, err
	}

	var errs []error

	name, err := resolver.One(names, this.Name)

	if err != nil {
		errs = append(errs, fmt.Errorf("name %w", err))
	}

	dates, err := resolver.Option(ranges, this.Range)

	if err != nil {
		errs = append(errs, fmt.Errorf("range %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return NameRange{}, err
	}

	nameRange := NameRange{
		Id:    this.Id,
		Name:  name,
		Range: dates,
	}

	if err := nameRange.Validate(); err != nil {
		return NameRange{}, err
	}

	return nameRange, nil
}

// ToDto returns the NameRangeDto for this NameRange.
func (this NameRange) ToDto() NameRangeDto {
	return NameRangeDto{
		Id:    this.Id,
		Name:  this.Name.Id,
		Range: optioner.Map(this.Range, dateRangeId),
	}
}

func dateRangeId(dates time.DateRange) id.ID {
	return dates.Id
}

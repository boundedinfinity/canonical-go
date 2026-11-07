package time

// Source of truth: domain-model/measurement/time/operating-hours.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// OperatingHoursDto is the data transfer object for OperatingHours. Days and
// Hours hold the IDs of the DayOfWeekCollection and HourOfDayRange records,
// and TimeZone holds the TimeZone's Identifier (its natural key), instead of
// the records.
type OperatingHoursDto struct {
	Id       id.ID                        `json:"id"`
	Days     id.ID                        `json:"days"`
	Hours    id.ID                        `json:"hours"`
	TimeZone string                       `json:"time-zone"`
	Clock    optioner.Option[ClockFormat] `json:"clock,omitzero"`
}

// Validate applies the OperatingHours rules, with Days and Hours checked as
// IDs and TimeZone checked as a time zone Identifier. Each failure wraps
// ErrInvalidOperatingHours and the field's sentinel (ErrId, ErrDays, etc.).
func (this OperatingHoursDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errOperatingHoursIdFn("%w", err))
	}

	if err := this.Days.Validate(); err != nil {
		errs = append(errs, errOperatingHoursDaysFn("%w", err))
	}

	if err := this.Hours.Validate(); err != nil {
		errs = append(errs, errOperatingHoursHoursFn("%w", err))
	}

	if err := timeZoneIdentifierValidation.Validate(this.TimeZone); err != nil {
		errs = append(errs, errOperatingHoursTimeZoneFn("%w", err))
	}

	if this.Clock.Defined() {
		if err := this.Clock.Get().Validate(); err != nil {
			errs = append(errs, errOperatingHoursClockFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this OperatingHoursDto) MarshalJSON() ([]byte, error) {
	type alias OperatingHoursDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// OperatingHoursDto. A JSON null leaves the OperatingHoursDto unchanged.
func (this *OperatingHoursDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias OperatingHoursDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := OperatingHoursDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Days, Hours, and TimeZone and returns the validated
// OperatingHours. Every resolution failure is reported and wraps
// resolver.ErrResolve. TimeZones can be passed as the timeZones resolver.
func (this OperatingHoursDto) ToModel(
	days resolver.Resolver[id.ID, DayOfWeekCollection],
	hours resolver.Resolver[id.ID, HourOfDayRange],
	timeZones resolver.Resolver[string, TimeZone],
) (OperatingHours, error) {
	if err := this.Validate(); err != nil {
		return OperatingHours{}, err
	}

	var errs []error

	resolvedDays, err := resolver.One(days, this.Days)

	if err != nil {
		errs = append(errs, fmt.Errorf("days %w", err))
	}

	resolvedHours, err := resolver.One(hours, this.Hours)

	if err != nil {
		errs = append(errs, fmt.Errorf("hours %w", err))
	}

	resolvedTimeZone, err := resolver.One(timeZones, this.TimeZone)

	if err != nil {
		errs = append(errs, fmt.Errorf("time zone %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return OperatingHours{}, err
	}

	operatingHours := OperatingHours{
		Id:       this.Id,
		Days:     resolvedDays,
		Hours:    resolvedHours,
		TimeZone: resolvedTimeZone,
		Clock:    this.Clock,
	}

	if err := operatingHours.Validate(); err != nil {
		return OperatingHours{}, err
	}

	return operatingHours, nil
}

// ToDto returns the OperatingHoursDto for this OperatingHours.
func (this OperatingHours) ToDto() OperatingHoursDto {
	return OperatingHoursDto{
		Id:       this.Id,
		Days:     this.Days.Id,
		Hours:    this.Hours.Id,
		TimeZone: this.TimeZone.Identifier,
		Clock:    this.Clock,
	}
}

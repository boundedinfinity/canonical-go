// Package meeting implements the Meeting entity.
//
// Source of truth: canonical-entities/docs/meeting/meeting.md
package meeting

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	organizersValidation        = validation.Slice[person.Person]("organizers").Min(1)
	attendeesValidation         = validation.Slice[person.Person]("attendees").Min(1)
	interestedPartiesValidation = validation.Slice[person.Person]("interested-parties").Min(1)
	locationValidation          = validation.String[string]("location").Min(1).Max(100)

	// ErrInvalid is wrapped by every Meeting validation error.
	ErrInvalid           = errorer.New("invalid meeting")
	ErrTime              = errorer.New("time")
	ErrOrganizers        = errorer.New("organizers")
	ErrAttendees         = errorer.New("attendees")
	ErrInterestedParties = errorer.New("interested-parties")
	ErrLocation          = errorer.New("location")
	ErrURL               = errorer.New("url")
	ErrDescription       = errorer.New("description")

	errIdFn                = errorer.Func(ErrInvalid, id.ErrInvalid)
	errTimeFn              = errorer.Func(ErrInvalid, ErrTime)
	errOrganizersFn        = errorer.Func(ErrInvalid, ErrOrganizers)
	errAttendeesFn         = errorer.Func(ErrInvalid, ErrAttendees)
	errInterestedPartiesFn = errorer.Func(ErrInvalid, ErrInterestedParties)
	errLocationFn          = errorer.Func(ErrInvalid, ErrLocation)
	errURLFn               = errorer.Func(ErrInvalid, ErrURL)
	errDescriptionFn       = errorer.Func(ErrInvalid, ErrDescription)
)

// Meeting is a gathering of people at a set time, such as a video call or a
// room booking, with organizers and attendees. The people aren't owned.
type Meeting struct {
	Id                id.ID                                    `json:"id"`
	Time              time.DateTimeRange                       `json:"time"`
	Organizers        []person.Person                          `json:"organizers"`
	Attendees         optioner.Option[[]person.Person]         `json:"attendees,omitzero"`
	InterestedParties optioner.Option[[]person.Person]         `json:"interested-parties,omitzero"`
	Location          optioner.Option[string]                  `json:"location,omitzero"`
	URL               optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description       optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Every list must be unique
// by person ID.
func (this Meeting) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Time.Validate(); err != nil {
		errs = append(errs, errTimeFn("%w", err))
	}

	if err := organizersValidation.Validate(this.Organizers); err != nil {
		errs = append(errs, errOrganizersFn("%w", err))
	}

	seenOrganizers := map[id.ID]int{}

	for i, organizer := range this.Organizers {
		if err := organizer.Validate(); err != nil {
			errs = append(errs, errOrganizersFn("[%d] %w", i, err))
		}

		if j, ok := seenOrganizers[organizer.Id]; ok {
			errs = append(errs, errOrganizersFn("[%d] repeats [%d]", i, j))
		} else {
			seenOrganizers[organizer.Id] = i
		}
	}

	if this.Attendees.Defined() {
		people := this.Attendees.Get()

		if err := attendeesValidation.Validate(people); err != nil {
			errs = append(errs, errAttendeesFn("%w", err))
		}

		seenAttendees := map[id.ID]int{}

		for i, attendee := range people {
			if err := attendee.Validate(); err != nil {
				errs = append(errs, errAttendeesFn("[%d] %w", i, err))
			}

			if j, ok := seenAttendees[attendee.Id]; ok {
				errs = append(errs, errAttendeesFn("[%d] repeats [%d]", i, j))
			} else {
				seenAttendees[attendee.Id] = i
			}
		}
	}

	if this.InterestedParties.Defined() {
		people := this.InterestedParties.Get()

		if err := interestedPartiesValidation.Validate(people); err != nil {
			errs = append(errs, errInterestedPartiesFn("%w", err))
		}

		seenInterested := map[id.ID]int{}

		for i, interested := range people {
			if err := interested.Validate(); err != nil {
				errs = append(errs, errInterestedPartiesFn("[%d] %w", i, err))
			}

			if j, ok := seenInterested[interested.Id]; ok {
				errs = append(errs, errInterestedPartiesFn("[%d] repeats [%d]", i, j))
			} else {
				seenInterested[interested.Id] = i
			}
		}
	}

	if this.Location.Defined() {
		if err := locationValidation.Validate(this.Location.Get()); err != nil {
			errs = append(errs, errLocationFn("%w", err))
		}
	}

	if this.URL.Defined() {
		if err := this.URL.Get().Validate(); err != nil {
			errs = append(errs, errURLFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// Duration returns how long the meeting lasts, from the start of Time to its
// end.
func (this Meeting) Duration() time.Duration {
	total := this.Time.End.Time().Sub(this.Time.Start.Time())
	seconds := int64(total.Seconds())

	return time.MustParseDuration(fmt.Sprintf("PT%dH%dM%dS", seconds/3600, (seconds%3600)/60, seconds%60))
}

// MarshalJSON implements json.Marshaler.
func (this Meeting) MarshalJSON() ([]byte, error) {
	type alias Meeting
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Meeting.
// The receiver is unchanged on error or JSON null.
func (this *Meeting) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Meeting
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	meeting := Meeting(decoded)

	if err := meeting.Validate(); err != nil {
		return err
	}

	*this = meeting
	return nil
}

// New returns a validated Meeting with a new ID. Pass nil for optional lists,
// and optioner.None for any other part that is not present.
func New(
	when time.DateTimeRange,
	organizers []person.Person,
	attendees []person.Person,
	interestedParties []person.Person,
	location optioner.Option[string],
	link optioner.Option[url.URL],
	desc optioner.Option[description.Description],
) (Meeting, error) {
	meeting := Meeting{
		Id:                id.Random(),
		Time:              when,
		Organizers:        organizers,
		Attendees:         optioner.OfSlice(attendees),
		InterestedParties: optioner.OfSlice(interestedParties),
		Location:          location,
		URL:               link,
		Description:       desc,
	}

	if err := meeting.Validate(); err != nil {
		return Meeting{}, err
	}

	return meeting, nil
}

// MustNew is like New but panics if the Meeting is invalid.
func MustNew(
	when time.DateTimeRange,
	organizers []person.Person,
	attendees []person.Person,
	interestedParties []person.Person,
	location optioner.Option[string],
	link optioner.Option[url.URL],
	desc optioner.Option[description.Description],
) Meeting {
	meeting, err := New(when, organizers, attendees, interestedParties, location, link, desc)

	if err != nil {
		panic(err)
	}

	return meeting
}

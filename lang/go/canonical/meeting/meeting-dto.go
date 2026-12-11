package meeting

// Source of truth: canonical-entities/docs/meeting/meeting.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	organizerIdsValidation       = validation.Slice[id.ID]("organizers").Min(1)
	attendeeIdsValidation        = validation.Slice[id.ID]("attendees").Min(1)
	interestedPartyIdsValidation = validation.Slice[id.ID]("interested-parties").Min(1)
)

// MeetingDto is the data transfer object for Meeting. Organizers, Attendees
// and InterestedParties hold the IDs of the person.Person records instead of
// the records.
type MeetingDto struct {
	Id                id.ID                                    `json:"id"`
	Time              time.DateTimeRange                       `json:"time"`
	Organizers        []id.ID                                  `json:"organizers"`
	Attendees         optioner.Option[[]id.ID]                 `json:"attendees,omitzero"`
	InterestedParties optioner.Option[[]id.ID]                 `json:"interested-parties,omitzero"`
	Location          optioner.Option[string]                  `json:"location,omitzero"`
	URL               optioner.Option[url.URL]                 `json:"url,omitzero"`
	Description       optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the Meeting rules, with the people lists checked as IDs.
func (this MeetingDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := this.Time.Validate(); err != nil {
		errs = append(errs, errTimeFn("%w", err))
	}

	if err := organizerIdsValidation.Validate(this.Organizers); err != nil {
		errs = append(errs, errOrganizersFn("%w", err))
	}

	seenOrganizers := map[id.ID]int{}

	for i, organizer := range this.Organizers {
		if err := organizer.Validate(); err != nil {
			errs = append(errs, errOrganizersFn("[%d] %w", i, err))
		}

		if j, ok := seenOrganizers[organizer]; ok {
			errs = append(errs, errOrganizersFn("[%d] repeats [%d]", i, j))
		} else {
			seenOrganizers[organizer] = i
		}
	}

	if this.Attendees.Defined() {
		attendees := this.Attendees.Get()

		if err := attendeeIdsValidation.Validate(attendees); err != nil {
			errs = append(errs, errAttendeesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, attendee := range attendees {
			if err := attendee.Validate(); err != nil {
				errs = append(errs, errAttendeesFn("[%d] %w", i, err))
			}

			if j, ok := seen[attendee]; ok {
				errs = append(errs, errAttendeesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[attendee] = i
			}
		}
	}

	if this.InterestedParties.Defined() {
		parties := this.InterestedParties.Get()

		if err := interestedPartyIdsValidation.Validate(parties); err != nil {
			errs = append(errs, errInterestedPartiesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, party := range parties {
			if err := party.Validate(); err != nil {
				errs = append(errs, errInterestedPartiesFn("[%d] %w", i, err))
			}

			if j, ok := seen[party]; ok {
				errs = append(errs, errInterestedPartiesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[party] = i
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

// MarshalJSON implements json.Marshaler.
func (this MeetingDto) MarshalJSON() ([]byte, error) {
	type alias MeetingDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// MeetingDto.
func (this *MeetingDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MeetingDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := MeetingDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves every person list with the one people resolver and returns
// the validated Meeting.
func (this MeetingDto) ToModel(people personResolver) (Meeting, error) {
	if err := this.Validate(); err != nil {
		return Meeting{}, err
	}

	var errs []error

	organizers, err := resolve.All(people, this.Organizers)

	if err != nil {
		errs = append(errs, fmt.Errorf("organizers %w", err))
	}

	attendees, err := resolve.OptionAll(people, this.Attendees)

	if err != nil {
		errs = append(errs, fmt.Errorf("attendees %w", err))
	}

	parties, err := resolve.OptionAll(people, this.InterestedParties)

	if err != nil {
		errs = append(errs, fmt.Errorf("interested-parties %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Meeting{}, err
	}

	meeting := Meeting{
		Id:                this.Id,
		Time:              this.Time,
		Organizers:        organizers,
		Attendees:         attendees,
		InterestedParties: parties,
		Location:          this.Location,
		URL:               this.URL,
		Description:       this.Description,
	}

	if err := meeting.Validate(); err != nil {
		return Meeting{}, err
	}

	return meeting, nil
}

// ToDto returns the MeetingDto for this Meeting.
func (this Meeting) ToDto() MeetingDto {
	return MeetingDto{
		Id:                this.Id,
		Time:              this.Time,
		Organizers:        personIds(this.Organizers),
		Attendees:         optioner.Map(this.Attendees, personIds),
		InterestedParties: optioner.Map(this.InterestedParties, personIds),
		Location:          this.Location,
		URL:               this.URL,
		Description:       this.Description,
	}
}

type personResolver = resolve.Resolver[id.ID, person.Person]

func personIds(people []person.Person) []id.ID {
	ids := make([]id.ID, len(people))

	for i, p := range people {
		ids[i] = p.Id
	}

	return ids
}

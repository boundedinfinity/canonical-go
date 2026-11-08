package name

// Source of truth: domain-model/person/name/race.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	raceNameValidation = validation.String[string]("name").Min(3).Max(49)

	// ErrInvalidRace is wrapped by every Race validation error. The field
	// sentinels ErrId and ErrName are shared with Name and NameRange.
	ErrInvalidRace = errorer.New("invalid race")

	errRaceIdFn   = errorer.Func(ErrInvalidRace, id.ErrInvalid)
	errRaceNameFn = errorer.Func(ErrInvalidRace, ErrName)
)

// Race is a race.
type Race struct {
	Id   id.ID  `json:"id"`
	Name string `json:"name"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidRace and the field's sentinel (ErrId or
// ErrName). Lengths are counted in characters (runes), not bytes.
func (this Race) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errRaceIdFn("%w", err))
	}

	if err := raceNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errRaceNameFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Race) MarshalJSON() ([]byte, error) {
	type alias Race
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Race. A JSON null leaves the Race unchanged.
func (this *Race) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Race
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	race := Race(decoded)

	if err := race.Validate(); err != nil {
		return err
	}

	*this = race
	return nil
}

// NewRace returns a validated Race with a new ID.
func NewRace(name string) (Race, error) {
	race := Race{
		Id:   id.New(),
		Name: name,
	}

	if err := race.Validate(); err != nil {
		return Race{}, err
	}

	return race, nil
}

// MustNewRace is like NewRace but panics if the Race is
// invalid.
func MustNewRace(name string) Race {
	race, err := NewRace(name)

	if err != nil {
		panic(err)
	}

	return race
}

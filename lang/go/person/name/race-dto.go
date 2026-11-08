package name

// Source of truth: domain-model/person/name/race.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// RaceDto is the data transfer object for Race. Race holds no
// other Entities, so RaceDto has the same fields.
type RaceDto struct {
	Id   id.ID  `json:"id"`
	Name string `json:"name"`
}

// Validate applies the Race rules; see Race.Validate.
func (this RaceDto) Validate() error {
	return Race(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this RaceDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(Race(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// RaceDto, with the same rules as Race.UnmarshalJSON.
// A JSON null leaves the RaceDto unchanged.
func (this *RaceDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var race Race

	if err := json.Unmarshal(data, &race); err != nil {
		return err
	}

	*this = RaceDto(race)
	return nil
}

// ToModel returns the validated Race for this RaceDto.
func (this RaceDto) ToModel() (Race, error) {
	race := Race(this)

	if err := race.Validate(); err != nil {
		return Race{}, err
	}

	return race, nil
}

// ToDto returns the RaceDto for this Race.
func (this Race) ToDto() RaceDto {
	return RaceDto(this)
}

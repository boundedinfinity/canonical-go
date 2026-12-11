package geographic_coordinate

// Source of truth: canonical-entities/docs/location/geographic-coordinate/geographic-coordinate.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// GeographicCoordinateDto holds the accuracy as a LengthDto, so the canonical
// struct refers to a length unit by ID instead of carrying it inline.
type GeographicCoordinateDto struct {
	Latitude  float64                           `json:"latitude"`
	Longitude float64                           `json:"longitude"`
	Altitude  optioner.Option[float64]          `json:"altitude,omitzero"`
	Accuracy  optioner.Option[length.LengthDto] `json:"accuracy,omitzero"`
}

// Validate applies the GeographicCoordinate rules, checking the accuracy as a
// LengthDto.
func (this GeographicCoordinateDto) Validate() error {
	coordinate := GeographicCoordinate{
		Latitude:  this.Latitude,
		Longitude: this.Longitude,
		Altitude:  this.Altitude,
		Accuracy:  optioner.None[length.Length](),
	}

	if this.Accuracy.Defined() {
		if err := this.Accuracy.Get().Validate(); err != nil {
			return errAccuracyFn("%w", err)
		}
	}

	return coordinate.Validate()
}

// MarshalJSON implements json.Marshaler, writing an object rather than a geo URI
// so the accuracy can be a reference.
func (this GeographicCoordinateDto) MarshalJSON() ([]byte, error) {
	type alias GeographicCoordinateDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *GeographicCoordinateDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias GeographicCoordinateDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := GeographicCoordinateDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves the accuracy's length unit and returns the validated
// GeographicCoordinate.
func (this GeographicCoordinateDto) ToModel(units resolve.Resolver[id.ID, length.LengthUnit]) (GeographicCoordinate, error) {
	coordinate := GeographicCoordinate{
		Latitude:  this.Latitude,
		Longitude: this.Longitude,
		Altitude:  this.Altitude,
		Accuracy:  optioner.None[length.Length](),
	}

	if this.Accuracy.Defined() {
		accuracy, err := this.Accuracy.Get().ToModel(units)

		if err != nil {
			return GeographicCoordinate{}, err
		}

		coordinate.Accuracy = optioner.Some(accuracy)
	}

	if err := coordinate.Validate(); err != nil {
		return GeographicCoordinate{}, err
	}

	return coordinate, nil
}

// ToDto returns the GeographicCoordinateDto for this GeographicCoordinate.
func (this GeographicCoordinate) ToDto() GeographicCoordinateDto {
	dto := GeographicCoordinateDto{
		Latitude:  this.Latitude,
		Longitude: this.Longitude,
		Altitude:  this.Altitude,
		Accuracy:  optioner.None[length.LengthDto](),
	}

	if this.Accuracy.Defined() {
		dto.Accuracy = optioner.Some(this.Accuracy.Get().ToDto())
	}

	return dto
}

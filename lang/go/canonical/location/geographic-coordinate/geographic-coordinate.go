// Package geographic_coordinate implements the GeographicCoordinate
// canonical-struct.
//
// Source of truth: canonical-entities/docs/location/geographic-coordinate/geographic-coordinate.md
package geographic_coordinate

import (
	"encoding/json"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	latitudeValidation  = validation.Float[float64]("latitude").Min(-90).Max(90)
	longitudeValidation = validation.Float[float64]("longitude").Min(-180).Max(180)

	geoText = regexp.MustCompile(`^geo:-?[0-9]{1,2}(\.[0-9]+)?,-?[0-9]{1,3}(\.[0-9]+)?(,-?[0-9]+(\.[0-9]+)?)?(;u=[0-9]+(\.[0-9]+)?)?$`)

	// ErrInvalid is wrapped by every GeographicCoordinate error.
	ErrInvalid   = errorer.New("invalid geographic coordinate")
	ErrLatitude  = errorer.New("latitude")
	ErrLongitude = errorer.New("longitude")
	ErrAccuracy  = errorer.New("accuracy")
	ErrFormat    = errorer.New("format")

	errLatitudeFn  = errorer.Func(ErrInvalid, ErrLatitude)
	errLongitudeFn = errorer.Func(ErrInvalid, ErrLongitude)
	errAccuracyFn  = errorer.Func(ErrInvalid, ErrAccuracy)
	errFormatFn    = errorer.Func(ErrInvalid, ErrFormat)
)

// GeographicCoordinate is a position on the Earth's surface as a latitude and
// longitude on WGS 84, with an optional altitude and accuracy.
type GeographicCoordinate struct {
	Latitude  float64                        `json:"latitude"`
	Longitude float64                        `json:"longitude"`
	Altitude  optioner.Option[float64]       `json:"altitude,omitzero"`
	Accuracy  optioner.Option[length.Length] `json:"accuracy,omitzero"`
}

// Validate checks every field. Accuracy, when present, must be a valid Length
// with an amount greater than 0.
func (this GeographicCoordinate) Validate() error {
	var errs []error

	if err := latitudeValidation.Validate(this.Latitude); err != nil {
		errs = append(errs, errLatitudeFn("%w", err))
	}

	if err := longitudeValidation.Validate(this.Longitude); err != nil {
		errs = append(errs, errLongitudeFn("%w", err))
	}

	if this.Accuracy.Defined() {
		if err := this.Accuracy.Get().Validate(); err != nil {
			errs = append(errs, errAccuracyFn("%w", err))
		} else if this.Accuracy.Get().Amount <= 0 {
			errs = append(errs, errAccuracyFn("amount must be > 0"))
		}
	}

	return errorer.Join(errs...)
}

// String returns the RFC 5870 geo URI, e.g. "geo:40.6892,-74.0445,93.5;u=5".
func (this GeographicCoordinate) String() string {
	s := "geo:" + formatFloat(this.Latitude) + "," + formatFloat(this.Longitude)

	if this.Altitude.Defined() {
		s += "," + formatFloat(this.Altitude.Get())
	}

	if this.Accuracy.Defined() {
		if metres, ok := metresOf(this.Accuracy.Get()); ok {
			s += ";u=" + formatFloat(metres)
		}
	}

	return s
}

// Distance returns the shortest distance along the WGS 84 ellipsoid between
// the two positions, in metres, using Vincenty's inverse formula. Altitude is
// ignored.
func (this GeographicCoordinate) Distance(other GeographicCoordinate) length.Length {
	metres := vincenty(this.Latitude, this.Longitude, other.Latitude, other.Longitude)

	if unit, ok := metreUnit(); ok {
		return length.Length{Amount: metres, Unit: unit}
	}

	return length.ZeroLength
}

// MarshalJSON implements json.Marshaler, encoding the geo URI.
func (this GeographicCoordinate) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. A JSON null leaves the coordinate
// unchanged.
func (this *GeographicCoordinate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errFormatFn("%w", err)
	}

	coordinate, err := Parse(string(s))

	if err != nil {
		return err
	}

	*this = coordinate
	return nil
}

// Parse reads an RFC 5870 geo URI into a GeographicCoordinate, with Accuracy in
// metres.
func Parse(s string) (GeographicCoordinate, error) {
	text := strings.TrimSpace(s)

	if !geoText.MatchString(text) {
		return GeographicCoordinate{}, errFormatFn("%q", s)
	}

	body := strings.TrimPrefix(text, "geo:")
	accuracyPart := ""

	if i := strings.Index(body, ";u="); i >= 0 {
		accuracyPart = body[i+3:]
		body = body[:i]
	}

	parts := strings.Split(body, ",")

	latitude, err := strconv.ParseFloat(parts[0], 64)

	if err != nil {
		return GeographicCoordinate{}, errLatitudeFn("%q: %w", s, err)
	}

	longitude, err := strconv.ParseFloat(parts[1], 64)

	if err != nil {
		return GeographicCoordinate{}, errLongitudeFn("%q: %w", s, err)
	}

	coordinate := GeographicCoordinate{
		Latitude:  latitude,
		Longitude: longitude,
		Altitude:  optioner.None[float64](),
		Accuracy:  optioner.None[length.Length](),
	}

	if len(parts) > 2 {
		altitude, err := strconv.ParseFloat(parts[2], 64)

		if err != nil {
			return GeographicCoordinate{}, errFormatFn("%q: %w", s, err)
		}

		coordinate.Altitude = optioner.Some(altitude)
	}

	if accuracyPart != "" {
		metres, err := strconv.ParseFloat(accuracyPart, 64)

		if err != nil {
			return GeographicCoordinate{}, errAccuracyFn("%q: %w", s, err)
		}

		unit, ok := metreUnit()

		if !ok {
			return GeographicCoordinate{}, errAccuracyFn("%q: no metre unit", s)
		}

		coordinate.Accuracy = optioner.Some(length.Length{Amount: metres, Unit: unit})
	}

	if err := coordinate.Validate(); err != nil {
		return GeographicCoordinate{}, err
	}

	return coordinate, nil
}

// MustParse is like Parse but panics on error.
func MustParse(s string) GeographicCoordinate {
	coordinate, err := Parse(s)

	if err != nil {
		panic(err)
	}

	return coordinate
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func metreUnit() (length.LengthUnit, bool) {
	for _, unit := range length.LengthUnits {
		if symbol, ok := unit.Symbol(); ok && symbol == "m" {
			return unit, true
		}
	}

	return length.LengthUnit{}, false
}

func metresOf(l length.Length) (float64, bool) {
	metres, ok := l.Unit.Metres()

	if !ok {
		return 0, false
	}

	value, ok := new(big.Rat).SetFrac(metres.Num(), metres.Denom()).Float64()

	if !ok {
		return 0, false
	}

	return value * l.Amount, true
}

// vincenty implements the inverse Vincenty formula on the WGS 84 ellipsoid.
func vincenty(lat1, lon1, lat2, lon2 float64) float64 {
	const (
		a = 6378137.0
		b = 6356752.314245
		f = 1 / 298.257223563
	)

	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	l := (lon2 - lon1) * math.Pi / 180

	u1 := math.Atan((1 - f) * math.Tan(phi1))
	u2 := math.Atan((1 - f) * math.Tan(phi2))

	sinU1, cosU1 := math.Sin(u1), math.Cos(u1)
	sinU2, cosU2 := math.Sin(u2), math.Cos(u2)

	lambda := l
	lambdaPrev := math.Inf(1)
	iterations := 0

	var sinSigma, cosSigma, sigma, cos2Alpha, cos2SigmaM float64

	for math.Abs(lambda-lambdaPrev) > 1e-12 && iterations < 200 {
		sinLambda, cosLambda := math.Sin(lambda), math.Cos(lambda)

		sinSigma = math.Sqrt((cosU2*sinLambda)*(cosU2*sinLambda) +
			(cosU1*sinU2-sinU1*cosU2*cosLambda)*(cosU1*sinU2-sinU1*cosU2*cosLambda))

		if sinSigma == 0 {
			return 0
		}

		cosSigma = sinU1*sinU2 + cosU1*cosU2*cosLambda
		sigma = math.Atan2(sinSigma, cosSigma)
		sinAlpha := cosU1 * cosU2 * sinLambda / sinSigma
		cos2Alpha = 1 - sinAlpha*sinAlpha
		cos2SigmaM = cosSigma - 2*sinU1*sinU2/cos2Alpha

		c := f / 16 * cos2Alpha * (4 + f*(4-3*cos2Alpha))
		lambdaPrev = lambda
		lambda = l + (1-c)*f*sinAlpha*(sigma+c*sinSigma*(cos2SigmaM+c*cosSigma*(-1+2*cos2SigmaM*cos2SigmaM)))

		iterations++
	}

	uSquared := cos2Alpha * (a*a - b*b) / (b * b)
	A := 1 + uSquared/16384*(4096+uSquared*(-768+uSquared*(320-175*uSquared)))
	B := uSquared / 1024 * (256 + uSquared*(-128+uSquared*(74-47*uSquared)))
	deltaSigma := B * sinSigma * (cos2SigmaM + B/4*(cosSigma*(-1+2*cos2SigmaM*cos2SigmaM)-
		B/6*cos2SigmaM*(-3+4*sinSigma*sinSigma)*(-3+4*cos2SigmaM*cos2SigmaM)))

	return b * A * (sigma - deltaSigma)
}

func (this GeographicCoordinate) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

func (this *GeographicCoordinate) UnmarshalText(b []byte) error {
	coordinate, err := Parse(string(b))

	if err != nil {
		return err
	}

	*this = coordinate
	return nil
}

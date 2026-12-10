package time

// Source of truth: the data file named by
// canonical-entities/docs/measurement/time/time-zone.md's package notes. The
// spec has no data file of its own; this is the package's copy of the zone
// identifiers the spec's operations are exercised with.

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// TimeZoneJSON is the embedded copy of time-zone.json: the time zones, as a
// JSON array of TimeZoneDto.
//
//go:embed time-zone.json
var TimeZoneJSON []byte

// TimeZones holds every time zone in the embedded data, in file order.
var TimeZones = mustLoadTimeZones()

func mustLoadTimeZones() []TimeZone {
	var dtos []TimeZoneDto

	if err := json.Unmarshal(TimeZoneJSON, &dtos); err != nil {
		panic(fmt.Errorf("time: loading time zones: %w", err))
	}

	zones := make([]TimeZone, len(dtos))
	seen := make(map[string]int, len(dtos))

	for i, dto := range dtos {
		zone, err := dto.ToModel()

		if err != nil {
			panic(fmt.Errorf("time: time zone %d: %w", i, err))
		}

		if j, ok := seen[zone.Identifier]; ok {
			panic(fmt.Errorf("time: time zone %d repeats identifier %q from %d", i, zone.Identifier, j))
		}

		seen[zone.Identifier] = i
		zones[i] = zone
	}

	return zones
}

// GetTimeZone returns the time zone with the given identifier.
func GetTimeZone(identifier string) (TimeZone, bool) {
	for _, zone := range TimeZones {
		if zone.Identifier == identifier {
			return zone, true
		}
	}

	return TimeZone{}, false
}

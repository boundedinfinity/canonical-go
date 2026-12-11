package iso_3166_2_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/stretchr/testify/require"
)

// country returns the ISO 3166-1 entry for alpha2.
func country(t *testing.T, alpha2 string) iso_3166.ISO3166 {
	t.Helper()

	c, ok := iso_3166.CountryCodes.Get(alpha2)
	require.True(t, ok, alpha2)

	return c
}

// alabama returns a valid US-AL entry.
func alabama(t *testing.T) iso_3166_2.ISO31662 {
	t.Helper()

	return iso_3166_2.ISO31662{
		Id:      id.Random(),
		Code:    "US-AL",
		Country: country(t, "US"),
		Name:    "Alabama",
	}
}

// validDto returns a valid US-AL DTO.
func validDto() iso_3166_2.ISO31662Dto {
	return iso_3166_2.ISO31662Dto{
		Id:      id.Random(),
		Code:    "US-AL",
		Country: "US",
		Name:    "Alabama",
	}
}

package id_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/stretchr/testify/assert"
)

func Test_URI_Parse(t *testing.T) {
	valid := []string{
		"https://example.com/docs?page=2#top",
		"mailto:name@example.com",
		"urn:isbn:0451450523",
		"https://example.com/caf%C3%A9",
		"http://[::1]:8080/health",
	}
	invalid := []string{
		"example.com/docs",
		"../docs/page.html",
		"https://example.com/café",
		"https://example.com/a b",
		"https://example.com/%G1",
		"",
	}

	for _, s := range valid {
		t.Run("valid "+s, func(tt *testing.T) {
			uri, err := id.ParseURI(" " + s + " ")
			assert.NoError(tt, err)
			assert.Equal(tt, s, uri.String())
		})
	}

	for _, s := range invalid {
		t.Run("invalid "+s, func(tt *testing.T) {
			_, err := id.ParseURI(s)
			assert.ErrorIs(tt, err, id.ErrInvalidURI)
		})
	}
}

func Test_URI_Scheme_and_Normalize(t *testing.T) {
	assert.Equal(t, "https", id.MustParseURI("HTTPS://example.com").Scheme())
	assert.Equal(t, "mailto", id.MustParseURI("mailto:name@example.com").Scheme())

	assert.Equal(t, id.URI("https://example.com/~user"), id.MustParseURI("HTTPS://Example.com/a/../%7euser").Normalize())
	assert.Equal(t, id.URI("https://example.com/%2F"), id.MustParseURI("https://example.com/%2f").Normalize())
}

func Test_URI_JSON(t *testing.T) {
	actual := id.MustParseURI("https://example.com/docs")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"https://example.com/docs"`, string(raw))

	var decoded id.URI
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	unchanged := actual
	assert.NoError(t, json.Unmarshal([]byte("null"), &unchanged))
	assert.Equal(t, actual, unchanged)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"nope"`), &decoded), id.ErrInvalidURI)
}

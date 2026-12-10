package url_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	"github.com/stretchr/testify/assert"
)

func Test_URL_Parse(t *testing.T) {
	valid := []string{
		"https://example.com/",
		"https://example.com/docs/page?id=7#intro",
		"http://[::1]:8080/health",
		"https://xn--bcher-kva.example/",
	}
	invalid := []string{
		"https://example.com",
		"HTTPS://Example.com/",
		"https://example.com:443/",
		"https://user:pass@example.com/",
		"ftp://example.com/file",
		"https://example.com/a b",
		"",
	}

	for _, s := range valid {
		t.Run("valid "+s, func(tt *testing.T) {
			u, err := url.Parse(" " + s + " ")
			assert.NoError(tt, err)
			assert.Equal(tt, s, u.String())
		})
	}

	for _, s := range invalid {
		t.Run("invalid "+s, func(tt *testing.T) {
			_, err := url.Parse(s)
			assert.ErrorIs(tt, err, url.ErrInvalid)
		})
	}
}

func Test_URL_JSON(t *testing.T) {
	actual := url.MustParse("https://example.com/docs")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"https://example.com/docs"`, string(raw))

	var decoded url.URL
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"nope"`), &decoded), url.ErrInvalid)
}

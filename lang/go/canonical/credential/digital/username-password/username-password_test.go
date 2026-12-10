package usernamepassword_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-data"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func testChallengeData() challengedata.ChallengeData {
	return challengedata.MustNew([]challengequestion.ChallengeQuestion{
		challengequestion.MustNew("What is your mother's maiden name?", "Smith"),
	}, "", nil)
}

func testEmail() emailaddress.EmailAddress {
	return emailaddress.MustNew("owner@example.com", "", nil, optioner.None[modeltime.DateTimeRange]())
}

func validCredential(fn func(*usernamepassword.UsernamePassword)) usernamepassword.UsernamePassword {
	value := usernamepassword.UsernamePassword{Id: idpkg.MustParse(testId), Username: "ada", Password: "s3cret"}
	fn(&value)
	return value
}

func Test_UsernamePassword_Validate(t *testing.T) {
	l := label.MustNew("Personal", []string{"PE"}, "")

	tcs := []struct {
		name  string
		input usernamepassword.UsernamePassword
		errs  []error
	}{
		{name: "required only", input: validCredential(func(*usernamepassword.UsernamePassword) {})},
		{name: "all fields", input: validCredential(func(c *usernamepassword.UsernamePassword) {
			c.ChallengeData = optioner.Some(testChallengeData())
			c.BackupEmail = optioner.Some(testEmail())
			c.URL = optioner.Some(url.MustParse("https://accounts.example.com/"))
			c.Description = optioner.Some(description.Description("Home banking."))
			c.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "nil id is valid", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Id = idpkg.Zero() })},
		{name: "username empty", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Username = "" }), errs: []error{usernamepassword.ErrUsername}},
		{name: "username too long", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Username = strings.Repeat("a", 255) }), errs: []error{usernamepassword.ErrUsername}},
		{name: "password empty", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Password = "" }), errs: []error{usernamepassword.ErrPassword}},
		{name: "password too long", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Password = strings.Repeat("a", 1025) }), errs: []error{usernamepassword.ErrPassword}},
		{name: "challenge data invalid", input: validCredential(func(c *usernamepassword.UsernamePassword) {
			question := challengequestion.MustNew("What is your pet's name?", "Rex")
			c.ChallengeData = optioner.Some(challengedata.ChallengeData{Id: idpkg.Random(), Questions: []challengequestion.ChallengeQuestion{question, question}})
		}), errs: []error{usernamepassword.ErrChallengeData}},
		{name: "backup email invalid", input: validCredential(func(c *usernamepassword.UsernamePassword) {
			c.BackupEmail = optioner.Some(emailaddress.EmailAddress{Id: idpkg.Random()})
		}), errs: []error{usernamepassword.ErrBackupEmail}},
		{name: "url invalid", input: validCredential(func(c *usernamepassword.UsernamePassword) {
			c.URL = optioner.Some(url.URL("not-a-url"))
		}), errs: []error{usernamepassword.ErrUrl}},
		{name: "description empty", input: validCredential(func(c *usernamepassword.UsernamePassword) {
			c.Description = optioner.Some(description.Description(""))
		}), errs: []error{usernamepassword.ErrDescription}},
		{name: "labels empty", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Labels = optioner.Some([]label.Label{}) }), errs: []error{usernamepassword.ErrLabels}},
		{name: "label repeated", input: validCredential(func(c *usernamepassword.UsernamePassword) { c.Labels = optioner.Some([]label.Label{l, l}) }), errs: []error{usernamepassword.ErrLabels}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, usernamepassword.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_UsernamePassword_New(t *testing.T) {
	// The spec trims Username but keeps Password exactly as given.
	actual, err := usernamepassword.New("  ada  ", "  s3cret  ", optioner.None[challengedata.ChallengeData](), optioner.None[emailaddress.EmailAddress](), optioner.None[url.URL](), " Home banking. ", nil)
	assert.NoError(t, err)
	assert.Equal(t, "ada", actual.Username)
	assert.Equal(t, "  s3cret  ", actual.Password)
	assert.Equal(t, optioner.Some(description.Description("Home banking.")), actual.Description)
	assert.False(t, actual.ChallengeData.Defined())
	assert.False(t, actual.BackupEmail.Defined())
	assert.False(t, actual.Labels.Defined())

	_, err = usernamepassword.New("ada", "", optioner.None[challengedata.ChallengeData](), optioner.None[emailaddress.EmailAddress](), optioner.None[url.URL](), "", nil)
	assert.ErrorIs(t, err, usernamepassword.ErrPassword)

	assert.Panics(t, func() {
		usernamepassword.MustNew("", "s3cret", optioner.None[challengedata.ChallengeData](), optioner.None[emailaddress.EmailAddress](), optioner.None[url.URL](), "", nil)
	})
}

func Test_UsernamePassword_JSON_and_DTO(t *testing.T) {
	l := label.MustNew("Personal", []string{"PE"}, "")
	challenge := testChallengeData()
	email := testEmail()

	actual := validCredential(func(c *usernamepassword.UsernamePassword) {
		c.ChallengeData = optioner.Some(challenge)
		c.BackupEmail = optioner.Some(email)
		c.Labels = optioner.Some([]label.Label{l})
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "challenge-data")
	assert.Contains(t, fields, "backup-email")
	assert.Contains(t, fields, "labels")

	var decoded usernamepassword.UsernamePassword
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	challenges := usernamepassword.Func[idpkg.ID, challengedata.ChallengeData](func(key idpkg.ID) (challengedata.ChallengeData, error) {
		return challenge, nil
	})
	emails := usernamepassword.Func[idpkg.ID, emailaddress.EmailAddress](func(key idpkg.ID) (emailaddress.EmailAddress, error) {
		return email, nil
	})
	labels := usernamepassword.Func[idpkg.ID, label.Label](func(key idpkg.ID) (label.Label, error) { return l, nil })

	model, err := actual.ToDto().ToModel(challenges, emails, labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	bare := validCredential(func(*usernamepassword.UsernamePassword) {})
	model, err = bare.ToDto().ToModel(nil, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, bare, model)
}

package username_password_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/username-password"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/url"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func testChallengeData() challenge_question.ChallengeData {
	return challenge_question.MustNewChallengeData([]challenge_question.ChallengeQuestion{
		challenge_question.MustNew("What is your mother's maiden name?", "Smith"),
	}, "")
}

func testEmail() email_address.EmailAddress {
	return email_address.MustNew("owner@example.com", "", nil, optioner.None[modeltime.DateTimeRange]())
}

func validCredential(fn func(*username_password.UsernamePassword)) username_password.UsernamePassword {
	value := username_password.UsernamePassword{Id: idpkg.MustParse(testId), Username: "ada", Password: "s3cret"}
	fn(&value)
	return value
}

func Test_UsernamePassword_Validate(t *testing.T) {

	tcs := []struct {
		name  string
		input username_password.UsernamePassword
		errs  []error
	}{
		{name: "required only", input: validCredential(func(*username_password.UsernamePassword) {})},
		{name: "all fields", input: validCredential(func(c *username_password.UsernamePassword) {
			c.ChallengeData = optioner.Some(testChallengeData())
			c.BackupEmail = optioner.Some(testEmail())
			c.URL = optioner.Some(url.MustParse("https://accounts.example.com/"))
			c.Description = optioner.Some(description.Description("Home banking."))
		})},
		{name: "nil id is valid", input: validCredential(func(c *username_password.UsernamePassword) { c.Id = idpkg.Zero() })},
		{name: "username empty", input: validCredential(func(c *username_password.UsernamePassword) { c.Username = "" }), errs: []error{username_password.ErrUsername}},
		{name: "username too long", input: validCredential(func(c *username_password.UsernamePassword) { c.Username = strings.Repeat("a", 255) }), errs: []error{username_password.ErrUsername}},
		{name: "password empty", input: validCredential(func(c *username_password.UsernamePassword) { c.Password = "" }), errs: []error{username_password.ErrPassword}},
		{name: "password too long", input: validCredential(func(c *username_password.UsernamePassword) { c.Password = strings.Repeat("a", 1025) }), errs: []error{username_password.ErrPassword}},
		{name: "challenge data invalid", input: validCredential(func(c *username_password.UsernamePassword) {
			question := challenge_question.MustNew("What is your pet's name?", "Rex")
			c.ChallengeData = optioner.Some(challenge_question.ChallengeData{Id: idpkg.Random(), Questions: []challenge_question.ChallengeQuestion{question, question}})
		}), errs: []error{username_password.ErrChallengeData}},
		{name: "backup email invalid", input: validCredential(func(c *username_password.UsernamePassword) {
			c.BackupEmail = optioner.Some(email_address.EmailAddress{Id: idpkg.Random()})
		}), errs: []error{username_password.ErrBackupEmail}},
		{name: "url invalid", input: validCredential(func(c *username_password.UsernamePassword) {
			c.URL = optioner.Some(url.URL("not-a-url"))
		}), errs: []error{username_password.ErrUrl}},
		{name: "description empty", input: validCredential(func(c *username_password.UsernamePassword) {
			c.Description = optioner.Some(description.Description(""))
		}), errs: []error{username_password.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, username_password.ErrInvalid)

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
	actual, err := username_password.New("  ada  ", "  s3cret  ", optioner.None[challenge_question.ChallengeData](), optioner.None[email_address.EmailAddress](), optioner.None[url.URL](), " Home banking. ")
	assert.NoError(t, err)
	assert.Equal(t, "ada", actual.Username)
	assert.Equal(t, "  s3cret  ", actual.Password)
	assert.Equal(t, optioner.Some(description.Description("Home banking.")), actual.Description)
	assert.False(t, actual.ChallengeData.Defined())
	assert.False(t, actual.BackupEmail.Defined())

	_, err = username_password.New("ada", "", optioner.None[challenge_question.ChallengeData](), optioner.None[email_address.EmailAddress](), optioner.None[url.URL](), "")
	assert.ErrorIs(t, err, username_password.ErrPassword)

	assert.Panics(t, func() {
		username_password.MustNew("", "s3cret", optioner.None[challenge_question.ChallengeData](), optioner.None[email_address.EmailAddress](), optioner.None[url.URL](), "")
	})
}

func Test_UsernamePassword_JSON_and_DTO(t *testing.T) {
	challenge := testChallengeData()
	email := testEmail()

	actual := validCredential(func(c *username_password.UsernamePassword) {
		c.ChallengeData = optioner.Some(challenge)
		c.BackupEmail = optioner.Some(email)
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "challenge-data")
	assert.Contains(t, fields, "backup-email")
	assert.NotContains(t, fields, "labels")

	var decoded username_password.UsernamePassword
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	challenges := resolve.Func[idpkg.ID, challenge_question.ChallengeData](func(key idpkg.ID) (challenge_question.ChallengeData, error) {
		return challenge, nil
	})
	emails := resolve.Func[idpkg.ID, email_address.EmailAddress](func(key idpkg.ID) (email_address.EmailAddress, error) {
		return email, nil
	})

	model, err := actual.ToDto().ToModel(challenges, emails)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	bare := validCredential(func(*username_password.UsernamePassword) {})
	model, err = bare.ToDto().ToModel(nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, bare, model)
}

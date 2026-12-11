package challengequestion_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"

	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func mother() challengequestion.ChallengeQuestion {
	return challengequestion.MustNew("What is your mother's maiden name?", "Smith")
}

func validChallenge(fn func(*challengequestion.ChallengeData)) challengequestion.ChallengeData {
	value := challengequestion.ChallengeData{Id: idpkg.MustParse(testId), Questions: []challengequestion.ChallengeQuestion{mother()}}
	fn(&value)
	return value
}

func Test_ChallengeData_Validate(t *testing.T) {
	pet := challengequestion.MustNew("What is your pet's name?", "Rex")

	tcs := []struct {
		name  string
		input challengequestion.ChallengeData
		errs  []error
	}{
		{name: "one question", input: validChallenge(func(*challengequestion.ChallengeData) {})},
		{name: "no questions", input: validChallenge(func(c *challengequestion.ChallengeData) { c.Questions = nil })},
		{name: "all fields", input: validChallenge(func(c *challengequestion.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), pet}
			c.Description = optioner.Some(description.Description("Recovery questions."))
		})},
		{name: "nil id is valid", input: validChallenge(func(c *challengequestion.ChallengeData) { c.Id = idpkg.Zero() })},
		{name: "invalid question", input: validChallenge(func(c *challengequestion.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{{Question: "", Answer: "x"}}
		}), errs: []error{challengequestion.ErrQuestions, challengequestion.ErrQuestion}},
		{name: "duplicate question", input: validChallenge(func(c *challengequestion.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), mother()}
		}), errs: []error{challengequestion.ErrDuplicateQuestion}},
		{name: "duplicate question ignoring case", input: validChallenge(func(c *challengequestion.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), challengequestion.MustNew("  what is your mother's maiden name?  ", "Jones")}
		}), errs: []error{challengequestion.ErrDuplicateQuestion}},
		{name: "different questions are valid", input: validChallenge(func(c *challengequestion.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), pet}
		})},
		{name: "description empty", input: validChallenge(func(c *challengequestion.ChallengeData) {
			c.Description = optioner.Some(description.Description(""))
		}), errs: []error{challengequestion.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, challengequestion.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_ChallengeData_JSON_and_DTO(t *testing.T) {
	actual := validChallenge(func(c *challengequestion.ChallengeData) {
		c.Description = optioner.Some(description.Description("Recovery questions."))
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "questions")
	assert.Contains(t, fields, "description")
	assert.NotContains(t, fields, "labels")

	var decoded challengequestion.ChallengeData
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// An empty Questions list is written, since the field is required.
	bare := validChallenge(func(c *challengequestion.ChallengeData) { c.Questions = nil })

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "questions")
	assert.NotContains(t, fields, "description")

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}

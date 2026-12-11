package challenge_question_test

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

func mother() challenge_question.ChallengeQuestion {
	return challenge_question.MustNew("What is your mother's maiden name?", "Smith")
}

func validChallenge(fn func(*challenge_question.ChallengeData)) challenge_question.ChallengeData {
	value := challenge_question.ChallengeData{Id: idpkg.MustParse(testId), Questions: []challenge_question.ChallengeQuestion{mother()}}
	fn(&value)
	return value
}

func Test_ChallengeData_Validate(t *testing.T) {
	pet := challenge_question.MustNew("What is your pet's name?", "Rex")

	tcs := []struct {
		name  string
		input challenge_question.ChallengeData
		errs  []error
	}{
		{name: "one question", input: validChallenge(func(*challenge_question.ChallengeData) {})},
		{name: "no questions", input: validChallenge(func(c *challenge_question.ChallengeData) { c.Questions = nil })},
		{name: "all fields", input: validChallenge(func(c *challenge_question.ChallengeData) {
			c.Questions = []challenge_question.ChallengeQuestion{mother(), pet}
			c.Description = optioner.Some(description.Description("Recovery questions."))
		})},
		{name: "nil id is valid", input: validChallenge(func(c *challenge_question.ChallengeData) { c.Id = idpkg.Zero() })},
		{name: "invalid question", input: validChallenge(func(c *challenge_question.ChallengeData) {
			c.Questions = []challenge_question.ChallengeQuestion{{Question: "", Answer: "x"}}
		}), errs: []error{challenge_question.ErrQuestions, challenge_question.ErrQuestion}},
		{name: "duplicate question", input: validChallenge(func(c *challenge_question.ChallengeData) {
			c.Questions = []challenge_question.ChallengeQuestion{mother(), mother()}
		}), errs: []error{challenge_question.ErrDuplicateQuestion}},
		{name: "duplicate question ignoring case", input: validChallenge(func(c *challenge_question.ChallengeData) {
			c.Questions = []challenge_question.ChallengeQuestion{mother(), challenge_question.MustNew("  what is your mother's maiden name?  ", "Jones")}
		}), errs: []error{challenge_question.ErrDuplicateQuestion}},
		{name: "different questions are valid", input: validChallenge(func(c *challenge_question.ChallengeData) {
			c.Questions = []challenge_question.ChallengeQuestion{mother(), pet}
		})},
		{name: "description empty", input: validChallenge(func(c *challenge_question.ChallengeData) {
			c.Description = optioner.Some(description.Description(""))
		}), errs: []error{challenge_question.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, challenge_question.ErrInvalid)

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
	actual := validChallenge(func(c *challenge_question.ChallengeData) {
		c.Description = optioner.Some(description.Description("Recovery questions."))
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "questions")
	assert.Contains(t, fields, "description")
	assert.NotContains(t, fields, "labels")

	var decoded challenge_question.ChallengeData
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// An empty Questions list is written, since the field is required.
	bare := validChallenge(func(c *challenge_question.ChallengeData) { c.Questions = nil })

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

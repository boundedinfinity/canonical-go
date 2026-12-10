package challengedata_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-data"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	idpkg "github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func mother() challengequestion.ChallengeQuestion {
	return challengequestion.MustNew("What is your mother's maiden name?", "Smith")
}

func validChallenge(fn func(*challengedata.ChallengeData)) challengedata.ChallengeData {
	value := challengedata.ChallengeData{Id: idpkg.MustParse(testId), Questions: []challengequestion.ChallengeQuestion{mother()}}
	fn(&value)
	return value
}

func Test_ChallengeData_Validate(t *testing.T) {
	l := label.MustNew("Account", []string{"AC"}, "")
	pet := challengequestion.MustNew("What is your pet's name?", "Rex")

	tcs := []struct {
		name  string
		input challengedata.ChallengeData
		errs  []error
	}{
		{name: "one question", input: validChallenge(func(*challengedata.ChallengeData) {})},
		{name: "no questions", input: validChallenge(func(c *challengedata.ChallengeData) { c.Questions = nil })},
		{name: "all fields", input: validChallenge(func(c *challengedata.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), pet}
			c.Description = optioner.Some(description.Description("Recovery questions."))
			c.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "nil id is valid", input: validChallenge(func(c *challengedata.ChallengeData) { c.Id = idpkg.Zero() })},
		{name: "invalid question", input: validChallenge(func(c *challengedata.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{{Question: "", Answer: "x"}}
		}), errs: []error{challengedata.ErrQuestions, challengequestion.ErrQuestion}},
		{name: "duplicate question", input: validChallenge(func(c *challengedata.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), mother()}
		}), errs: []error{challengedata.ErrDuplicateQuestion}},
		{name: "duplicate question ignoring case", input: validChallenge(func(c *challengedata.ChallengeData) {
			c.Questions = []challengequestion.ChallengeQuestion{mother(), challengequestion.MustNew("  what is your mother's maiden name?  ", "Jones")}
		}), errs: []error{challengedata.ErrDuplicateQuestion}},
		{name: "description empty", input: validChallenge(func(c *challengedata.ChallengeData) {
			c.Description = optioner.Some(description.Description(""))
		}), errs: []error{challengedata.ErrDescription}},
		{name: "labels empty", input: validChallenge(func(c *challengedata.ChallengeData) { c.Labels = optioner.Some([]label.Label{}) }), errs: []error{challengedata.ErrLabels}},
		{name: "label repeated", input: validChallenge(func(c *challengedata.ChallengeData) { c.Labels = optioner.Some([]label.Label{l, l}) }), errs: []error{challengedata.ErrLabels}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, challengedata.ErrInvalid)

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
	l := label.MustNew("Account", []string{"AC"}, "")
	actual := validChallenge(func(c *challengedata.ChallengeData) {
		c.Description = optioner.Some(description.Description("Recovery questions."))
		c.Labels = optioner.Some([]label.Label{l})
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "questions")
	assert.Contains(t, fields, "description")
	assert.Contains(t, fields, "labels")

	var decoded challengedata.ChallengeData
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// An empty Questions list is written, since the field is required.
	bare := validChallenge(func(c *challengedata.ChallengeData) { c.Questions = nil })

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "questions")
	assert.NotContains(t, fields, "description")

	labels := challengedata.Func[idpkg.ID, label.Label](func(key idpkg.ID) (label.Label, error) { return l, nil })

	model, err := actual.ToDto().ToModel(labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	model, err = bare.ToDto().ToModel(nil)
	assert.NoError(t, err)
	assert.Equal(t, bare, model)
}

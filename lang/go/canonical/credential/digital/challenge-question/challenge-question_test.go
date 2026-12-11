package challenge_question_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/stretchr/testify/assert"
)

func Test_ChallengeQuestion_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input challenge_question.ChallengeQuestion
		errs  []error
	}{
		{name: "valid", input: challenge_question.ChallengeQuestion{Question: "What is your mother's maiden name?", Answer: "Smith"}},
		{name: "question empty", input: challenge_question.ChallengeQuestion{Answer: "Smith"}, errs: []error{challenge_question.ErrQuestion}},
		{name: "question too long", input: challenge_question.ChallengeQuestion{Question: strings.Repeat("a", 201), Answer: "Smith"}, errs: []error{challenge_question.ErrQuestion}},
		{name: "answer empty", input: challenge_question.ChallengeQuestion{Question: "Q"}, errs: []error{challenge_question.ErrAnswer}},
		{name: "answer too long", input: challenge_question.ChallengeQuestion{Question: "Q", Answer: strings.Repeat("a", 101)}, errs: []error{challenge_question.ErrAnswer}},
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

func Test_ChallengeQuestion_JSON(t *testing.T) {
	actual := challenge_question.MustNew("What is your pet's name?", "Rex")

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"question":"What is your pet's name?","answer":"Rex"}`, string(raw))

	var decoded challenge_question.ChallengeQuestion
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"question":"Q","answer":""}`), &decoded), challenge_question.ErrAnswer)
	assert.Panics(t, func() { challenge_question.MustNew("", "Rex") })
}

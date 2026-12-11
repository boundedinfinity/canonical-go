// Package challenge_question implements the Challenge Question struct and the
// Challenge Data entity. They share a package because a Challenge Data is a list
// of Challenge Questions.
//
// Source of truth: canonical-entities/docs/credential/digital/challenge-question.md
// and canonical-entities/docs/credential/digital/challenge-data.md
package challenge_question

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	questionValidation = validation.String[string]("question").Min(1).Max(200)
	answerValidation   = validation.String[string]("answer").Min(1).Max(100)

	// ErrInvalid is wrapped by every ChallengeQuestion validation error.
	ErrInvalid  = errorer.New("invalid challenge")
	ErrQuestion = errorer.New("question")
	ErrAnswer   = errorer.New("answer")

	errQuestionFn = errorer.Func(ErrInvalid, ErrQuestion)
	errAnswerFn   = errorer.Func(ErrInvalid, ErrAnswer)
)

// ChallengeQuestion is a question asked to verify someone's identity, with the
// answer they gave. The Answer is a secret: it is never logged or repeated in an
// error message.
type ChallengeQuestion struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Validate checks every field and returns all failures joined together.
func (this ChallengeQuestion) Validate() error {
	var errs []error

	if err := questionValidation.Validate(this.Question); err != nil {
		errs = append(errs, errQuestionFn("%w", err))
	}

	if err := answerValidation.Validate(this.Answer); err != nil {
		// The value is not repeated: it is a secret.
		errs = append(errs, errAnswerFn("answer must be between 1 and 100 characters"))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ChallengeQuestion) MarshalJSON() ([]byte, error) {
	type alias ChallengeQuestion
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ChallengeQuestion. The receiver is unchanged on error or JSON null.
func (this *ChallengeQuestion) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ChallengeQuestion
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := ChallengeQuestion(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated ChallengeQuestion.
func New(question, answer string) (ChallengeQuestion, error) {
	value := ChallengeQuestion{Question: question, Answer: answer}

	if err := value.Validate(); err != nil {
		return ChallengeQuestion{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the ChallengeQuestion is invalid.
func MustNew(question, answer string) ChallengeQuestion {
	value, err := New(question, answer)

	if err != nil {
		panic(err)
	}

	return value
}

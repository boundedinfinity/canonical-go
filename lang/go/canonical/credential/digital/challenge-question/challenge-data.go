package challenge_question

// Source of truth: canonical-entities/docs/credential/digital/challenge-data.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrId aliases id.ErrInvalid.
	ErrId                = id.ErrInvalid
	ErrQuestions         = errorer.New("questions")
	ErrDuplicateQuestion = errorer.New("duplicate question")
	ErrDescription       = errorer.New("description")

	errIdFn                = errorer.Func(ErrInvalid, id.ErrInvalid)
	errQuestionsFn         = errorer.Func(ErrInvalid, ErrQuestions)
	errDuplicateQuestionFn = errorer.Func(ErrInvalid, ErrDuplicateQuestion)
	errDescriptionFn       = errorer.Func(ErrInvalid, ErrDescription)
)

// ChallengeData is a set of questions and answers used to challenge someone's
// identity. The Answers are secrets: they are never logged.
type ChallengeData struct {
	Id          id.ID                                    `json:"id"`
	Questions   []ChallengeQuestion                      `json:"questions"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. The
// Questions list may be empty, but no two Questions may ask the same Question.
func (this ChallengeData) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	seenQuestions := map[string]int{}

	for i, question := range this.Questions {
		if err := question.Validate(); err != nil {
			errs = append(errs, errQuestionsFn("[%d] %w", i, err))
		}

		key := strings.ToLower(strings.TrimSpace(question.Question))

		if j, ok := seenQuestions[key]; ok {
			errs = append(errs, errDuplicateQuestionFn("[%d] repeats [%d]", i, j))
		} else {
			seenQuestions[key] = i
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ChallengeData) MarshalJSON() ([]byte, error) {
	type alias ChallengeData
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ChallengeData. The receiver is unchanged on error or JSON null.
func (this *ChallengeData) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ChallengeData
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := ChallengeData(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// NewChallengeData returns a validated ChallengeData with a new ID.
func NewChallengeData(questions []ChallengeQuestion, desc string) (ChallengeData, error) {
	return CreateChallengeData(id.Random(), questions, desc)
}

// CreateChallengeData returns a validated ChallengeData with the given ID. Pass nil for an
// empty Questions list.
func CreateChallengeData(identifier id.ID, questions []ChallengeQuestion, desc string) (ChallengeData, error) {
	value := ChallengeData{
		Id:          identifier,
		Questions:   questions,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return ChallengeData{}, err
	}

	return value, nil
}

// MustNewChallengeData is like NewChallengeData but panics if the ChallengeData is invalid.
func MustNewChallengeData(questions []ChallengeQuestion, desc string) ChallengeData {
	value, err := NewChallengeData(questions, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreateChallengeData is like CreateChallengeData but panics if the ChallengeData is invalid.
func MustCreateChallengeData(identifier id.ID, questions []ChallengeQuestion, desc string) ChallengeData {
	value, err := CreateChallengeData(identifier, questions, desc)

	if err != nil {
		panic(err)
	}

	return value
}

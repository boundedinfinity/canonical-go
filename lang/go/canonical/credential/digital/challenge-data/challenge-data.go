package challengedata

// Source of truth: canonical-entities/docs/credential/digital/challenge-data.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	labelsValidation = validation.Slice[label.Label]("labels").Min(1)

	// ErrInvalid is wrapped by every ChallengeData validation error.
	ErrInvalid           = errorer.New("invalid challenge data")
	ErrId                = id.ErrInvalid
	ErrQuestions         = errorer.New("questions")
	ErrDuplicateQuestion = errorer.New("duplicate question")
	ErrDescription       = errorer.New("description")
	ErrLabels            = errorer.New("labels")

	errIdFn                = errorer.Func(ErrInvalid, id.ErrInvalid)
	errQuestionsFn         = errorer.Func(ErrInvalid, ErrQuestions)
	errDuplicateQuestionFn = errorer.Func(ErrInvalid, ErrDuplicateQuestion)
	errDescriptionFn       = errorer.Func(ErrInvalid, ErrDescription)
	errLabelsFn            = errorer.Func(ErrInvalid, ErrLabels)
)

// ChallengeData is a set of questions and answers used to challenge someone's
// identity. The Answers are secrets: they are never logged.
type ChallengeData struct {
	Id          id.ID                                    `json:"id"`
	Questions   []challengequestion.ChallengeQuestion    `json:"questions"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]label.Label]           `json:"labels,omitzero"`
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

	if this.Labels.Defined() {
		labels := this.Labels.Get()

		if err := labelsValidation.Validate(labels); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seenLabels := map[id.ID]int{}

		for i, l := range labels {
			if err := l.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seenLabels[l.Id]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seenLabels[l.Id] = i
			}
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

// New returns a validated ChallengeData with a new ID.
func New(questions []challengequestion.ChallengeQuestion, desc string, labels []label.Label) (ChallengeData, error) {
	return Create(id.Random(), questions, desc, labels)
}

// Create returns a validated ChallengeData with the given ID. Pass nil for an
// empty Questions list.
func Create(identifier id.ID, questions []challengequestion.ChallengeQuestion, desc string, labels []label.Label) (ChallengeData, error) {
	value := ChallengeData{
		Id:          identifier,
		Questions:   questions,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Labels:      optioner.OfSlice(labels),
	}

	if err := value.Validate(); err != nil {
		return ChallengeData{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the ChallengeData is invalid.
func MustNew(questions []challengequestion.ChallengeQuestion, desc string, labels []label.Label) ChallengeData {
	value, err := New(questions, desc, labels)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the ChallengeData is invalid.
func MustCreate(identifier id.ID, questions []challengequestion.ChallengeQuestion, desc string, labels []label.Label) ChallengeData {
	value, err := Create(identifier, questions, desc, labels)

	if err != nil {
		panic(err)
	}

	return value
}

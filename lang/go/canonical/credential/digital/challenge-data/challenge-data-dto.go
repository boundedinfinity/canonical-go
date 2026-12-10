package challengedata

// Source of truth: canonical-entities/docs/credential/digital/challenge-data.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ChallengeDataDto is the data transfer object for ChallengeData. ChallengeData
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's. Questions is a list of ChallengeQuestion structs, which
// hold no references, so it is copied as-is.
type ChallengeDataDto struct {
	Id          id.ID                                    `json:"id"`
	Questions   []challengequestion.ChallengeQuestion    `json:"questions"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the ChallengeData rules.
func (this ChallengeDataDto) Validate() error {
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
func (this ChallengeDataDto) MarshalJSON() ([]byte, error) {
	type alias ChallengeDataDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ChallengeDataDto. The receiver is unchanged on error or JSON null.
func (this *ChallengeDataDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ChallengeDataDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ChallengeDataDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ChallengeData for this ChallengeDataDto.
func (this ChallengeDataDto) ToModel() (ChallengeData, error) {
	value := ChallengeData(this)

	if err := value.Validate(); err != nil {
		return ChallengeData{}, err
	}

	return value, nil
}

// ToDto returns the ChallengeDataDto for this ChallengeData.
func (this ChallengeData) ToDto() ChallengeDataDto {
	return ChallengeDataDto(this)
}

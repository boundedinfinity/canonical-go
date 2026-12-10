package challengedata

// Source of truth: canonical-entities/docs/credential/digital/challenge-data.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/digital/challenge-question"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var labelIdValidation = validation.Slice[id.ID]("labels").Min(1)

// ChallengeDataDto is the data transfer object for ChallengeData. Labels holds
// the IDs of the label.Label records instead of the records. Questions is a list
// of ChallengeQuestion structs, which hold no references, so it is copied as-is.
type ChallengeDataDto struct {
	Id          id.ID                                    `json:"id"`
	Questions   []challengequestion.ChallengeQuestion    `json:"questions"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the ChallengeData rules, with Labels checked as IDs.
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

	if this.Labels.Defined() {
		labels := this.Labels.Get()

		if err := labelIdValidation.Validate(labels); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, labelId := range labels {
			if err := labelId.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[labelId]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[labelId] = i
			}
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

// ToModel resolves Labels and returns the validated ChallengeData.
func (this ChallengeDataDto) ToModel(labels Resolver[id.ID, label.Label]) (ChallengeData, error) {
	if err := this.Validate(); err != nil {
		return ChallengeData{}, err
	}

	resolved, err := resolveOptionAll(labels, this.Labels)

	if err != nil {
		return ChallengeData{}, fmt.Errorf("labels %w", err)
	}

	value := ChallengeData{
		Id:          this.Id,
		Questions:   this.Questions,
		Description: this.Description,
		Labels:      resolved,
	}

	if err := value.Validate(); err != nil {
		return ChallengeData{}, err
	}

	return value, nil
}

// ToDto returns the ChallengeDataDto for this ChallengeData.
func (this ChallengeData) ToDto() ChallengeDataDto {
	return ChallengeDataDto{
		Id:          this.Id,
		Questions:   this.Questions,
		Description: this.Description,
		Labels:      optioner.Map(this.Labels, func(l []label.Label) []id.ID { return labelIds(l) }),
	}
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}

// Package name implements the Name, Name Category and Categorized Name data
// types.
//
// Source of truth: canonical-entities/docs/person/name/name.md
package name

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	prefixesValidation    = validation.Slice[affix.Prefix]("prefixes").Min(1)
	suffixesValidation    = validation.Slice[affix.Suffix]("suffixes").Min(1)
	labelsValidation      = validation.Slice[label.Label]("labels").Min(1)
	givenNameValidation   = validation.String[string]("given-name").Min(1).Max(100)
	familyNameValidation  = validation.String[string]("family-name").Min(1).Max(100)
	middleNameValidation  = validation.String[string]("").Min(1).Max(100)
	middleNamesValidation = validation.Slice[string]("middle-names").Min(1).Each(middleNameValidation)

	// ErrInvalid is wrapped by every Name validation error.
	ErrInvalid = errorer.New("invalid name")
	ErrId      = id.ErrInvalid

	// ErrRequired is returned when neither Given Name nor Family Name is
	// present.
	ErrRequired = errorer.New("at least one of given-name or family-name is required")

	// The field sentinels are shared within the package.
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")
	ErrGivenName   = errorer.New("given-name")
	ErrMiddleNames = errorer.New("middle-names")
	ErrFamilyName  = errorer.New("family-name")
	ErrPrefixes    = errorer.New("prefixes")
	ErrSuffixes    = errorer.New("suffixes")
	ErrLabels      = errorer.New("labels")
	ErrCategory    = errorer.New("category")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errRequiredFn    = errorer.Func(ErrInvalid, ErrRequired)
	errGivenNameFn   = errorer.Func(ErrInvalid, ErrGivenName)
	errMiddleNamesFn = errorer.Func(ErrInvalid, ErrMiddleNames)
	errFamilyNameFn  = errorer.Func(ErrInvalid, ErrFamilyName)
	errPrefixesFn    = errorer.Func(ErrInvalid, ErrPrefixes)
	errSuffixesFn    = errorer.Func(ErrInvalid, ErrSuffixes)
	errLabelsFn      = errorer.Func(ErrInvalid, ErrLabels)
)

// Name is the name of a person: a given name, any middle names and a family
// name, with optional Prefixes such as Doctor (Dr.) and Suffixes such as
// Junior (Jr.).
//
// Every part is optional, but at least one of GivenName or FamilyName must be
// present. GivenName and FamilyName can each hold several words, e.g. the
// Spanish family name "García Márquez"; they aren't split on spaces.
// Prefixes, Suffixes and Labels hold the full records; the Name doesn't own
// them.
type Name struct {
	Id          id.ID                           `json:"id"`
	Prefixes    optioner.Option[[]affix.Prefix] `json:"prefixes,omitzero"`
	GivenName   optioner.Option[string]         `json:"given-name,omitzero"`
	MiddleNames optioner.Option[[]string]       `json:"middle-names,omitzero"`
	FamilyName  optioner.Option[string]         `json:"family-name,omitzero"`
	Suffixes    optioner.Option[[]affix.Suffix] `json:"suffixes,omitzero"`
	Labels      optioner.Option[[]label.Label]  `json:"labels,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Prefixes, Suffixes and
// Labels must not repeat an element's ID. Lengths are counted in characters
// (runes), not bytes.
func (this Name) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.GivenName.Empty() && this.FamilyName.Empty() {
		errs = append(errs, errRequiredFn(""))
	}

	if this.GivenName.Defined() {
		if err := givenNameValidation.Validate(this.GivenName.Get()); err != nil {
			errs = append(errs, errGivenNameFn("%w", err))
		}
	}

	if this.MiddleNames.Defined() {
		if err := middleNamesValidation.Validate(this.MiddleNames.Get()); err != nil {
			errs = append(errs, errMiddleNamesFn("%w", err))
		}
	}

	if this.FamilyName.Defined() {
		if err := familyNameValidation.Validate(this.FamilyName.Get()); err != nil {
			errs = append(errs, errFamilyNameFn("%w", err))
		}
	}

	if this.Prefixes.Defined() {
		if err := prefixesValidation.Validate(this.Prefixes.Get()); err != nil {
			errs = append(errs, errPrefixesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, prefix := range this.Prefixes.Get() {
			if err := prefix.Validate(); err != nil {
				errs = append(errs, errPrefixesFn("[%d] %w", i, err))
			}

			if j, ok := seen[prefix.Id]; ok {
				errs = append(errs, errPrefixesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[prefix.Id] = i
			}
		}
	}

	if this.Suffixes.Defined() {
		if err := suffixesValidation.Validate(this.Suffixes.Get()); err != nil {
			errs = append(errs, errSuffixesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, suffix := range this.Suffixes.Get() {
			if err := suffix.Validate(); err != nil {
				errs = append(errs, errSuffixesFn("[%d] %w", i, err))
			}

			if j, ok := seen[suffix.Id]; ok {
				errs = append(errs, errSuffixesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[suffix.Id] = i
			}
		}
	}

	if this.Labels.Defined() {
		if err := labelsValidation.Validate(this.Labels.Get()); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, l := range this.Labels.Get() {
			if err := l.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[l.Id]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[l.Id] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Name) MarshalJSON() ([]byte, error) {
	type alias Name
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Name.
// The receiver is unchanged on error or JSON null. An empty array (e.g.
// "middle-names": []) counts as present and fails the "at least 1 element"
// rule; omit the field or use null instead.
func (this *Name) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Name
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	name := Name(decoded)

	if err := name.Validate(); err != nil {
		return err
	}

	*this = name
	return nil
}

// New returns a validated Name with a new ID. Pass nil for any part that is
// not present.
func New(prefixes []affix.Prefix, givenName string, middleNames []string, familyName string, suffixes []affix.Suffix, labels []label.Label) (Name, error) {
	return Create(id.Random(), prefixes, givenName, middleNames, familyName, suffixes, labels)
}

// Create returns a validated Name with the given ID. Pass nil for any list
// that is not present, and an empty string for a name part that is not
// present.
func Create(identifier id.ID, prefixes []affix.Prefix, givenName string, middleNames []string, familyName string, suffixes []affix.Suffix, labels []label.Label) (Name, error) {
	name := Name{
		Id:          identifier,
		Prefixes:    optioner.OfSlice(prefixes),
		GivenName:   optioner.OfZero(givenName),
		MiddleNames: optioner.OfSlice(middleNames),
		FamilyName:  optioner.OfZero(familyName),
		Suffixes:    optioner.OfSlice(suffixes),
		Labels:      optioner.OfSlice(labels),
	}

	if err := name.Validate(); err != nil {
		return Name{}, err
	}

	return name, nil
}

// MustNew is like New but panics if the Name is invalid.
func MustNew(prefixes []affix.Prefix, givenName string, middleNames []string, familyName string, suffixes []affix.Suffix, labels []label.Label) Name {
	name, err := New(prefixes, givenName, middleNames, familyName, suffixes, labels)

	if err != nil {
		panic(err)
	}

	return name
}

// MustCreate is like Create but panics if the Name is invalid.
func MustCreate(identifier id.ID, prefixes []affix.Prefix, givenName string, middleNames []string, familyName string, suffixes []affix.Suffix, labels []label.Label) Name {
	name, err := Create(identifier, prefixes, givenName, middleNames, familyName, suffixes, labels)

	if err != nil {
		panic(err)
	}

	return name
}

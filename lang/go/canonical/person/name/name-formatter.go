package name

// Source of truth: canonical-entities/docs/person/name/name-formatter.md

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/boundedinfinity/go-commoner/idiomatic/stringer"
)

const (
	partGiven  = "given"
	partMiddle = "middle"
	partFamily = "family"
	partAll    = "all"

	controlLower     = "lower"
	controlUpper     = "upper"
	controlTitle     = "title"
	controlTruncate  = "truncate"
	controlNormalize = "normalize"

	// EmailFormatterName is the Name of every formatter built by
	// NewEmailFormatter.
	EmailFormatterName = "Email"
)

var (
	nameFormatterNameValidation    = validation.String[string]("name").Min(1).Max(30)
	nameFormatterPatternValidation = validation.String[string]("pattern").Min(1).Max(200)

	// placeholderRegex finds placeholders in a pattern; group 1 is the body.
	placeholderRegex = regexp.MustCompile(`\{([^{}]+)\}`)
	// placeholderBodyRegex matches a placeholder body: the part, the optional
	// count, and the optional control list.
	placeholderBodyRegex = regexp.MustCompile(`^(given|middle|family|all)(?:\[(-?[0-9]+)\])?(?::(.+))?$`)
	// controlRegex matches one control and its optional argument.
	controlRegex = regexp.MustCompile(`^(lower|upper|title|truncate|normalize)(?:\[([0-9]+)\])?$`)

	// ErrInvalidNameFormatter is wrapped by every NameFormatter validation
	// error. The field sentinels ErrId, ErrName and ErrDescription are shared
	// within the package.
	ErrInvalidNameFormatter = errorer.New("invalid name formatter")
	ErrPattern              = errorer.New("pattern")

	errNameFormatterIdFn          = errorer.Func(ErrInvalidNameFormatter, id.ErrInvalid)
	errNameFormatterNameFn        = errorer.Func(ErrInvalidNameFormatter, ErrName)
	errNameFormatterDescriptionFn = errorer.Func(ErrInvalidNameFormatter, ErrDescription)
	errNameFormatterPatternFn     = errorer.Func(ErrInvalidNameFormatter, ErrPattern)
)

// NameFormatter is a named pattern that writes a Name as one string, such as
// "{given} {middle} {family}" for "Given1 Middle1 Family1", or
// "{given[1]:normalize[10],lower}.{family[-1]:normalize[10],lower}@example.com"
// for "given1.family1@example.com".
//
// Given and Family are each a single string; a count selects words of that
// string, counting from 1, with a negative count counting from the end.
// Middle selects from the MiddleNames list. A part the name doesn't have, or
// a count that selects no words, becomes an empty string.
type NameFormatter struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Pattern     string                                   `json:"pattern"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidNameFormatter and the field's sentinel. Lengths are
// counted in characters (runes), not bytes.
func (this NameFormatter) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errNameFormatterIdFn("%w", err))
	}

	if err := nameFormatterNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFormatterNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errNameFormatterDescriptionFn("%w", err))
		}
	}

	if err := nameFormatterPatternValidation.Validate(this.Pattern); err != nil {
		errs = append(errs, errNameFormatterPatternFn("%w", err))
	}

	if _, err := parseNamePattern(this.Pattern); err != nil {
		errs = append(errs, errNameFormatterPatternFn("%w", err))
	}

	return errorer.Join(errs...)
}

// Format writes name using the Pattern: every "all" placeholder is removed,
// every other placeholder is replaced with its part of the name, then each run
// of whitespace is collapsed into a single space and both ends are trimmed.
// An absent part is replaced with an empty string. Format does not change
// name. It returns an error wrapping ErrInvalidNameFormatter and ErrPattern if
// the Pattern does not follow the pattern rules.
func (this NameFormatter) Format(name Name) (string, error) {
	pattern, err := parseNamePattern(this.Pattern)

	if err != nil {
		return "", errNameFormatterPatternFn("%w", err)
	}

	var sb strings.Builder
	last := 0

	for i, loc := range pattern.locations {
		sb.WriteString(this.Pattern[last:loc[0]])
		last = loc[1]

		p := pattern.placeholders[i]

		if p.part == partAll {
			continue
		}

		var elements []string

		switch p.part {
		case partGiven:
			elements = wordsOf(name.GivenName)
		case partMiddle:
			elements = name.MiddleNames.OrElse(nil)
		case partFamily:
			elements = wordsOf(name.FamilyName)
		}

		elements = selectCount(elements, p.count)
		written := make([]string, len(elements))

		for j, element := range elements {
			for _, c := range pattern.all {
				element = c.apply(element)
			}

			for _, c := range p.controls {
				element = c.apply(element)
			}

			written[j] = element
		}

		sb.WriteString(strings.Join(written, " "))
	}

	sb.WriteString(this.Pattern[last:])

	return strings.Join(strings.Fields(sb.String()), " "), nil
}

// MarshalJSON implements json.Marshaler.
func (this NameFormatter) MarshalJSON() ([]byte, error) {
	type alias NameFormatter
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NameFormatter. A JSON null leaves the NameFormatter unchanged.
func (this *NameFormatter) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameFormatter
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	formatter := NameFormatter(decoded)

	if err := formatter.Validate(); err != nil {
		return err
	}

	*this = formatter
	return nil
}

// namePattern is a parsed Pattern. locations[i] is the [start, end) byte
// range of placeholders[i] in the Pattern; all holds the controls of the
// "all" placeholder, if there is one.
type namePattern struct {
	locations    [][]int
	placeholders []namePlaceholder
	all          []nameControl
}

type namePlaceholder struct {
	part     string
	count    int
	controls []nameControl
}

type nameControl struct {
	name string
	arg  int
}

// parseNamePattern parses pattern and checks the pattern's validation rules,
// reporting every failure. Validate and Format share it, so the rules are only
// written once.
func parseNamePattern(pattern string) (namePattern, error) {
	var parsed namePattern
	var errs []error
	alls := 0

	for _, loc := range placeholderRegex.FindAllStringSubmatchIndex(pattern, -1) {
		raw := pattern[loc[0]:loc[1]]
		body := pattern[loc[2]:loc[3]]
		match := placeholderBodyRegex.FindStringSubmatch(body)

		if match == nil {
			errs = append(errs, fmt.Errorf("%s does not match %s", raw, placeholderBodyRegex))
			continue
		}

		p := namePlaceholder{part: match[1]}

		if match[2] != "" {
			count, err := strconv.Atoi(match[2])

			switch {
			case err != nil:
				errs = append(errs, fmt.Errorf("%s: count %w", raw, err))
			case p.part == partAll:
				errs = append(errs, fmt.Errorf("%s: %s takes no count", raw, partAll))
			default:
				p.count = count
			}
		}

		if match[3] != "" {
			for _, rawControl := range strings.Split(match[3], ",") {
				cm := controlRegex.FindStringSubmatch(rawControl)

				if cm == nil {
					errs = append(errs, fmt.Errorf("%s: control %q does not match %s", raw, rawControl, controlRegex))
					continue
				}

				c := nameControl{name: cm[1]}
				hasArg := cm[2] != ""

				if hasArg {
					arg, err := strconv.Atoi(cm[2])

					if err != nil {
						errs = append(errs, fmt.Errorf("%s: control %q argument %w", raw, rawControl, err))
						continue
					}

					c.arg = arg
				}

				switch c.name {
				case controlLower, controlUpper, controlTitle:
					if hasArg {
						errs = append(errs, fmt.Errorf("%s: %s takes no argument", raw, c.name))
						continue
					}
				case controlTruncate:
					if !hasArg || c.arg < 1 {
						errs = append(errs, fmt.Errorf("%s: %s needs an argument >= 1", raw, c.name))
						continue
					}
				}

				p.controls = append(p.controls, c)
			}
		}

		if p.part == partAll {
			alls++

			if alls > 1 {
				errs = append(errs, fmt.Errorf("%s: a pattern may have at most one %s placeholder", raw, partAll))
			}

			parsed.all = p.controls
		}

		parsed.locations = append(parsed.locations, loc[:2])
		parsed.placeholders = append(parsed.placeholders, p)
	}

	if err := errorer.Join(errs...); err != nil {
		return namePattern{}, err
	}

	return parsed, nil
}

// wordsOf splits a name part into its words. An absent part has no words.
func wordsOf(part optioner.Option[string]) []string {
	if part.Empty() {
		return nil
	}

	return strings.Fields(part.Get())
}

// selectCount returns the elements a count selects: all of them for 0, the
// first n for n > 0, and the last -n for n < 0.
func selectCount(elements []string, count int) []string {
	switch {
	case count > 0 && count < len(elements):
		return elements[:count]
	case count < 0 && -count < len(elements):
		return elements[len(elements)+count:]
	default:
		return elements
	}
}

func (this nameControl) apply(s string) string {
	switch this.name {
	case controlLower:
		return strings.ToLower(s)
	case controlUpper:
		return strings.ToUpper(s)
	case controlTitle:
		return titleCase(s)
	case controlTruncate:
		return truncateRunes(s, this.arg)
	case controlNormalize:
		if this.arg > 0 {
			s = truncateRunes(s, this.arg)
		}

		return stringer.RemoveDiacritics(s)
	}

	return s
}

// titleCase upper-cases the first letter of each run of letters and
// lower-cases the rest.
func titleCase(s string) string {
	var sb strings.Builder
	inWord := false

	for _, r := range s {
		if unicode.IsLetter(r) {
			if inWord {
				sb.WriteRune(unicode.ToLower(r))
			} else {
				sb.WriteRune(unicode.ToTitle(r))
			}

			inWord = true
			continue
		}

		sb.WriteRune(r)
		inWord = false
	}

	return sb.String()
}

// truncateRunes keeps the first n characters (runes) of s.
func truncateRunes(s string, n int) string {
	runes := []rune(s)

	if len(runes) <= n {
		return s
	}

	return string(runes[:n])
}

// NewNameFormatter returns a validated NameFormatter with a new ID. An empty
// description is treated as not present.
func NewNameFormatter(name, desc, pattern string) (NameFormatter, error) {
	formatter := NameFormatter{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Pattern:     pattern,
	}

	if err := formatter.Validate(); err != nil {
		return NameFormatter{}, err
	}

	return formatter, nil
}

// MustNewNameFormatter is like NewNameFormatter but panics if the
// NameFormatter is invalid.
func MustNewNameFormatter(name, desc, pattern string) NameFormatter {
	formatter, err := NewNameFormatter(name, desc, pattern)

	if err != nil {
		panic(err)
	}

	return formatter
}

// NewEmailFormatter returns a new formatter named "Email" that writes the
// first given name and the last family name, each truncated to truncate
// characters (0 means no truncation), with diacritics removed and
// lower-cased, joined by "." and followed by "@" and domain. A negative
// truncate, or a domain that breaks the pattern, fails validation.
func NewEmailFormatter(domain string, truncate int) (NameFormatter, error) {
	pattern := fmt.Sprintf(
		"{given[1]:normalize[%d],lower}.{family[-1]:normalize[%d],lower}@%s",
		truncate, truncate, domain,
	)

	return NewNameFormatter(EmailFormatterName, "", pattern)
}

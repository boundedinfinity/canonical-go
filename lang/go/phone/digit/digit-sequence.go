package digit

// Source of truth: canonical-entities/docs/phone/digit/digit-sequence.md

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

// DigitSequence is an ordered sequence of telephone keypad digits, such as the
// digits of a phone number. It has no identity of its own. Repeated digits and
// leading zeroes are kept.
//
// The sequence may be empty. It serializes as the digits in order, e.g.
// "5550100".
type DigitSequence struct {
	Digits []Digit `json:"digits"`
}

// String returns the digits in sequence order, e.g. "5550100". An empty
// sequence returns the empty string.
func (this DigitSequence) String() string {
	var text strings.Builder

	for _, d := range this.Digits {
		text.WriteString(d.String())
	}

	return text.String()
}

// IsZero reports whether the sequence has no digits.
func (this DigitSequence) IsZero() bool {
	return len(this.Digits) == 0
}

// Validate checks every digit and returns all failures joined together by
// index. Each failure wraps ErrInvalid. An empty sequence is valid.
func (this DigitSequence) Validate() error {
	var errs []error

	for i, d := range this.Digits {
		if err := d.Validate(); err != nil {
			errs = append(errs, fmt.Errorf("[%d] %w", i, err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, writing the digits in order.
func (this DigitSequence) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and parses the digits in
// order.
func (this *DigitSequence) UnmarshalText(b []byte) error {
	sequence, err := Parse(string(b))

	if err != nil {
		return err
	}

	*this = sequence
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the sequence as a JSON
// string of its digits in order.
func (this DigitSequence) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// the digits in order. A JSON null leaves the sequence unchanged.
func (this *DigitSequence) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewDigitSequence returns a validated DigitSequence holding digits.
func NewDigitSequence(digits []Digit) (DigitSequence, error) {
	sequence := DigitSequence{Digits: digits}

	if err := sequence.Validate(); err != nil {
		return DigitSequence{}, err
	}

	return sequence, nil
}

// MustNewDigitSequence is like NewDigitSequence but panics if the sequence is
// invalid.
func MustNewDigitSequence(digits []Digit) DigitSequence {
	sequence, err := NewDigitSequence(digits)

	if err != nil {
		panic(err)
	}

	return sequence
}

// Parse returns the DigitSequence written in s, e.g. "5550100". The empty
// string is the empty sequence. Every character must be an ASCII numeral; an
// error wraps ErrInvalid for anything else.
func Parse(s string) (DigitSequence, error) {
	digits := make([]Digit, 0, len(s))

	for i, c := range s {
		d := Digit(string(c))

		if err := d.Validate(); err != nil {
			return DigitSequence{}, errFormatFn("[%d] %w", i, err)
		}

		digits = append(digits, d)
	}

	return DigitSequence{Digits: digits}, nil
}

// MustParse is like Parse but panics if s is not a valid DigitSequence.
func MustParse(s string) DigitSequence {
	sequence, err := Parse(s)

	if err != nil {
		panic(err)
	}

	return sequence
}

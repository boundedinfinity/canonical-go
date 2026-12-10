// Package digit implements the Digit canonical primitive and the
// DigitSequence canonical struct.
//
// Source of truth: canonical-entities/docs/phone/digit/digit.md,
// canonical-entities/docs/phone/digit/digit-sequence.md
package digit

import (
	"database/sql/driver"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// DigitJSON is the embedded copy of digit.json: the ten keypad digits,
	// each with its code and uppercase mnemonic letters in keypad order.
	//
	//go:embed digit.json
	DigitJSON []byte

	// Digits holds every digit in digit.json, in file order.
	Digits, digitsByMnemonic, mnemonicsByDigit = loadDigits()

	digitValidation = validation.String[Digit]("digit").OneOf(
		"0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
	)

	// ErrInvalid is wrapped by every Digit and DigitSequence error.
	ErrInvalid = errorer.New("invalid digit")

	// ErrFormat is returned when the input is not a single ASCII numeral or
	// letter.
	ErrFormat = errorer.New("format")

	errInvalidFn = errorer.Func(ErrInvalid)
	errFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// digitMember mirrors one element of digit.json.
type digitMember struct {
	Code      string   `json:"code"`
	Mnemonics []string `json:"mnemonics"`
}

// loadDigits decodes the embedded members and indexes them by digit and by
// mnemonic letter. A failure here is a bug in the embedded data.
func loadDigits() ([]Digit, map[string]Digit, map[Digit][]string) {
	var members []digitMember

	if err := json.Unmarshal(DigitJSON, &members); err != nil {
		panic(fmt.Errorf("digit: loading digit.json: %w", err))
	}

	digits := make([]Digit, len(members))
	byMnemonic := map[string]Digit{}
	byDigit := map[Digit][]string{}

	for i, member := range members {
		d := Digit(member.Code)
		digits[i] = d
		byDigit[d] = member.Mnemonics

		for _, mnemonic := range member.Mnemonics {
			byMnemonic[mnemonic] = d
		}
	}

	return digits, byMnemonic, byDigit
}

// Digit is one numeral on a telephone keypad, with the mnemonic letters
// assigned to it. It serializes as the numeral, e.g. "7".
//
// The zero value is the empty string, which is not a valid Digit.
type Digit string

// String returns the numeral.
func (this Digit) String() string {
	return string(this)
}

// IsZero reports whether d is the zero value, the empty string. The numeral
// "0" is not a zero Digit.
func (this Digit) IsZero() bool {
	return this == ""
}

// Mnemonics returns the uppercase mnemonic letters for the digit, in keypad
// order. Digits 0 and 1 have none, so the slice is empty for them; a value
// outside 0-9 returns nil.
func (this Digit) Mnemonics() []string {
	return mnemonicsByDigit[this]
}

// Validate returns an error wrapping ErrInvalid unless the Digit is one ASCII
// numeral from 0 to 9.
func (this Digit) Validate() error {
	if err := digitValidation.Validate(this); err != nil {
		return errInvalidFn("%w", err)
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler, writing the numeral.
func (this Digit) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. It requires a single
// ASCII numeral; mnemonic letters are accepted only by ParseDigit.
func (this *Digit) UnmarshalText(b []byte) error {
	d := Digit(b)

	if err := d.Validate(); err != nil {
		return err
	}

	*this = d
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Digit as a JSON string.
func (this Digit) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(string(this))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// the numeral. A JSON null leaves the Digit unchanged.
func (this *Digit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer, so a Digit can be a query parameter.
func (this Digit) Value() (driver.Value, error) {
	return string(this), nil
}

// Scan implements sql.Scanner. It accepts a string or []byte and parses it like
// ParseDigit, so a mnemonic letter becomes its numeral.
func (this *Digit) Scan(src any) error {
	switch v := src.(type) {
	case string:
		d, err := ParseDigit(v)

		if err != nil {
			return err
		}

		*this = d
		return nil
	case []byte:
		d, err := ParseDigit(string(v))

		if err != nil {
			return err
		}

		*this = d
		return nil
	default:
		return errInvalidFn("cannot scan %T", src)
	}
}

// ParseDigit returns the Digit for s, which must be exactly one ASCII numeral
// or one ASCII letter in either case. The letter is resolved through the
// keypad mnemonics, so "q" returns 7. Anything else, including the empty
// string, whitespace, multiple characters and keypad symbols, returns an error
// wrapping ErrInvalid.
func ParseDigit(s string) (Digit, error) {
	if len(s) != 1 {
		return "", errFormatFn("%q must be exactly one character", s)
	}

	if c := s[0]; c >= '0' && c <= '9' {
		return Digit(s), nil
	}

	if d, ok := digitsByMnemonic[strings.ToUpper(s)]; ok {
		return d, nil
	}

	return "", errFormatFn("%q is not a numeral or a mnemonic letter", s)
}

// MustParseDigit is like ParseDigit but panics if s is not a valid Digit.
func MustParseDigit(s string) Digit {
	d, err := ParseDigit(s)

	if err != nil {
		panic(err)
	}

	return d
}

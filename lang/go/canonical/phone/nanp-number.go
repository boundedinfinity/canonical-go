// Package phone implements the NANP Number canonical-struct.
//
// Source of truth: canonical-entities/docs/phone/nanp-number.md
package phone

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	nanpText = regexp.MustCompile(`^\+1[2-9][0-9]{2}[2-9][0-9]{2}[0-9]{4}$`)

	nanpCountryCodeValidation = validation.String[string]("country-code").OneOf("1")
	nanpAreaValidation        = validation.String[string]("numbering-plan-area").Match(regexp.MustCompile(`^[2-9][0-9]{2}$`))
	nanpExchangeValidation    = validation.String[string]("central-office-code").Match(regexp.MustCompile(`^[2-9][0-9]{2}$`))
	nanpSubscriberValidation  = validation.String[string]("subscriber-number").Match(regexp.MustCompile(`^[0-9]{4}$`))

	// ErrInvalid is wrapped by every NANPNumber error.
	ErrInvalid           = errorer.New("invalid nanp number")
	ErrCountryCode       = errorer.New("country-code")
	ErrNumberingPlanArea = errorer.New("numbering-plan-area")
	ErrCentralOfficeCode = errorer.New("central-office-code")
	ErrSubscriberNumber  = errorer.New("subscriber-number")
	ErrFormat            = errorer.New("format")

	errInvalidNANPFn = errorer.Func(ErrInvalid)
	errCountryCodeFn = errorer.Func(ErrInvalid, ErrCountryCode)
	errAreaFn        = errorer.Func(ErrInvalid, ErrNumberingPlanArea)
	errExchangeFn    = errorer.Func(ErrInvalid, ErrCentralOfficeCode)
	errSubscriberFn  = errorer.Func(ErrInvalid, ErrSubscriberNumber)
	errFormatFn      = errorer.Func(ErrInvalid, ErrFormat)
)

// NANPNumber is a telephone number in the North American Numbering Plan: country
// code 1, a three-digit numbering plan area, a three-digit central office code
// and a four-digit subscriber number.
//
// It serializes as an E.164 string, e.g. "+14165551234".
type NANPNumber struct {
	CountryCode       string `json:"country-code"`
	NumberingPlanArea string `json:"numbering-plan-area"`
	CentralOfficeCode string `json:"central-office-code"`
	SubscriberNumber  string `json:"subscriber-number"`
}

// String returns the E.164 form, e.g. "+14165551234".
func (this NANPNumber) String() string {
	return "+" + this.CountryCode + this.NumberingPlanArea + this.CentralOfficeCode + this.SubscriberNumber
}

// IsZero reports whether the number is empty.
func (this NANPNumber) IsZero() bool {
	return this == NANPNumber{}
}

// IsFiction reports whether the number is reserved for fiction and examples:
// central office code 555 with a subscriber number 0100 through 0199.
func (this NANPNumber) IsFiction() bool {
	return this.CentralOfficeCode == "555" && strings.HasPrefix(this.SubscriberNumber, "01") ||
		this.CentralOfficeCode == "555" && this.SubscriberNumber >= "0100" && this.SubscriberNumber <= "0199"
}

// Validate checks every field and returns all failures joined together.
func (this NANPNumber) Validate() error {
	var errs []error

	if err := nanpCountryCodeValidation.Validate(this.CountryCode); err != nil {
		errs = append(errs, errCountryCodeFn("%w", err))
	}

	if err := nanpAreaValidation.Validate(this.NumberingPlanArea); err != nil {
		errs = append(errs, errAreaFn("%w", err))
	}

	if err := nanpExchangeValidation.Validate(this.CentralOfficeCode); err != nil {
		errs = append(errs, errExchangeFn("%w", err))
	}

	if err := nanpSubscriberValidation.Validate(this.SubscriberNumber); err != nil {
		errs = append(errs, errSubscriberFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler, encoding the E.164 string.
func (this NANPNumber) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. A JSON null leaves the number
// unchanged.
func (this *NANPNumber) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidNANPFn("%w", err)
	}

	number, err := ParseNANPNumber(s)

	if err != nil {
		return err
	}

	*this = number
	return nil
}

// ParseNANPNumber reads the E.164 form, e.g. "+14165551234", trimming
// surrounding whitespace first.
func ParseNANPNumber(s string) (NANPNumber, error) {
	text := strings.TrimSpace(s)

	if !nanpText.MatchString(text) {
		return NANPNumber{}, errFormatFn("%q", s)
	}

	return NANPNumber{
		CountryCode:       text[1:2],
		NumberingPlanArea: text[2:5],
		CentralOfficeCode: text[5:8],
		SubscriberNumber:  text[8:12],
	}, nil
}

// MustParseNANPNumber is like ParseNANPNumber but panics on error.
func MustParseNANPNumber(s string) NANPNumber {
	number, err := ParseNANPNumber(s)

	if err != nil {
		panic(err)
	}

	return number
}

// NewNANPNumber returns a validated NANPNumber.
func NewNANPNumber(area, exchange, subscriber string) (NANPNumber, error) {
	number := NANPNumber{
		CountryCode:       "1",
		NumberingPlanArea: area,
		CentralOfficeCode: exchange,
		SubscriberNumber:  subscriber,
	}

	if err := number.Validate(); err != nil {
		return NANPNumber{}, err
	}

	return number, nil
}

// MustNewNANPNumber is like NewNANPNumber but panics if the number is invalid.
func MustNewNANPNumber(area, exchange, subscriber string) NANPNumber {
	number, err := NewNANPNumber(area, exchange, subscriber)

	if err != nil {
		panic(err)
	}

	return number
}

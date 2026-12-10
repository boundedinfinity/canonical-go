package time

// Source of truth: canonical-entities/docs/measurement/time/quarter.md

import (
	"encoding/json"
	"strconv"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	quarterNumberValidation = validation.Integer[int]("number").Min(1).Max(4)

	// ErrInvalidQuarter is wrapped by every Quarter error.
	ErrInvalidQuarter = errorer.New("invalid quarter")
	ErrQuarterNumber  = errorer.New("number")

	errInvalidQuarterFn = errorer.Func(ErrInvalidQuarter)
	errQuarterNumberFn  = errorer.Func(ErrInvalidQuarter, ErrQuarterNumber)
)

var (
	Q1 = Quarter{Number: 1}
	Q2 = Quarter{Number: 2}
	Q3 = Quarter{Number: 3}
	Q4 = Quarter{Number: 4}

	// QuartersOfYear lists every Quarter in ascending order.
	QuartersOfYear = []Quarter{Q1, Q2, Q3, Q4}
)

// Quarter is a quarter of a year, numbered 1 through 4 from January, with no
// year of its own. It is written Q1 to Q4.
type Quarter struct {
	Number int `json:"number"`
}

// String returns the written form, e.g. Q2.
func (this Quarter) String() string {
	return "Q" + strconv.Itoa(this.Number)
}

// Validate checks every field and returns all failures joined together.
func (this Quarter) Validate() error {
	var errs []error

	if err := quarterNumberValidation.Validate(this.Number); err != nil {
		errs = append(errs, errQuarterNumberFn("%w", err))
	}

	return errorer.Join(errs...)
}

// StartMonth returns the quarter's first month.
func (this Quarter) StartMonth() Month {
	number := (this.Number-1)*3 + 1

	if number < 1 || number > 12 {
		return Month{}
	}

	return MonthsOfYear[number-1]
}

// Months returns the quarter's three months in order.
func (this Quarter) Months() []Month {
	if this.Validate() != nil {
		return nil
	}

	start := (this.Number - 1) * 3

	return []Month{MonthsOfYear[start], MonthsOfYear[start+1], MonthsOfYear[start+2]}
}

// MarshalText implements encoding.TextMarshaler.
func (this Quarter) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Quarter) UnmarshalText(b []byte) error {
	q, err := ParseQuarter(string(b))

	if err != nil {
		return err
	}

	*this = q
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this Quarter) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *Quarter) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidQuarterFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseQuarter reads Q1 to Q4 in any case, e.g. q3.
func ParseQuarter(s string) (Quarter, error) {
	if len(s) != 2 || (s[0] != 'Q' && s[0] != 'q') || s[1] < '1' || s[1] > '4' {
		return Quarter{}, errInvalidQuarterFn("%q is not a quarter", s)
	}

	return Quarter{Number: int(s[1] - '0')}, nil
}

// MustParseQuarter is like ParseQuarter but panics on error.
func MustParseQuarter(s string) Quarter {
	q, err := ParseQuarter(s)

	if err != nil {
		panic(err)
	}

	return q
}

// NewQuarter returns a validated Quarter for the given number.
func NewQuarter(number int) (Quarter, error) {
	quarter := Quarter{Number: number}

	if err := quarter.Validate(); err != nil {
		return Quarter{}, err
	}

	return quarter, nil
}

// MustNewQuarter is like NewQuarter but panics if the Quarter is invalid.
func MustNewQuarter(number int) Quarter {
	quarter, err := NewQuarter(number)

	if err != nil {
		panic(err)
	}

	return quarter
}

// quarterFromMonth returns the quarter a month falls in.
func quarterFromMonth(m Month) Quarter {
	number := m.Number()

	if number == 0 {
		return Quarter{}
	}

	return Quarter{Number: (number-1)/3 + 1}
}

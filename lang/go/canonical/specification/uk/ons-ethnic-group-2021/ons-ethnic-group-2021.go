// Package ons_ethnic_group_2021 implements the ONSEthnicGroup2021 data type.
//
// Source of truth: canonical-entities/docs/specifications/uk/ons-ethnic-group-2021.md
package ons_ethnic_group_2021

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	onseCodeValidation      = validation.Integer[int]("code").Min(1).Max(19)
	onseNameValidation      = validation.String[string]("name").Min(1).Max(100)
	onseGroupCodeValidation = validation.Integer[int]("group-code").Min(1).Max(5)
	onseGroupNameValidation = validation.String[string]("group-name").OneOf(
		"Asian, Asian British or Asian Welsh",
		"Black, Black British, Black Welsh, Caribbean or African",
		"Mixed or Multiple ethnic groups",
		"White",
		"Other ethnic group",
	)

	// ErrInvalidONSEthnicGroup2021 is wrapped by every ONSEthnicGroup2021
	// validation error.
	ErrInvalidONSEthnicGroup2021 = errorer.New("invalid ons ethnic group 2021")
	ErrId                        = id.ErrInvalid
	ErrCode                      = errorer.New("code")
	ErrName                      = errorer.New("name")
	ErrGroupCode                 = errorer.New("group-code")
	ErrGroupName                 = errorer.New("group-name")

	errONSEIdFn        = errorer.Func(ErrInvalidONSEthnicGroup2021, ErrId)
	errONSECodeFn      = errorer.Func(ErrInvalidONSEthnicGroup2021, ErrCode)
	errONSENameFn      = errorer.Func(ErrInvalidONSEthnicGroup2021, ErrName)
	errONSEGroupCodeFn = errorer.Func(ErrInvalidONSEthnicGroup2021, ErrGroupCode)
	errONSEGroupNameFn = errorer.Func(ErrInvalidONSEthnicGroup2021, ErrGroupName)
)

// ONSEthnicGroup2021 is one of the 19 ethnic groups in the Office for National
// Statistics' Census 2021 classification for England and Wales, such as
// "White: Irish", with the high-level group it belongs to.
type ONSEthnicGroup2021 struct {
	Id        id.ID  `json:"id"`
	Code      int    `json:"code"`
	Name      string `json:"name"`
	GroupCode int    `json:"group-code"`
	GroupName string `json:"group-name"`
}

// Validate checks every field and returns all failures together. Each failure
// wraps ErrInvalidONSEthnicGroup2021 and the field's sentinel (ErrCode, etc.).
// Name, GroupCode and GroupName must equal the entry with this Code in
// ons-ethnic-group-2021.json, so a group outside that file fails validation.
func (this ONSEthnicGroup2021) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errONSEIdFn("%w", err))
	}

	if err := onseCodeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errONSECodeFn("%w", err))
	} else if entry, ok := onseEntries[this.Code]; !ok {
		errs = append(errs, errONSECodeFn("%d is not in ons-ethnic-group-2021.json", this.Code))
	} else {
		if this.Name != entry.Name {
			errs = append(errs, errONSENameFn("%q does not equal the ons-ethnic-group-2021.json name %q", this.Name, entry.Name))
		}

		if this.GroupCode != entry.GroupCode {
			errs = append(errs, errONSEGroupCodeFn("%d does not equal the ons-ethnic-group-2021.json group-code %d", this.GroupCode, entry.GroupCode))
		}

		if this.GroupName != entry.GroupName {
			errs = append(errs, errONSEGroupNameFn("%q does not equal the ons-ethnic-group-2021.json group-name %q", this.GroupName, entry.GroupName))
		}
	}

	if err := onseNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errONSENameFn("%v", err))
	}

	if err := onseGroupCodeValidation.Validate(this.GroupCode); err != nil {
		errs = append(errs, errONSEGroupCodeFn("%w", err))
	}

	if err := onseGroupNameValidation.Validate(this.GroupName); err != nil {
		errs = append(errs, errONSEGroupNameFn("%v", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ONSEthnicGroup2021) MarshalJSON() ([]byte, error) {
	type alias ONSEthnicGroup2021
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ONSEthnicGroup2021. The receiver is unchanged on error or JSON null.
func (this *ONSEthnicGroup2021) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ONSEthnicGroup2021
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	group := ONSEthnicGroup2021(decoded)

	if err := group.Validate(); err != nil {
		return err
	}

	*this = group
	return nil
}

// NewONSEthnicGroup2021 returns a validated ONSEthnicGroup2021 with a new ID.
func NewONSEthnicGroup2021(code int, name string, groupCode int, groupName string) (ONSEthnicGroup2021, error) {
	group := ONSEthnicGroup2021{
		Id:        id.Random(),
		Code:      code,
		Name:      name,
		GroupCode: groupCode,
		GroupName: groupName,
	}

	if err := group.Validate(); err != nil {
		return ONSEthnicGroup2021{}, err
	}

	return group, nil
}

// MustNewONSEthnicGroup2021 is like NewONSEthnicGroup2021 but panics if the
// group is invalid.
func MustNewONSEthnicGroup2021(code int, name string, groupCode int, groupName string) ONSEthnicGroup2021 {
	group, err := NewONSEthnicGroup2021(code, name, groupCode, groupName)

	if err != nil {
		panic(err)
	}

	return group
}

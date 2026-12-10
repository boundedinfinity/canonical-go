// Package affix implements the Prefix, Suffix, Prefix Category, Suffix
// Category, and Affix Formatter data types.
//
// Source of truth: canonical-entities/docs/person/affix/prefix.md,
// canonical-entities/docs/person/affix/suffix.md,
// canonical-entities/docs/person/affix/prefix-category.md,
// canonical-entities/docs/person/affix/suffix-category.md,
// canonical-entities/docs/person/affix/affix-formatter.md
package affix

import (
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// Field sentinels shared by every type in the package. Each failure also wraps
// its type's own sentinel, e.g. ErrInvalidPrefix.
var (
	ErrId            = id.ErrInvalid
	ErrName          = errorer.New("name")
	ErrAbbreviations = errorer.New("abbreviations")
	ErrDescription   = errorer.New("description")
	ErrCategory      = errorer.New("category")
)

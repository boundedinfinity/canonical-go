package iso_3166_2

// Source of truth: the ## Notes and ## Data sections of
// canonical-entities/docs/specifications/iso/iso-3166-2.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"slices"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// maxChainDepth bounds the parent chain while loading. The chain is followed
// with recursion there, so bad data (a cycle) must be stopped before it can
// overflow the stack.
const maxChainDepth = 64

var (
	//go:embed iso-3166-2.json
	// ISO31662JSON is the embedded copy of iso-3166-2.json.
	ISO31662JSON []byte

	// entries holds every row of iso-3166-2.json, in file order.
	entries = mustLoadEntries()

	// entriesByCode is the membership lookup behind the spec's "one of the
	// code values in iso-3166-2.json" rule.
	entriesByCode = indexEntries(entries)

	// ErrNotFound is returned by Resolve when no entry has the given code.
	ErrNotFound = errorer.New("not found")

	// ISOs holds every entry in the embedded data, in file order.
	ISOs = mustLoad()
)

// entry is one row of iso-3166-2.json. The file also has a "reference" key,
// which the spec's model does not hold, so it is not decoded here.
type entry struct {
	Code    string `json:"code"`
	Country string `json:"country"`
	Name    string `json:"name"`
	Parent  string `json:"parent"`
}

// ISO31662List is the set of ISO31662 entries in the embedded data.
type ISO31662List struct {
	all    []ISO31662
	byCode map[string]int
}

// All returns every entry, in file order.
func (this ISO31662List) All() []ISO31662 {
	return slices.Clone(this.all)
}

// ByCode returns the entry whose Code equals code. The term also matches
// without the hyphen and ignores case, so "USAL", "us-al", and "US-AL" all
// find the same entry.
func (this ISO31662List) ByCode(code string) (ISO31662, bool) {
	if i, ok := this.byCode[codeKey(code)]; ok {
		return this.all[i], true
	}

	return ISO31662{}, false
}

// Resolve returns the entry with a given code. It is the resolver that
// ISO31662Dto.ToModel uses for Parent.
func (this ISO31662List) Resolve(code string) (ISO31662, error) {
	if iso, ok := this.ByCode(code); ok {
		return iso, nil
	}

	return ISO31662{}, fmt.Errorf("iso 3166-2 %q %w", code, ErrNotFound)
}

// ByCode returns the entry in ISOs whose Code matches code. It is shorthand
// for ISOs.ByCode.
func ByCode(code string) (ISO31662, bool) {
	return ISOs.ByCode(code)
}

// codeKey is the lookup key for a code: lowercase, without the hyphen.
func codeKey(code string) string {
	return strings.ReplaceAll(strings.ToLower(code), "-", "")
}

// mustLoadEntries decodes the embedded rows, in file order, and rejects a
// repeated code: the spec requires each Code to be unique across entries.
func mustLoadEntries() []entry {
	var rows []entry

	if err := json.Unmarshal(ISO31662JSON, &rows); err != nil {
		panic(fmt.Errorf("iso_3166_2: loading iso-3166-2.json: %w", err))
	}

	seen := map[string]bool{}

	for _, row := range rows {
		if seen[row.Code] {
			panic(fmt.Errorf("iso_3166_2: loading iso-3166-2.json: repeated code %q", row.Code))
		}

		seen[row.Code] = true
	}

	return rows
}

func indexEntries(rows []entry) map[string]entry {
	byCode := make(map[string]entry, len(rows))

	for _, row := range rows {
		byCode[row.Code] = row
	}

	return byCode
}

// mustLoad builds every entry from entries, matching each row's country to the
// ISO 3166-1 Alpha2Code and linking each Parent by Code, and keeps file order. A
// failure here means the embedded data is bad, so it panics.
func mustLoad() ISO31662List {
	built := map[string]ISO31662{}
	building := map[string]bool{}

	var build func(code string, depth int) (ISO31662, error)

	build = func(code string, depth int) (ISO31662, error) {
		if iso, ok := built[code]; ok {
			return iso, nil
		}

		if building[code] {
			return ISO31662{}, fmt.Errorf("parent chain repeats %q", code)
		}

		if depth > maxChainDepth {
			return ISO31662{}, fmt.Errorf("parent chain is deeper than %d", maxChainDepth)
		}

		row, ok := entriesByCode[code]

		if !ok {
			return ISO31662{}, fmt.Errorf("%q is not in iso-3166-2.json", code)
		}

		country, err := iso_3166.CountryCodes.Resolve(row.Country)

		if err != nil {
			return ISO31662{}, fmt.Errorf("country %q: %w", row.Country, err)
		}

		iso := ISO31662{
			Id:      id.Random(),
			Code:    row.Code,
			Country: country,
			Name:    row.Name,
		}

		building[code] = true
		defer delete(building, code)

		if row.Parent != "" {
			parent, err := build(row.Parent, depth+1)

			if err != nil {
				return ISO31662{}, fmt.Errorf("parent %q: %w", row.Parent, err)
			}

			iso.Parent = optioner.Some(parent)
		}

		if err := iso.Validate(); err != nil {
			return ISO31662{}, err
		}

		built[code] = iso
		return iso, nil
	}

	list := ISO31662List{
		all:    make([]ISO31662, 0, len(entries)),
		byCode: make(map[string]int, len(entries)),
	}

	for _, row := range entries {
		iso, err := build(row.Code, 0)

		if err != nil {
			panic(fmt.Errorf("iso_3166_2: loading iso-3166-2.json: %w", err))
		}

		list.byCode[codeKey(iso.Code)] = len(list.all)
		list.all = append(list.all, iso)
	}

	return list
}

// ISOs is a resolve.Resolver[string, ISO31662], so a DTO's Parent can be
// resolved from the embedded data.
var _ resolve.Resolver[string, ISO31662] = ISOs

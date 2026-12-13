package pretty_good_privacy_key_algorithm

// Source of truth: canonical-entities/docs/credential/digital/pretty-good-privacy-key-algorithm.md

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PrettyGoodPrivacyKeyAlgorithmJSON is the embedded copy of
// pretty-good-privacy-key-algorithm.json.
//
//go:embed pretty-good-privacy-key-algorithm.json
var PrettyGoodPrivacyKeyAlgorithmJSON []byte

// PrettyGoodPrivacyKeyAlgorithms holds every algorithm in the embedded data, in
// file order.
var PrettyGoodPrivacyKeyAlgorithms = loadAlgorithms()

// algorithmsByCode indexes the embedded algorithms by their Code.
var algorithmsByCode = indexByCode(PrettyGoodPrivacyKeyAlgorithms)

// ByCode returns the algorithm with the given code from the embedded data.
func ByCode(code string) (PrettyGoodPrivacyKeyAlgorithm, bool) {
	algorithm, ok := algorithmsByCode[code]
	return algorithm, ok
}

type algorithmRow struct {
	Id          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// loadAlgorithms decodes the embedded data with an unexported row struct: no
// DTO, no validation, so package init cannot depend on the validators.
func loadAlgorithms() []PrettyGoodPrivacyKeyAlgorithm {
	var rows []algorithmRow

	if err := json.Unmarshal(PrettyGoodPrivacyKeyAlgorithmJSON, &rows); err != nil {
		panic(fmt.Errorf("pretty_good_privacy_key_algorithm: loading pretty-good-privacy-key-algorithm.json: %w", err))
	}

	algorithms := make([]PrettyGoodPrivacyKeyAlgorithm, len(rows))

	for i, row := range rows {
		parsed, err := id.Parse(row.Id)

		if err != nil {
			panic(fmt.Errorf("pretty_good_privacy_key_algorithm: row %d: %w", i, err))
		}

		algorithms[i] = PrettyGoodPrivacyKeyAlgorithm{
			Id:          parsed,
			Code:        row.Code,
			Name:        optioner.OfZero(row.Name),
			Description: optioner.OfZero(description.Description(row.Description)),
		}
	}

	return algorithms
}

func indexByCode(algorithms []PrettyGoodPrivacyKeyAlgorithm) map[string]PrettyGoodPrivacyKeyAlgorithm {
	index := make(map[string]PrettyGoodPrivacyKeyAlgorithm, len(algorithms))

	for _, algorithm := range algorithms {
		index[algorithm.Code] = algorithm
	}

	return index
}

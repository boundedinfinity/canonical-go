package secure_shell_key_algorithm

// Source of truth: canonical-entities/docs/credential/digital/secure-shell-key-algorithm.md

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SecureShellKeyAlgorithmJSON is the embedded copy of
// secure-shell-key-algorithm.json.
//
//go:embed secure-shell-key-algorithm.json
var SecureShellKeyAlgorithmJSON []byte

// SecureShellKeyAlgorithms holds every algorithm in the embedded data, in file
// order.
var SecureShellKeyAlgorithms = loadAlgorithms()

// algorithmsByCode indexes the embedded algorithms by their Code.
var algorithmsByCode = indexByCode(SecureShellKeyAlgorithms)

// ByCode returns the algorithm with the given code from the embedded data.
func ByCode(code string) (SecureShellKeyAlgorithm, bool) {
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
func loadAlgorithms() []SecureShellKeyAlgorithm {
	var rows []algorithmRow

	if err := json.Unmarshal(SecureShellKeyAlgorithmJSON, &rows); err != nil {
		panic(fmt.Errorf("secure_shell_key_algorithm: loading secure-shell-key-algorithm.json: %w", err))
	}

	algorithms := make([]SecureShellKeyAlgorithm, len(rows))

	for i, row := range rows {
		parsed, err := id.Parse(row.Id)

		if err != nil {
			panic(fmt.Errorf("secure_shell_key_algorithm: row %d: %w", i, err))
		}

		algorithms[i] = SecureShellKeyAlgorithm{
			Id:          parsed,
			Code:        row.Code,
			Name:        optioner.OfZero(row.Name),
			Description: optioner.OfZero(description.Description(row.Description)),
		}
	}

	return algorithms
}

func indexByCode(algorithms []SecureShellKeyAlgorithm) map[string]SecureShellKeyAlgorithm {
	index := make(map[string]SecureShellKeyAlgorithm, len(algorithms))

	for _, algorithm := range algorithms {
		index[algorithm.Code] = algorithm
	}

	return index
}

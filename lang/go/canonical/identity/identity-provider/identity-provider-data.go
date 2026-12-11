package identity_provider

// Source of truth: the data file linked from
// canonical-entities/docs/identity/identity-provider.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// IdentityProviderJSON is the embedded copy of identity-provider.json: the most
// common identity providers, as a JSON array of IdentityProviderDto.
//
//go:embed identity-provider.json
var IdentityProviderJSON []byte

// IdentityProviders holds every identity provider in the embedded data, in file
// order.
var IdentityProviders = mustLoadIdentityProviders()

func mustLoadIdentityProviders() []IdentityProvider {
	var dtos []IdentityProviderDto

	if err := json.Unmarshal(IdentityProviderJSON, &dtos); err != nil {
		panic(fmt.Errorf("identity_provider: loading identity providers: %w", err))
	}

	values := make([]IdentityProvider, len(dtos))

	for i, dto := range dtos {
		value, err := dto.ToModel()

		if err != nil {
			panic(fmt.Errorf("identity_provider: loading identity provider %d: %w", i, err))
		}

		values[i] = value
	}

	return values
}

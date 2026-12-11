# One shared resolver package

[ADR-0003](0003-repository-over-models.md) removed a shared `resolve` package and had every model package declare its own `Resolver`, `ErrResolve`, and resolution helpers. In practice that produced 26 near-identical `resolver.go` files whose only differences were the package clause, so this reverses that part of the decision.

## Decision

- `lang/go/resolve` holds one `Resolver[K, T]` interface, a `Func[K, T]` adapter, the `ErrResolve` and `ErrNoResolver` sentinels, and the four helpers `One`, `All`, `Option`, `OptionAll`.
- Every package uses it: a DTO's `ToModel` takes `resolve.Resolver[K, T]` parameters and calls `resolve.Option` / `resolve.One` / `resolve.All` / `resolve.OptionAll`.
- The repositories implement it, not the models: an entity has no way to look itself up, while a repository already has `Resolve(key) (T, error)`. Each repository asserts the implementation next to its type declaration:

  ```go
  var _ resolve.Resolver[id.ID, passport.Passport] = (*passportRepository)(nil)
  ```

- `lang/go/resolve` imports no model package. DTO signatures name concrete resolved types such as `resolve.Resolver[id.ID, country.Country]`, so a model import would be an import cycle. The package stays structural: interface, adapter, sentinels, helpers.
- A model package has no `resolver.go` file. A model that references nothing has a DTO that converts without resolvers at all.

## Consequences

- Adding a model no longer means copying 105 lines of resolver plumbing.
- `docs/global-notes/dto.md` describes one `resolve.Resolver`, and `AGENTS.md`'s DTO bullet points at it.
- Resolution failures still wrap `resolve.ErrResolve`, so existing callers that test the sentinel keep working; only its package changed.
- The type parameter order is `Resolver[K, T]` — key first, as before — so the diff at every call site is the package qualifier, not the type arguments.
- Repositories keep a compile-time assertion, so a repository that stops being a resolver for the entity it serves fails to build rather than at the first `ToModel` call.

# Contributing to mf-cli

## Development Setup

1. Go 1.26+ required
2. Clone the repository
3. Run `make test` to verify your setup

### Optional Tools

- [golangci-lint](https://golangci-lint.run/) v2 — `make lint`
- [goreleaser](https://goreleaser.com/) — `goreleaser check`

## Making Changes

- Follow existing code patterns (Cobra commands in `cmd/`, business logic in `internal/`)
- All external API calls must be mockable via `httptest`
- Run `make lint` before submitting

### Command patterns (legacy vs. new)

There are intentionally **two** Cobra command patterns in this repo:

- **Legacy (accounting commands):** package-global flag variables (`format`,
  `fields`, `debug`), `Run` handlers that call `os.Exit` via `exitError`,
  and `outputResult` writing directly to `os.Stdout`. Existing `cmd/journals.go`
  and friends follow this pattern.
- **New (invoice commands):** dependency injection via `cmdDeps`, pure
  `runFoo(deps, opts)` runner functions returning `error`, options structs
  built from a `parseFooOptions(cmd, args)` helper, and writes through
  injected `io.Writer` values (`outputResultTo`). Cobra `RunE` is a thin
  wrapper that calls the pure runner and routes errors through
  `exitInvoiceAPIError` / `exitError`.

New commands should follow the new pattern. Existing commands stay as-is
unless a separate refactor PR converts them.

### Invoice model imports

When importing the invoice model package, alias it as `invoicemodel` so
the call site reads consistently across files:

```go
import invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
```

### Test fixtures

Invoice testdata under `internal/api/testdata/` is pinned to the
committed `iv_openapi.yaml`. When you regenerate fixtures, update
`internal/api/testdata/README.md` so the provenance manifest stays in
sync. Fixture filenames using the `*_minimal.json` suffix indicate
schema-required minimums rather than full spec examples.

## Testing Policy

- Run: `make test` (includes `-race` flag)
- See [CLAUDE.md](CLAUDE.md) for the full testing policy

## Pull Requests

- One feature/fix per PR
- Ensure CI passes (lint + test)
- Japanese or English in commit messages — both are welcome

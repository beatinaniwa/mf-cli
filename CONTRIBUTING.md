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

## Testing Policy

- Run: `make test` (includes `-race` flag)
- See [CLAUDE.md](CLAUDE.md) for the full testing policy

## Pull Requests

- One feature/fix per PR
- Ensure CI passes (lint + test)
- Japanese or English in commit messages — both are welcome

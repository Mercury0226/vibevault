# Contributing to VibeKey

Thank you for your interest in contributing!

## Development Setup

### Prerequisites

- Go 1.25+ (pure Go build, no CGO/GCC needed)

### Build

```bash
git clone https://github.com/Mercury0226/vibekey
cd vibekey
go mod tidy
make build
```

### Test

```bash
make test
```

### Lint

```bash
# Install golangci-lint first: https://golangci-lint.run/welcome/install/
make lint
```

## Project Structure

```
cmd/vibekey/         CLI entry point
internal/
  cli/               Cobra command definitions
  vault/             Encrypted storage, keyring, profiles, audit
  project/           vibekey.toml parsing and gitignore management
  mcp/               MCP server (official go-sdk, stdio transport)
  install/           AI client MCP configuration writers
docs/
  integrations/      Per-client setup guides
  examples/          Usage walkthroughs
  SECURITY.md        Security design document
  ROADMAP.md         Feature roadmap
```

## Security Rules

When contributing code that touches secrets:

1. **Never** log, print, or return secret values in MCP responses
2. **Always** use `vault.ReadSecretFromTerminal` for interactive input
3. **Always** call `project.EnsureIgnoreFiles` when writing files with secrets
4. **Always** set restrictive permissions for secret files
5. **Always** call `store.LogAudit` when accessing secret values
6. **Test** that no command output contains actual secret values

## Pull Request Process

1. Fork the repo and create a feature branch
2. Write tests for new functionality
3. Ensure `make test` passes
4. Update documentation if needed
5. Submit a PR with a clear description

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`)
- Use meaningful variable names
- Keep functions focused and small
- Document exported types and functions

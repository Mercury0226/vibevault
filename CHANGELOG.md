# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Zero-config `add` command**: `vibevault add <name>` auto-initializes the vault, stores the secret, creates/updates a profile with env var mapping, links to the current project, and unlocks the vault -- all in one command.
- **Security policy**: Added `SECURITY.md` with vulnerability reporting instructions.
- **GoReleaser**: Added `.goreleaser.yml` for automated cross-platform builds, checksums, Homebrew tap, and Scoop bucket updates.
- **Release workflow**: `.github/workflows/release.yml` triggers on tag push to create GitHub Releases via GoReleaser.
- **CODEOWNERS**: `.github/CODEOWNERS` for automatic PR review assignment.
- **Codecov**: CI now uploads coverage to Codecov; badge added to README.

### Changed

- **README**: Simplified quick start and documentation links; added Codecov badge.
- **CLI help**: Root command help now shows the short quick start path first.
- **Homebrew Formula**: Added explicit `version` line; noted sha256 is filled by GoReleaser.
- **Scoop manifest**: Added autoupdate hash extraction from `checksums.txt`; placeholder hashes for current release.
- **CONTRIBUTING**: Added Releases section (GoReleaser flow) and CLA/DCO clarification.
- **CI**: Replaced artifact upload with Codecov upload.

### Removed

- **Developer docs**: Removed internal architecture / roadmap / CI/CD / security design docs from `docs/`.

## [0.1.0] - 2026-02-08

### Added

- **Encrypted vault**: SQLite database with AES-256-GCM encryption; master key stored in OS keyring (Windows Credential Manager, macOS Keychain, Linux secret-service).
- **Secret management**: `vibekey set`, `get`, `list`, `remove` commands for CRUD operations on secrets.
- **Profile system**: Create named profiles with environment variable mappings (`vibekey profile create/add/list/show`).
- **Project linking**: `vibekey link --profiles` creates a committable `vibekey.toml` (no secrets inside).
- **Environment injection**: `vibekey run -- <cmd>` injects secrets as env vars without writing to disk.
- **File materialization**: `vibekey materialize` writes `.env.local` with auto-gitignore and restrictive file permissions.
- **MCP server** (stdio transport) with tools:
  - `profiles_list` -- list profiles and env var mappings (no values).
  - `project_inspect` -- inspect project secret requirements.
  - `env_materialize` -- write `.env` file with redacted response.
  - `env_inject` -- return `vibekey run` command string.
  - `audit_tail` -- view recent access log.
  - `secrets_list` -- list secret metadata.
- **One-command MCP installation** for 6 AI coding tools: Cursor, Claude Code, Continue, Cline, Windsurf, Zed.
- **Unlock/lock sessions**: `vibekey unlock --ttl` for time-limited sensitive operations; `vibekey lock` to revoke.
- **Audit logging**: Every secret access logged with timestamp, client, project, and variable names (never values); HMAC-chained integrity verification via `vibekey audit verify`.
- **Default no-reveal policy**: MCP tools never return secret values in responses.
- **Per-client MCP auth**: Unique tokens per MCP client (stored as hashes) with policy-based access control.
- **Cross-platform support**: Single binary for Windows, macOS, and Linux (pure Go, no CGO).
- **Install scripts**: `install.sh` (macOS/Linux) and `install.ps1` (Windows) with checksum verification.
- **Security documentation**: Threat model, defense-in-depth strategies, and contributor security checklist.

### Security

- Secret values never appear in MCP responses, CLI output, or audit logs.
- Vault directory created with mode 0700; materialized files set to 0600.
- Master key never written to disk or exposed as environment variable.

[Unreleased]: https://github.com/Mercury0226/vibevault/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/Mercury0226/vibevault/releases/tag/v0.1.0

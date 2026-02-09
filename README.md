# VibeVault

[![CI](https://github.com/Mercury0226/vibevault/actions/workflows/ci.yml/badge.svg)](https://github.com/Mercury0226/vibevault/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/Mercury0226/vibevault/graph/badge.svg)](https://codecov.io/gh/Mercury0226/vibevault)
[![Go Report Card](https://goreportcard.com/badge/github.com/Mercury0226/vibevault)](https://goreportcard.com/report/github.com/Mercury0226/vibevault)
[![Release](https://img.shields.io/github/v/release/Mercury0226/vibevault)](https://github.com/Mercury0226/vibevault/releases/latest)
[![Go](https://img.shields.io/badge/go-1.25-blue)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

**One vault, every AI coding tool.** Centralized API key management for AI coding tools.

Store your API keys once, and let Cursor, Claude Code, Windsurf, Cline, Continue, Zed access them securely via MCP — without exposing plaintext values to the model.

---

## Table of Contents

- [Why VibeVault?](#why-vibevault)
- [Quick Start](#quick-start)
- [Installation](#installation)
- [How It Works](#how-it-works)
- [Supported AI Coding Tools](#supported-ai-coding-tools)
- [CLI Reference](#cli-reference)
- [Security](#security)
- [Project Configuration](#project-configuration-vibevaulttoml)
- [CI/CD Integration](#cicd-integration)
- [Troubleshooting](#troubleshooting)
- [Comparison with Alternatives](#comparison-with-alternatives)
- [Upgrading from VibeKey](#upgrading-from-vibekey)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## Why VibeVault?

If you use AI coding tools, you likely face these problems:

- **Scattered secrets** — `.env` files, shell exports, and editor settings all hold different copies of the same keys.
- **Plaintext exposure** — AI tools can read (and accidentally leak) API keys from config files and environment variables.
- **Repetitive setup** — Every new project means copying `.env.example`, pasting keys, and hoping `.gitignore` is right.
- **No audit trail** — You have no idea which tool accessed which key, or when.

VibeVault solves all of these:

| Problem | VibeVault Solution |
|---|---|
| Keys scattered across projects | One encrypted vault, shared via profiles |
| AI models see plaintext secrets | MCP tools return metadata only, never values |
| Manual `.env` setup per project | `vibevault add` auto-configures everything |
| No access visibility | Tamper-evident audit log with HMAC chain |
| Platform-specific quirks | Single binary for Windows, macOS, and Linux |

## Quick Start

```bash
# 1. Install (single binary, zero dependencies)
curl -sSf https://raw.githubusercontent.com/Mercury0226/vibevault/main/install.sh | bash
# Windows: irm https://raw.githubusercontent.com/Mercury0226/vibevault/main/install.ps1 | iex

# 2. Add your keys (auto-creates vault, profile, and project config)
vibevault add openai.api_key
vibevault add supabase.url
vibevault add stripe.secret_key

# 3. Connect your AI tools (one time each)
vibevault install cursor
vibevault install claude-code

# Use your keys:
vibevault run -- npm run dev        # Inject as env vars
vibevault materialize               # Or write .env.local
```

The `add` command handles everything on first run: initializes the vault, stores the secret, creates a profile with env var mapping, links to the current project, and unlocks the vault.

If you already have a `.env` file, you can import it:

```bash
vibevault import .env --profile myapp --link
vibevault install cursor
```

## Installation

### Shell Script (macOS / Linux)

```bash
curl -sSf https://raw.githubusercontent.com/Mercury0226/vibevault/main/install.sh | bash
```

### PowerShell (Windows)

```powershell
irm https://raw.githubusercontent.com/Mercury0226/vibevault/main/install.ps1 | iex
```

### Homebrew (macOS / Linux)

```bash
brew install Mercury0226/vibevault/vibevault
```

### Scoop (Windows)

```powershell
scoop bucket add vibevault https://github.com/Mercury0226/scoop-vibevault
scoop install vibevault
```

### Go Install

```bash
go install github.com/Mercury0226/vibevault/cmd/vibevault@latest
```

### From Source

```bash
git clone https://github.com/Mercury0226/vibevault.git
cd vibevault
make build    # binary at ./vibevault
make install  # installs to $GOPATH/bin
```

## How It Works

```
┌─────────────────────────────────────────────────────────┐
│  AI Coding Tools (Cursor, Claude Code, Continue, ...)   │
│                                                         │
│  "What keys does this project need?"                    │
│  "Set up .env for me"                                   │
│  "Run the dev server with all keys"                     │
└──────────────────────┬──────────────────────────────────┘
                       │ MCP (stdio)
                       ▼
┌──────────────────────────────────────────────────────────┐
│  vibevault MCP Server                                      │
│                                                          │
│  Tools:                                                  │
│    profiles_list    → list profiles + env mappings       │
│    project_inspect  → what this project needs            │
│    env_diff         → missing/matched/extra secrets      │
│    vault_status     → unlock status + counts             │
│    setup_guide      → next-step commands for the user    │
│    doctor           → diagnostics + fix suggestions      │
│    env_materialize  → write .env.local (redacted reply)  │
│    env_inject       → suggest vibevault run command        │
│    audit_tail       → recent usage log                   │
│    secrets_list     → secret metadata (no values)        │
└──────────────────────┬───────────────────────────────────┘
                       │
                       ▼
┌──────────────────────────────────────────────────────────┐
│  Local Encrypted Vault (SQLite + AES-256-GCM)            │
│  Master key → OS Keyring (Windows Credential Manager,    │
│               macOS Keychain, Linux secret-service)       │
└──────────────────────────────────────────────────────────┘
```

## Supported AI Coding Tools

| Tool | MCP Support | Install Command |
|---|---|---|
| Cursor | Supported | `vibevault install cursor` |
| Claude Code | Supported | `vibevault install claude-code` |
| VS Code (Copilot Chat) | Supported | `vibevault install copilot` |
| Continue | Supported | `vibevault install continue` |
| Cline | Supported | `vibevault install cline` |
| Windsurf | Supported | `vibevault install windsurf` |
| Zed | Supported | `vibevault install zed` |

For tools without MCP support, use `vibevault run` or `vibevault materialize` as universal fallbacks.

See the [integration guides](docs/integrations/) for detailed setup instructions.

## CLI Reference

### Zero-Config (Recommended)

| Command | Description |
|---|---|
| `vibevault add <name>` | Add a secret and update the current project setup |
| `vibevault import <file> --profile <name> --link` | Import a .env file and create a linked profile |
| `vibevault install <client>` | Configure MCP server in an AI coding tool |
| `vibevault run -- <cmd>` | Run command with secrets injected as env vars |
| `vibevault materialize` | Write secrets to .env.local (auto-ignore + restrictive permissions) |

### Full Commands

| Command | Description |
|---|---|
| `vibevault quickstart` | Interactive one-step setup wizard |
| `vibevault status` | Show vault, unlock, secrets, profiles, and project status |
| `vibevault doctor` | Diagnose vault health, MCP installations, and project configuration |
| `vibevault init` | Initialize local vault (generates master key in OS keyring) |
| `vibevault set <name>` | Store a secret (no auto-profile or auto-link) |
| `vibevault get <name>` | Print redacted metadata (not the value) |
| `vibevault list` | List all secrets with metadata |
| `vibevault remove <name>` | Delete a secret |
| `vibevault scan [path]` | Scan for hardcoded secrets in source files |
| `vibevault import <file>` | Import secrets from a .env file |
| `vibevault profile create <name>` | Create a named profile |
| `vibevault profile add <profile> <secret> --env VAR` | Add secret to profile with env mapping |
| `vibevault profile list` | List all profiles |
| `vibevault profile show <name>` | Show profile details (env mappings, no values) |
| `vibevault link --profiles p1,p2` | Link profiles to current project |
| `vibevault unlock [--ttl 1h]` | Enable sensitive ops for a limited time |
| `vibevault install-list` | List all supported AI coding tools for install |
| `vibevault policy allow\|deny\|list` | Manage MCP client/project policy rules |
| `vibevault audit [--tail 20]` | View recent secret access log |
| `vibevault audit verify` | Verify audit log integrity (HMAC chain) |
| `vibevault backup [-o file]` | Export an encrypted vault backup (.vkb) |
| `vibevault restore [backup-file]` | Restore vault from an encrypted backup |
| `vibevault ci export\|run` | CI helpers for injecting secrets from an encrypted backup |
| `vibevault completion [bash\|zsh\|fish\|powershell]` | Generate shell completion script |
| `vibevault mcp-server` | Start MCP server (called by AI tools, not you) |

## Security

- **Encryption**: AES-256-GCM with HKDF-SHA256 key derivation; master key stored in OS keyring.
- **No plaintext by default**: MCP tools never return secret values. `vibevault run` injects into child process env only.
- **Unlock with TTL**: `vibevault unlock --ttl 1h` gates run/materialize/MCP sensitive tools.
- **Minimum exposure**: Each project only sees the secrets declared in its `vibevault.toml`.
- **Per-client MCP auth + policy**: MCP clients get unique tokens (stored as hashes) and need explicit per-project approval for sensitive tools.
- **Audit trail**: Every inject/materialize is logged with timestamp, client, project, and variable names (never values); integrity can be verified with `vibevault audit verify`.
- **Git + AI safety**: `vibevault materialize` updates `.gitignore`, AI ignore files, and sets restrictive file permissions (0600).

Secret values are never returned via MCP responses. Use `vibevault run` (env injection) or `vibevault materialize` (writes a file) when you need values.

For security researchers: see [SECURITY.md](SECURITY.md) for our vulnerability reporting policy.

## Project Configuration (`vibevault.toml`)

This file is **auto-created by `vibevault add`** and is safe to commit (no secrets inside):

```toml
[vibevault]
profiles = ["default"]

# Optional: override env var names for this project
[env_overrides]
"openai.api_key" = "NEXT_PUBLIC_OPENAI_KEY"

# Optional: add project-specific secrets not in any profile
[extra_secrets]
"twilio.auth_token" = "TWILIO_AUTH_TOKEN"
```

> [!NOTE]
> You don't need to create this file manually. `vibevault add` creates and updates it automatically.
> For advanced multi-profile setups, use `vibevault link --profiles p1,p2`.

## CI/CD Integration

VibeVault provides a GitHub Action for injecting secrets from an encrypted vault backup into CI workflows:

```yaml
- uses: Mercury0226/vibevault@v1
  with:
    backup-file: secrets.vkb
    backup-password: ${{ secrets.VIBEVAULT_BACKUP_PASSWORD }}
```

Create a backup with `vibevault backup -o secrets.vkb`, store it in your repo (it is encrypted), and add the password as a GitHub Secret. See `vibevault ci --help` for more details.

## Troubleshooting

### "vault not initialized"

Run `vibevault add <name>` (recommended) or `vibevault init` to create the vault and store a master key in your OS keyring.

### "unlock required"

Sensitive operations (`run`, `materialize`, MCP injection) require an active unlock session. Run:

```bash
vibevault unlock --ttl 1h
```

### MCP tool not showing up in my AI editor

1. Verify the install succeeded: `vibevault install <tool>` (re-running is safe).
2. Restart your AI coding tool after installation.
3. Run `vibevault doctor` to diagnose common issues.
4. Check the [integration guide](docs/integrations/) for your specific tool.

### OS keyring errors on Linux

VibeVault requires a running D-Bus secret service (e.g., GNOME Keyring, KWallet). If you're on a headless server or minimal desktop, install and start one:

```bash
# GNOME Keyring (most common)
sudo apt install gnome-keyring
```

### More help

Run `vibevault doctor` for automated diagnostics, or [open an issue](https://github.com/Mercury0226/vibevault/issues/new/choose) if your problem isn't listed here.

## Comparison with Alternatives

| Feature | VibeVault | dotenv files | 1Password CLI | Doppler |
|---|---|---|---|---|
| AI-tool native (MCP) | Yes | No | No | No |
| Local-only (no cloud) | Yes | Yes | No | No |
| Encrypted at rest | AES-256-GCM | Plaintext | Yes | Yes |
| Audit trail | Yes (HMAC) | No | Yes | Yes |
| Free & open source | MIT | Yes | Freemium | Freemium |
| Zero config setup | `vibevault add` | Manual | Manual | Manual |
| Per-project scoping | vibevault.toml | Per directory | Per vault | Per project |

VibeVault is purpose-built for the AI coding workflow: your AI assistant can query what keys a project needs, check what's missing, and set up the environment — all without ever seeing a secret value.

## Upgrading from VibeKey

If you previously used **VibeKey** (the original name of this project), here's what you need to know:

| What Changed | Details |
|---|---|
| CLI binary | The new command is `vibevault`. The old `vibekey` command still works but is **deprecated** and will be removed in a future release. |
| Config file | The new project config file is `vibevault.toml`. VibeVault still reads `vibekey.toml` if `vibevault.toml` is not found, so existing projects continue to work. |
| Vault directory | The vault directory (`~/.vibekey/`) and OS keyring entries auto-migrate to `~/.vibevault/` on first run of the new binary. No manual action needed. |
| MCP server key | JSON/YAML config entries are now keyed as `"vibevault"` instead of `"vibekey"`. Re-run `vibevault install <tool>` to update your AI tool configs. |
| Environment variable | `VIBEVAULT_MCP_TOKEN` replaces `VIBEKEY_MCP_TOKEN`. Existing tokens remain valid after re-install. |

**Recommended migration steps:**

1. Install the new `vibevault` binary (same install methods as before).
2. Run `vibevault status` — the vault and keyring auto-migrate.
3. Re-run `vibevault install <tool>` for each AI coding tool to update MCP configs.
4. Optionally rename `vibekey.toml` → `vibevault.toml` in your projects (not required).

## Documentation

| Document | Description |
|---|---|
| [Integration Guides](docs/integrations/) | Per-tool setup instructions |
| [Example: Next.js + Supabase + OpenAI](docs/examples/nextjs-supabase-openai.md) | End-to-end usage walkthrough |
| [Changelog](CHANGELOG.md) | Version history |
| [Security Policy](SECURITY.md) | Vulnerability reporting |
| [Contributing Guide](CONTRIBUTING.md) | Development setup and PR process |
| [Code of Conduct](CODE_OF_CONDUCT.md) | Community standards |

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) before submitting a PR.

Priority areas for contributions:

1. **Testing** — More test coverage, especially for MCP server and CLI commands
2. **Platform support** — Test and fix issues on macOS and Linux
3. **New AI tool support** — Add install support for new MCP-compatible tools
4. **Documentation** — Improve integration guides and examples

Check the [good first issues](https://github.com/Mercury0226/vibevault/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22) for beginner-friendly tasks.

## License

[MIT](LICENSE)

The VibeVault CLI is open-source under the MIT license and free for personal and commercial use.

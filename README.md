# VibeKey

**One vault, every AI coding tool.** Centralized API key management for the vibe coding era.

## The Problem

### Key Sprawl

Every time you start a new project, you copy-paste `.env` files, re-enter API keys, and hope you didn't miss one. With services like OpenAI, Supabase, Stripe, Resend, Vercel, and dozens more, the number of keys you juggle keeps growing.

### The "Explain It Again" Tax

When you use AI coding tools (Cursor, Claude Code, Continue, Cline, Windsurf, Zed...) for vibe coding, you have to tell the AI your keys every single time you start a new project. There's no shared memory across projects for credentials.

### Security vs. Convenience

Pasting keys into chat, committing `.env` files, or leaving secrets in terminal history are all real risks. AI agents can read files and run commands -- the blast radius of a leaked key is larger than ever.

### Fragmented Ecosystem

Every AI coding tool has its own configuration format and path. Even though MCP (Model Context Protocol) is becoming the universal standard, you still need to configure each tool separately.

## The Solution

VibeKey is a single binary that:

1. **Stores all your API keys once** in a local encrypted vault (SQLite + OS keyring).
2. **Organizes keys into profiles** (e.g., "openai", "supabase", "fullstack") with environment variable mappings.
3. **Links profiles to projects** via a committable `vibekey.toml` (no secrets inside).
4. **Exposes an MCP Server** so Cursor, Claude Code, Continue, Cline, Windsurf, and Zed can all query your keys without you saying a word.
5. **Never reveals plaintext by default** -- keys are injected into processes or materialized to files, never echoed to AI chat.

## Quick Start

```bash
# Install (single binary, no dependencies)
# macOS / Linux
curl -sSf https://raw.githubusercontent.com/Mercury0226/vibekey/main/install.sh | bash
# Windows (PowerShell)
irm https://raw.githubusercontent.com/Mercury0226/vibekey/main/install.ps1 | iex

# Initialize your vault (master key stored in OS keyring)
vibekey init

# Add some secrets
vibekey set openai.api_key
vibekey set supabase.url
vibekey set supabase.anon_key
vibekey set stripe.secret_key

# Create a profile with env var mappings
vibekey profile create fullstack
vibekey profile add fullstack openai.api_key    --env OPENAI_API_KEY
vibekey profile add fullstack supabase.url      --env SUPABASE_URL
vibekey profile add fullstack supabase.anon_key --env SUPABASE_ANON_KEY
vibekey profile add fullstack stripe.secret_key --env STRIPE_SECRET_KEY

# Install MCP server into your AI coding tools (one time)
vibekey install cursor
vibekey install claude-code
vibekey install continue
vibekey install cline
vibekey install windsurf
vibekey install zed

# In any new project, just link profiles
cd my-new-project
vibekey link --profiles fullstack

# Run with secrets injected (never touches disk)
vibekey run -- npm run dev

# Or materialize to .env.local (auto-adds to .gitignore)
vibekey materialize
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
│  vibekey MCP Server                                      │
│                                                          │
│  Tools:                                                  │
│    profiles.list    → names + env vars (no values)       │
│    project.inspect  → what this project needs            │
│    env.materialize  → write .env.local (redacted reply)  │
│    env.inject       → suggest vibekey run command        │
│    audit.tail       → recent usage log                   │
│                                                          │
│  ⛔ secret.reveal   → only after vibekey unlock          │
└──────────────────────┬───────────────────────────────────┘
                       │
                       ▼
┌──────────────────────────────────────────────────────────┐
│  Local Encrypted Vault (SQLite + AES-256-GCM)            │
│  Master key → OS Keyring (Windows Credential Manager,    │
│               macOS Keychain, Linux secret-service)       │
└──────────────────────────────────────────────────────────┘
```

## Comparison with Alternatives

| Feature | VibeKey | Infisical | dotenvx | System Env Vars |
|---|---|---|---|---|
| AI tool integration (MCP) | Native | Via separate MCP server | None | Manual |
| Setup time | 2 min | 30 min | 5 min | 5 min |
| Server required | No | Yes (Docker) | No | No |
| Encrypted storage | Yes (AES-256-GCM) | Yes | Yes | No (plaintext) |
| Profile / reusable sets | Yes | Via projects | No | No |
| Multi-tool install cmd | Yes | No | No | No |
| Default no-reveal policy | Yes | No | No | No |
| Single binary | Yes | No (Docker) | Yes (Node) | N/A |
| Team sync (future) | Planned | Yes | Via git | No |

## Supported AI Coding Tools

| Tool | MCP Support | Install Command |
|---|---|---|
| Cursor | ✅ | `vibekey install cursor` |
| Claude Code | ✅ | `vibekey install claude-code` |
| Continue | ✅ | `vibekey install continue` |
| Cline | ✅ | `vibekey install cline` |
| Windsurf | ✅ | `vibekey install windsurf` |
| Zed | ✅ | `vibekey install zed` |

For tools without MCP support, use `vibekey run` or `vibekey materialize` as universal fallbacks.

## CLI Reference

| Command | Description |
|---|---|
| `vibekey init` | Initialize local vault (generates master key in OS keyring) |
| `vibekey set <name>` | Store a secret (interactive, no echo) |
| `vibekey get <name>` | Print redacted metadata (not the value) |
| `vibekey list` | List all secrets with metadata |
| `vibekey remove <name>` | Delete a secret |
| `vibekey profile create <name>` | Create a named profile |
| `vibekey profile add <profile> <secret> --env VAR` | Add secret to profile with env mapping |
| `vibekey profile list` | List all profiles |
| `vibekey profile show <name>` | Show profile details (env mappings, no values) |
| `vibekey link --profiles p1,p2` | Link profiles to current project |
| `vibekey run -- <cmd>` | Run command with secrets injected as env vars (requires unlock) |
| `vibekey materialize [--dotenv .env.local]` | Write secrets to file (auto-ignore + restrictive permissions; requires unlock) |
| `vibekey unlock [--ttl 1h]` | Enable sensitive ops (run/materialize/MCP) for a limited time |
| `vibekey install <client>` | Configure MCP server in an AI coding tool |
| `vibekey policy allow|deny|list` | Manage MCP client/project policy rules |
| `vibekey audit [--tail 20]` | View recent secret access log |
| `vibekey audit verify` | Verify audit log integrity (HMAC chain) |
| `vibekey mcp-server` | Start MCP server (called by AI tools, not you) |

## Security

- **Encryption**: AES-256-GCM with master key stored in OS keyring.
- **No plaintext by default**: MCP tools never return secret values. `vibekey run` injects into child process env only.
- **Unlock with TTL**: `vibekey unlock --ttl 1h` gates run/materialize/MCP sensitive tools.
- **Minimum exposure**: Each project only sees the secrets declared in its `vibekey.toml`.
- **Per-client MCP auth + policy**: MCP clients get unique tokens (stored as hashes) and need explicit per-project approval for sensitive tools.
- **Audit trail**: Every inject/materialize is logged with timestamp, client, project, and variable names (never values); integrity can be verified.
- **Git + AI safety**: `vibekey materialize` updates `.gitignore`, AI ignore files, and sets restrictive file permissions.

## Project Configuration (`vibekey.toml`)

This file lives in your project root and is safe to commit (no secrets):

```toml
[vibekey]
profiles = ["fullstack"]

# Optional: override env var names for this project
[env_overrides]
"openai.api_key" = "NEXT_PUBLIC_OPENAI_KEY"

# Optional: add project-specific secrets not in any profile
[extra_secrets]
"twilio.auth_token" = "TWILIO_AUTH_TOKEN"
```

## Roadmap

- **MVP**: Local vault, profiles, project linking, MCP server, multi-tool install
- **v1**: Fine-grained policies, secret rotation hooks, optional tray UI
- **v2**: Optional team server (RBAC, audit, sync, E2EE)

## License

MIT

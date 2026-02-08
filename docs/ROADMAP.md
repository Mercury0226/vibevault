# VibeKey Roadmap

## MVP (v0.1) -- Local Single-User

**Goal**: A single binary that stores API keys locally, organizes them into profiles, and serves them to AI coding tools via MCP.

### Core Features

- [x] Encrypted vault (SQLite + AES-256-GCM)
- [x] Master key in OS keyring (Windows/macOS/Linux)
- [x] Secret CRUD (`set`, `get`, `list`, `remove`)
- [x] Profiles with env var mappings
- [x] Project linking (`vibekey.toml`)
- [x] `vibekey run` (env injection without disk writes)
- [x] `vibekey materialize` (write .env.local + auto-gitignore)
- [x] MCP Server (stdio transport)
  - [x] `profiles_list` - list profiles and mappings
  - [x] `project_inspect` - inspect project requirements
  - [x] `env_materialize` - write .env file (redacted response)
  - [x] `env_inject` - return run command
  - [x] `audit_tail` - view access log
  - [x] `secrets_list` - list secret metadata
- [x] `vibekey install` for 6 AI coding tools:
  - [x] Cursor
  - [x] Claude Code
  - [x] Continue
  - [x] Cline
  - [x] Windsurf
  - [x] Zed
- [x] Unlock/lock sessions with TTL
- [x] Audit logging (action, client, project, variables, timestamp)
- [x] Default no-reveal policy (MCP never returns secret values)
- [x] Tests for vault, crypto, and project config
- [x] Security documentation

### Not in MVP

- Per-client MCP authentication
- Secret rotation
- GUI / tray UI
- Team sync
- Import from other tools (1Password, Infisical, etc.)

---

## v1 -- Enhanced Policies & DX

**Goal**: Fine-grained access control, rotation, and better developer experience.

### Planned Features

- [ ] **Policy engine**: Per-client and per-project allowlists
  - Define which MCP clients can access which profiles
  - Rate limiting on secret access
- [ ] **Secret rotation hooks**
  - Auto-rotate for common providers (OpenAI, Supabase, Stripe, AWS)
  - Webhook / script support for custom rotation
- [ ] **Import / export**
  - Import from .env files (`vibekey import .env`)
  - Import from 1Password CLI (`vibekey import --from 1password`)
  - Import from Infisical CLI
  - Export profiles as encrypted bundles
- [ ] **Local tray UI** (optional)
  - System tray icon showing unlock status
  - Quick access to audit log
  - Notifications for expiring keys
- [ ] **`vibekey doctor`**: Diagnose common issues
  - Check vault health
  - Verify MCP installations
  - Test connectivity to AI clients
- [ ] **Shell completion**: bash, zsh, fish, PowerShell
- [ ] **`vibekey diff`**: Compare what a project needs vs. what's available
- [ ] **Secrets tagging and search**: `vibekey list --tag service:openai`

---

## v2 -- Team Server (Optional)

**Goal**: Multi-user secret sharing with RBAC, audit, and sync. The local vault remains the default; the server is opt-in.

### Planned Features

- [ ] **`vibekeyd` server** (HTTP + OIDC)
  - Self-hostable via Docker
  - REST API for secret management
  - OIDC / OAuth2 authentication
- [ ] **RBAC**: Role-based access control
  - Admin, Manager, Developer roles
  - Per-profile and per-environment permissions
  - Invite / revoke team members
- [ ] **Environments**: dev, staging, production
  - Environment-scoped secrets
  - Promotion workflow (dev -> staging -> prod)
- [ ] **E2EE sync**: End-to-end encrypted sync between devices
  - Client-side encryption (server never sees plaintext)
  - Conflict resolution strategy
- [ ] **Central audit dashboard**
  - Who accessed what, when, from where
  - Alerting for suspicious patterns
  - Exportable audit reports
- [ ] **Web UI** for the team server
  - Secret management
  - Profile administration
  - Team management
  - Audit log viewer

---

## Future Ideas (Not Committed)

These are ideas we're considering but haven't committed to:

- **LLM Gateway mode**: Proxy LLM API calls through VibeKey to centralize key management for AI API calls specifically (similar to LiteLLM but integrated with the vault)
- **Browser extension**: Auto-fill API keys on service dashboards
- **CI/CD integration**: GitHub Actions, GitLab CI, etc.
- **Secret scanning**: Pre-commit hooks to prevent accidental commits
- **Terraform / Pulumi provider**: Infrastructure-as-code secret injection
- **VS Code / JetBrains extension**: IDE-native secret management panel
- **Mobile companion app**: Approve high-sensitivity operations from phone
- **Hardware key support**: YubiKey / FIDO2 for master key protection

---

## Contributing

We welcome contributions! Priority areas:

1. **Testing**: More test coverage, especially for MCP server and install logic
2. **Platform support**: Test and fix issues on macOS and Linux
3. **Documentation**: Improve integration guides with screenshots/videos
4. **New AI tool support**: Add install support for new MCP-compatible tools
5. **Import/export**: Help users migrate from other secret managers

See [CONTRIBUTING.md](../CONTRIBUTING.md) for guidelines.

# Security Design

This document describes VibeKey's security model, threat boundaries, and design decisions.

## Threat Model

### Assets to Protect

1. **Secret values** (API keys, tokens, credentials)
2. **Master key** (encrypts/decrypts the vault)
3. **Audit trail** (integrity of access logs)

### Trust Boundaries

```
┌─────────────────────────────────────────────────────────┐
│  TRUSTED                                                │
│                                                         │
│  OS Keyring (hardware-backed on macOS/Windows)          │
│  VibeKey process memory (during execution only)         │
│  Encrypted vault file (AES-256-GCM at rest)             │
│                                                         │
├─────────────────────────────────────────────────────────┤
│  SEMI-TRUSTED                                           │
│                                                         │
│  .env.local files (plaintext on disk, gitignored)       │
│  Child process env vars (visible to process tree)       │
│  MCP transport (stdio between vibekey and AI client)    │
│                                                         │
├─────────────────────────────────────────────────────────┤
│  UNTRUSTED                                              │
│                                                         │
│  AI model responses (may attempt to exfiltrate)         │
│  Git repositories (may accidentally commit secrets)     │
│  Network (API keys should never transit unencrypted)    │
│  Terminal history / logs                                │
└─────────────────────────────────────────────────────────┘
```

## Defense in Depth

### 1. Encryption at Rest

- **Algorithm**: AES-256-GCM (authenticated encryption)
- **Key derivation**: SHA-256 of the master key (stored in OS keyring)
- **Nonce**: 12-byte random per encryption (prepended to ciphertext)
- **Storage**: SQLite database at `~/.vibekey/vault.db`
- **Permissions**: Vault directory created with mode 0700 (owner-only)

### 2. Master Key Protection

- **Storage**: OS keyring (Windows Credential Manager, macOS Keychain, Linux secret-service/kwallet)
- **Never on disk**: The master key is never written to a file
- **Never in env**: The master key is never exposed as an environment variable
- **Process lifetime**: Key is loaded into memory only during command execution

### 3. Default No-Reveal Policy

The core security invariant: **MCP tools never return secret values in their responses.**

| Operation | Returns Value? | Where Value Goes |
|---|---|---|
| `profiles_list` | No | N/A |
| `project_inspect` | No | N/A |
| `secrets_list` | No | N/A |
| `env_materialize` | No (redacted preview) | Written to file on disk |
| `env_inject` | No | Returns command string only |
| `audit_tail` | No | N/A |
| `vibekey run` | No | Injected into child process env |
| `vibekey materialize` | No (names only in stdout) | Written to file on disk |
| `vibekey get` | No | Shows metadata only |
| `vibekey set` | No | Reads interactively (no echo) |

**Why this matters**: AI coding tools relay MCP tool responses through the language model. If a secret value appears in the MCP response, it enters the model's context window, conversation logs, and potentially telemetry. By never returning values via MCP, we prevent this entire class of exfiltration.

### 4. Unlock / Sensitive Session

For cases where explicit value access is needed (e.g., debugging):

- `vibekey unlock --ttl 1h` creates a time-limited session
- Session stored in the vault DB with an expiry timestamp
- Expired sessions are automatically cleaned up on every check
- `vibekey lock` revokes all sessions immediately
- Sensitive operations require unlock: `run`, `materialize`, `env_materialize`, `env_inject`
- The `secret.reveal` MCP tool (future) also checks for an active session

### 5. MCP Client Auth + Policy

- Each MCP client gets a unique token (stored as a hash in the vault)
- MCP processes must present a valid token to enable sensitive tools
- Policy rules are per-client × per-project × operation (default deny for sensitive operations)

### 6. Minimum Exposure (Project Scoping)

- Each project's `vibekey.toml` declares exactly which profiles it uses
- `vibekey run` and `vibekey materialize` only inject the declared subset
- MCP tools respect project scope: `project_inspect` and `env_materialize` only operate on declared profiles
- Extra secrets can be added per-project but must be explicitly declared

### 7. Audit Trail

Every secret access is logged:

```
ID  ACTION       CLIENT  PROJECT                  TIMESTAMP
1   materialize  cli     /home/user/my-project    2025-01-15 10:30:00
2   inject       cli     /home/user/my-project    2025-01-15 10:35:00
3   materialize  mcp     /home/user/other-proj    2025-01-15 11:00:00
```

**Logged fields**: action, client (cli/mcp), project path, variable names, timestamp
**Never logged**: secret values
**Integrity**: audit log entries are chained with HMAC (verify with `vibekey audit verify`)

### 8. Git + AI Safety

- `vibekey materialize` automatically updates `.gitignore` and AI ignore files
- Materialized files use restrictive permissions (0600 on Unix; best-effort ACL on Windows)
- `vibekey.toml` is designed to be committed (contains no secrets)
- The vault directory (`~/.vibekey/`) is outside any project repo

### 9. Input Validation

- Secret names must follow dot notation (`service.key_name`)
- Profile names are validated for allowed characters
- File paths are resolved to absolute paths to prevent traversal
- TOML parsing uses a well-tested library (BurntSushi/toml)

## Known Limitations (MVP)

1. **Child process env visibility**: Secrets injected via `vibekey run` are visible to the entire process tree. This is inherent to env var injection.

2. **Materialized files are plaintext**: `.env.local` files contain plaintext values. Mitigation: ignore files + restrictive permissions + audit logging.

3. **No secret rotation**: MVP does not auto-rotate secrets. Planned for v1.

4. **No network encryption**: MVP is local-only. Team sync (v2) will require TLS + E2EE.

## Security Checklist for Contributors

- [ ] Never log, print, or return secret values in MCP responses
- [ ] Always use `vault.ReadSecretFromTerminal` for interactive input (no echo)
- [ ] Always call `EnsureIgnoreFiles` when writing files with secrets
- [ ] Always set restrictive file permissions for secret files
- [ ] Always call `LogAudit` when accessing secret values
- [ ] Test that `vibekey get` shows "***" not the actual value
- [ ] Test that MCP tool responses contain no secret values

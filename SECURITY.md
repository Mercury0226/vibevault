# Security Policy

## Reporting a Vulnerability

We take the security of VibeVault seriously. If you discover a security vulnerability, please report it responsibly.

### Preferred: GitHub Security Advisory (recommended)

Open a **private** GitHub Security Advisory:

- <https://github.com/Mercury0226/vibevault/security/advisories/new>

### Alternative: Email

If you cannot use GitHub Security Advisories, send an email to **mercuryy0226@163.com** (or open an issue with **no sensitive details** and request a private channel).

### What to Include

- A description of the vulnerability
- Steps to reproduce (if applicable)
- Affected version(s)
- Any potential impact assessment

### What to Expect

| Step | Timeline |
|---|---|
| Acknowledgment of your report | Within **48 hours** |
| Initial assessment and severity triage | Within **5 business days** |
| Fix development and testing | Depends on severity |
| Security advisory and patched release | Coordinated with reporter |

We will keep you informed throughout the process and credit you in the advisory (unless you prefer to remain anonymous).

## Scope

This policy covers:

- The `vibevault` CLI binary
- The local encrypted vault (`~/.vibevault/`)
- The MCP server (`vibevault mcp-server`) and client installation helpers
- The CI/CD GitHub Action (`action.yml`)
- Installation scripts (`install.sh`, `install.ps1`)

## Security Design

- **Encryption**: Secret values are encrypted with AES-256-GCM using HKDF-SHA256 key derivation. The master key is stored in the OS keyring (Windows Credential Manager, macOS Keychain, Linux secret-service) and is **never written to disk**.
- **No plaintext exposure**: MCP tools **never return** secret values in responses. AI models only see metadata (names, env var mappings).
- **Time-limited access**: Sensitive operations are gated by unlock sessions with configurable TTL (`vibevault unlock --ttl`).
- **Audit logging**: Every secret access is logged with timestamp, client ID, project, and variable names (never values). Logs are HMAC-chained for tamper detection.
- **File permissions**: Vault directory is created with mode `0700`; materialized files are set to `0600`.

## Supported Versions

| Version | Supported |
|---|---|
| Latest release | Yes |
| `main` branch | Yes (development) |
| Older releases | Best effort |

Security fixes are backported to the latest release. Critical vulnerabilities may receive out-of-band patches.

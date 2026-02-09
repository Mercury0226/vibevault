# Claude Code Integration

## Automatic Setup

```bash
vibevault install claude-code
# Restart Claude Code to activate
```

This writes the MCP configuration to `~/.claude/mcp.json` (global, all projects).

## What Gets Written

```json
{
  "mcpServers": {
    "vibevault": {
      "command": "/path/to/vibevault",
      "args": ["mcp-server", "--client", "claude-code", "--token-env", "VIBEVAULT_MCP_TOKEN"],
      "env": {
        "VIBEVAULT_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

> Note: `vibevault install claude-code` generates a per-client token. Do not remove the `--client`/`--token-env` args or the `env` entry.

## Token Management

- Install/repair config (safe to re-run): `vibevault install claude-code`
- Rotate token (replaces the old token): `vibevault install claude-code --rotate-token`
- Preview token/config: `vibevault install claude-code --dry-run`
- Disable: remove the `vibevault` entry from `mcp.json`

## Manual Setup

Create or edit `~/.claude/mcp.json`:

```json
{
  "mcpServers": {
    "vibevault": {
      "command": "/path/to/vibevault",
      "args": ["mcp-server", "--client", "claude-code", "--token-env", "VIBEVAULT_MCP_TOKEN"],
      "env": {
        "VIBEVAULT_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

Replace `/path/to/vibevault` with the actual binary path (run `which vibevault` or `where vibevault`).

If you are doing a **first-time manual setup**, run:

```bash
vibevault install claude-code --dry-run --activate-token
```

Then copy the generated config into `mcp.json`. If you're already installed, `vibevault install claude-code --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.claude\mcp.json` |
| macOS | `~/.claude/mcp.json` |
| Linux | `~/.claude/mcp.json` |

## Claude Code + CLAUDE.md

For best results, add a hint to your global `~/.claude/CLAUDE.md`:

```markdown
## Secrets Management

This machine uses VibeVault for API key management. When a project has a
`vibevault.toml`, use the VibeVault MCP tools to inspect and materialize secrets
instead of asking the user for API keys.
```

## Available MCP Tools

| Tool | What It Does |
|---|---|
| `profiles_list` | List your profiles and env var mappings |
| `project_inspect` | See what the current project needs |
| `env_materialize` | Write .env.local for the project |
| `env_inject` | Get the `vibevault run` command |
| `env_diff` | Compare project needs vs vault contents (missing/matched/extra) |
| `vault_status` | Check vault unlock status and counts |
| `setup_guide` | Get next-step setup commands based on current state |
| `doctor` | Run diagnostics and return fix suggestions |
| `audit_tail` | Check recent secret access log |
| `secrets_list` | List stored secret names |

VibeVault also exposes MCP **resources** and **prompts** (for example, `setup-project` and `diagnose-issues`).

## Usage Example

In Claude Code, just say:

> "This project needs OpenAI and Supabase. Set up the environment."

Claude will use VibeVault MCP tools to inspect available profiles and write the .env.local file.

## Troubleshooting

- **MCP server not listed**: Restart Claude Code after install
- **"Vault not found"**: Run `vibevault add <name>` (recommended) or `vibevault init` to create your vault
- **Project not linked**: Run `vibevault link --profiles <names>` in the project directory

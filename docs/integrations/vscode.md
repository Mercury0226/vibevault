# VS Code (Copilot Chat) Integration

VS Code supports MCP servers in **Copilot Chat (Agent mode)**. VibeVault can be installed as a local `stdio` MCP server.

## Automatic Setup

```bash
vibevault install copilot
# Restart VS Code to activate
```

This writes the MCP configuration to VS Code's user `mcp.json`.

## What Gets Written

```json
{
  "servers": {
    "vibevault": {
      "type": "stdio",
      "command": "/path/to/vibevault",
      "args": ["mcp-server", "--client", "copilot", "--token-env", "VIBEVAULT_MCP_TOKEN"],
      "env": {
        "VIBEVAULT_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

> Note: `vibevault install copilot` generates a per-client token. Do not remove the `--client`/`--token-env` args or the `env` entry.

## Token Management

- Install/repair config (safe to re-run): `vibevault install copilot`
- Rotate token (replaces the old token): `vibevault install copilot --rotate-token`
- Preview token/config: `vibevault install copilot --dry-run`
- Disable: remove the `vibevault` entry from `mcp.json`

## Manual Setup

If you prefer to configure manually:

1. In VS Code, run **MCP: Open User Configuration** (or **MCP: Open Workspace Folder Configuration**).
2. Add the `vibevault` server entry shown above.
3. Restart VS Code (or restart MCP servers) and open Copilot Chat in **Agent** mode.

If you are doing a **first-time manual setup**, run:

```bash
vibevault install copilot --dry-run --activate-token
```

Then copy the generated config into `mcp.json`. If you're already installed, `vibevault install copilot --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%APPDATA%\\Code\\User\\mcp.json` |
| macOS | `~/Library/Application Support/Code/User/mcp.json` |
| Linux | `~/.config/Code/User/mcp.json` |

> Tip: If you're using VS Code Insiders, portable mode, or custom profiles, the location can differ. Use **MCP: Open User Configuration** to find the active file.

## Available MCP Tools in Copilot Chat

Once installed, Copilot can use these VibeVault MCP tools:

| Tool | What It Does |
|---|---|
| `profiles_list` | List your profiles and env var mappings |
| `project_inspect` | See what the current project needs |
| `env_materialize` | Write `.env.local` for the project (requires unlock + policy) |
| `env_inject` | Get the `vibevault run` command (requires unlock + policy) |
| `env_diff` | Show missing/matched/extra secrets for the project |
| `vault_status` | Check unlock status + counts |
| `audit_tail` | Check recent secret access log |
| `secrets_list` | List stored secret names |

VibeVault also exposes MCP **resources** and **prompts** (for example, `/mcp.vibevault.setup-project`).

## Troubleshooting

- **Tools not showing**: ensure the MCP server is running (Command Palette → **MCP: List Servers**) and restart VS Code if needed.
- **Sensitive tools disabled**: token missing/invalid, vault locked, or policy not allowed for this project.
  - Token: rerun `vibevault install copilot`
  - Unlock: `vibevault unlock --ttl 1h`
  - Policy: `vibevault policy allow copilot --project <path> --op env_materialize,env_inject`


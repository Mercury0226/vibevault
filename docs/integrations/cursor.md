# Cursor Integration

## Automatic Setup

```bash
vibevault install cursor
# Restart Cursor to activate
```

This writes the MCP configuration to `~/.cursor/mcp.json` (global, all projects).

## What Gets Written

```json
{
  "mcpServers": {
    "vibevault": {
      "command": "/path/to/vibevault",
      "args": ["mcp-server", "--client", "cursor", "--token-env", "VIBEVAULT_MCP_TOKEN"],
      "env": {
        "VIBEVAULT_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

> Note: `vibevault install cursor` generates a per-client token. Do not remove the `--client`/`--token-env` args or the `env` entry.

## Token Management

- Install/repair config (safe to re-run): `vibevault install cursor`
- Rotate token (replaces the old token): `vibevault install cursor --rotate-token`
- Preview token/config: `vibevault install cursor --dry-run`
- Disable: remove the `vibevault` entry from `mcp.json`

## Manual Setup

If you prefer to configure manually:

1. Open Cursor Settings (Ctrl+Shift+J)
2. Navigate to **MCP** section
3. Click **Add new global MCP server**
4. Enter the configuration above (replace `/path/to/vibevault` with the actual binary path).

If you are doing a **first-time manual setup**, run:

```bash
vibevault install cursor --dry-run --activate-token
```

Then copy the generated config into Cursor. If you're already installed, `vibevault install cursor --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.cursor\mcp.json` |
| macOS | `~/.cursor/mcp.json` |
| Linux | `~/.cursor/mcp.json` |

## Available MCP Tools in Cursor

Once installed, the AI in Cursor can use these tools:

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

After installing, just tell Cursor:

> "Set up the .env for this project"

The AI will call `project_inspect` to see what's needed, then `env_materialize` to write the file. No secrets appear in the chat.

## Project-Level Config

For project-specific MCP config (instead of global), create `.cursor/mcp.json` in the project root with the same format.

## Troubleshooting

- **MCP server not appearing**: Restart Cursor after running `vibevault install cursor`
- **Vault not found**: Run `vibevault add <name>` (recommended) or `vibevault init` to create your vault
- **Permission error**: Ensure vibevault binary is executable

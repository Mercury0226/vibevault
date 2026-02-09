# Cline Integration

## Automatic Setup

```bash
vibekey install cline
# Restart VS Code to activate
```

This writes the MCP configuration to Cline's settings directory.

## What Gets Written

```json
{
  "mcpServers": {
    "vibekey": {
      "command": "/path/to/vibekey",
      "args": ["mcp-server", "--client", "cline", "--token-env", "VIBEKEY_MCP_TOKEN"],
      "env": {
        "VIBEKEY_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

> Note: `vibekey install cline` generates a per-client token. Do not remove the `--client`/`--token-env` args or the `env` entry.

## Token Management

- Install/repair config (safe to re-run): `vibekey install cline`
- Rotate token (replaces the old token): `vibekey install cline --rotate-token`
- Preview token/config: `vibekey install cline --dry-run`
- Disable: remove the `vibekey` entry from the Cline MCP settings file

## Manual Setup

1. Open VS Code
2. Open Cline panel
3. Click the **MCP Servers** icon (server icon in the toolbar)
4. Click **Configure MCP Servers**
5. Add the vibekey server configuration

Or edit the config file directly:

```json
{
  "mcpServers": {
    "vibekey": {
      "command": "/path/to/vibekey",
      "args": ["mcp-server", "--client", "cline", "--token-env", "VIBEKEY_MCP_TOKEN"],
      "env": {
        "VIBEKEY_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

Replace `/path/to/vibekey` with the actual binary path.

If you are doing a **first-time manual setup**, run:

```bash
vibekey install cline --dry-run --activate-token
```

Then copy the generated config into Cline's MCP settings file. If you're already installed, `vibekey install cline --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%APPDATA%\Code\User\globalStorage\saoudrizwan.claude-dev\settings\cline_mcp_settings.json` |
| macOS | `~/Library/Application Support/Code/User/globalStorage/saoudrizwan.claude-dev/settings/cline_mcp_settings.json` |
| Linux | `~/.config/Code/User/globalStorage/saoudrizwan.claude-dev/settings/cline_mcp_settings.json` |

## Usage in Cline

Once configured, Cline can automatically use VibeKey tools when working with projects that have a `vibekey.toml`. Tell Cline:

> "Check what secrets this project needs and set up the .env"

Available VibeKey MCP tools include:

- `profiles_list`
- `project_inspect`
- `env_materialize`
- `env_inject`
- `env_diff`
- `vault_status`
- `setup_guide`
- `doctor`
- `audit_tail`
- `secrets_list`

## Troubleshooting

- **MCP server not found in Cline**: Restart VS Code
- **Config path differs**: If using VS Code Insiders, the path uses `Code - Insiders` instead of `Code`

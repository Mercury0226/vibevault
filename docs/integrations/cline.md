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

## Manual Setup

1. Open VS Code
2. Open Cline panel
3. Click the **MCP Servers** icon (server icon in the toolbar)
4. Click **Configure MCP Servers**
5. Add the vibekey server configuration

Or edit the config file directly:

## Config File Location

| OS | Path |
|---|---|
| Windows | `%APPDATA%\Code\User\globalStorage\saoudrizwan.claude-dev\settings\cline_mcp_settings.json` |
| macOS | `~/Library/Application Support/Code/User/globalStorage/saoudrizwan.claude-dev/settings/cline_mcp_settings.json` |
| Linux | `~/.config/Code/User/globalStorage/saoudrizwan.claude-dev/settings/cline_mcp_settings.json` |

## Usage in Cline

Once configured, Cline can automatically use VibeKey tools when working with projects that have a `vibekey.toml`. Tell Cline:

> "Check what secrets this project needs and set up the .env"

## Troubleshooting

- **MCP server not found in Cline**: Restart VS Code
- **Config path differs**: If using VS Code Insiders, the path uses `Code - Insiders` instead of `Code`

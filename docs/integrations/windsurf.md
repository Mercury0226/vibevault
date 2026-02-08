# Windsurf Integration

## Automatic Setup

```bash
vibekey install windsurf
# Restart Windsurf to activate
```

This writes the MCP configuration to Windsurf's config file.

## What Gets Written

```json
{
  "mcpServers": {
    "vibekey": {
      "command": "/path/to/vibekey",
      "args": ["mcp-server", "--client", "windsurf", "--token-env", "VIBEKEY_MCP_TOKEN"],
      "env": {
        "VIBEKEY_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

> Note: `vibekey install windsurf` generates a per-client token. Do not remove the `--client`/`--token-env` args or the `env` entry.

## Manual Setup

1. Open Windsurf
2. Go to **Settings** > **Cascade**
3. Click **View raw config**
4. Add the vibekey server entry

Or edit the file directly:

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.codeium\windsurf\mcp_config.json` |
| macOS | `~/.codeium/windsurf/mcp_config.json` |
| Linux | `~/.codeium/windsurf/mcp_config.json` |

## Usage in Windsurf

After installing, VibeKey tools appear in the Cascade chat via the hammer (tools) icon. Tell Windsurf:

> "Use vibekey to set up the environment for this project"

## Troubleshooting

- **Tools not in Cascade**: Restart Windsurf after configuration
- **Config not found**: Ensure Windsurf is installed and has been run at least once

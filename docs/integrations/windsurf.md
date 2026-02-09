# Windsurf Integration

## Automatic Setup

```bash
vibevault install windsurf
# Restart Windsurf to activate
```

This writes the MCP configuration to Windsurf's config file.

## What Gets Written

```json
{
  "mcpServers": {
    "vibevault": {
      "command": "/path/to/vibevault",
      "args": ["mcp-server", "--client", "windsurf", "--token-env", "VIBEVAULT_MCP_TOKEN"],
      "env": {
        "VIBEVAULT_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

> Note: `vibevault install windsurf` generates a per-client token. Do not remove the `--client`/`--token-env` args or the `env` entry.

## Token Management

- Install/repair config (safe to re-run): `vibevault install windsurf`
- Rotate token (replaces the old token): `vibevault install windsurf --rotate-token`
- Preview token/config: `vibevault install windsurf --dry-run`
- Disable: remove the `vibevault` entry from `mcp_config.json`

## Manual Setup

1. Open Windsurf
2. Go to **Settings** > **Cascade**
3. Click **View raw config**
4. Add the vibevault server entry

Or edit the file directly:

```json
{
  "mcpServers": {
    "vibevault": {
      "command": "/path/to/vibevault",
      "args": ["mcp-server", "--client", "windsurf", "--token-env", "VIBEVAULT_MCP_TOKEN"],
      "env": {
        "VIBEVAULT_MCP_TOKEN": "<generated-token>"
      }
    }
  }
}
```

Replace `/path/to/vibevault` with the actual binary path.

If you are doing a **first-time manual setup**, run:

```bash
vibevault install windsurf --dry-run --activate-token
```

Then copy the generated config into `mcp_config.json`. If you're already installed, `vibevault install windsurf --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.codeium\windsurf\mcp_config.json` |
| macOS | `~/.codeium/windsurf/mcp_config.json` |
| Linux | `~/.codeium/windsurf/mcp_config.json` |

## Usage in Windsurf

After installing, VibeVault tools appear in the Cascade chat via the hammer (tools) icon. Tell Windsurf:

> "Use vibevault to set up the environment for this project"

Available VibeVault MCP tools include:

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

- **Tools not in Cascade**: Restart Windsurf after configuration
- **Config not found**: Ensure Windsurf is installed and has been run at least once

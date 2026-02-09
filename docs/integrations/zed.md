# Zed Integration

## Automatic Setup

```bash
vibevault install zed
# Restart Zed to activate
```

This adds the MCP server to Zed's `settings.json` under `context_servers`.

## What Gets Written

```json
{
  "context_servers": {
    "vibevault": {
      "command": {
        "path": "/path/to/vibevault",
        "args": ["mcp-server", "--client", "zed", "--token", "<generated-token>"]
      },
      "settings": {}
    }
  }
}
```

> Note: `vibevault install zed` generates a per-client token. Do not remove the `--client`/`--token` args.

Note: Zed uses a different format (`context_servers` with nested `command.path`) compared to other tools.

## Token Management

- Install/repair config (safe to re-run): `vibevault install zed`
- Rotate token (replaces the old token): `vibevault install zed --rotate-token`
- Preview token/config: `vibevault install zed --dry-run`
- Disable: remove the `vibevault` entry from `settings.json`

## Manual Setup

1. Open Zed
2. Open **Settings** (`Cmd+,` or `Ctrl+,`)
3. Add the `context_servers` entry above

Or edit the settings file directly.

If you are doing a **first-time manual setup**, run:

```bash
vibevault install zed --dry-run --activate-token
```

Then copy the generated config into `settings.json`. If you're already installed, `vibevault install zed --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| macOS | `~/.config/zed/settings.json` |
| Linux | `~/.config/zed/settings.json` |

Note: Zed does not currently have a stable Windows release.

## Usage in Zed

After installing, VibeVault tools are available in Zed's Agent Panel. The tools follow the same interface as other clients.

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

## Alternative: Zed Extension

If/when VibeVault publishes a Zed extension, you can install it via:

```
Zed > Extensions > Search "vibevault"
```

The extension approach auto-configures the MCP server without manual setup.

## Troubleshooting

- **Tools not appearing**: Open the Agent Panel and check that vibevault is listed under context servers
- **Settings conflict**: Ensure the JSON is valid (no trailing commas)

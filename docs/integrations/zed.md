# Zed Integration

## Automatic Setup

```bash
vibekey install zed
# Restart Zed to activate
```

This adds the MCP server to Zed's `settings.json` under `context_servers`.

## What Gets Written

```json
{
  "context_servers": {
    "vibekey": {
      "command": {
        "path": "/path/to/vibekey",
        "args": ["mcp-server", "--client", "zed", "--token", "<generated-token>"]
      },
      "settings": {}
    }
  }
}
```

> Note: `vibekey install zed` generates a per-client token. Do not remove the `--client`/`--token` args.

Note: Zed uses a different format (`context_servers` with nested `command.path`) compared to other tools.

## Manual Setup

1. Open Zed
2. Open **Settings** (`Cmd+,` or `Ctrl+,`)
3. Add the `context_servers` entry above

Or edit the settings file directly.

## Config File Location

| OS | Path |
|---|---|
| macOS | `~/.config/zed/settings.json` |
| Linux | `~/.config/zed/settings.json` |

Note: Zed does not currently have a stable Windows release.

## Usage in Zed

After installing, VibeKey tools are available in Zed's Agent Panel. The tools follow the same interface as other clients.

## Alternative: Zed Extension

If/when VibeKey publishes a Zed extension, you can install it via:

```
Zed > Extensions > Search "vibekey"
```

The extension approach auto-configures the MCP server without manual setup.

## Troubleshooting

- **Tools not appearing**: Open the Agent Panel and check that vibekey is listed under context servers
- **Settings conflict**: Ensure the JSON is valid (no trailing commas)

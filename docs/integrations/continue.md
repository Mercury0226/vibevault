# Continue Integration

## Automatic Setup

```bash
vibekey install continue
# Restart VS Code / Continue to activate
```

This appends the MCP server configuration to `~/.continue/config.yaml`.

## What Gets Written

```yaml
# --- VibeKey MCP Server (added by vibekey install) ---
mcpServers:
  - name: vibekey
    command: "/path/to/vibekey"
    args:
      - mcp-server
      - --client
      - continue
      - --token-env
      - VIBEKEY_MCP_TOKEN
    env:
      VIBEKEY_MCP_TOKEN: "<generated-token>"
```

## Manual Setup

Edit `~/.continue/config.yaml` and add under `mcpServers`:

```yaml
mcpServers:
  - name: vibekey
    command: "/path/to/vibekey"
    args:
      - mcp-server
      - --client
      - continue
      - --token-env
      - VIBEKEY_MCP_TOKEN
    env:
      VIBEKEY_MCP_TOKEN: "<generated-token>"
```

Replace `/path/to/vibekey` with the actual binary path. If you edit manually, make sure the token values match your local install.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.continue\config.yaml` |
| macOS | `~/.continue/config.yaml` |
| Linux | `~/.continue/config.yaml` |

## Usage in Continue

After installing, VibeKey tools appear when you type `@` in Continue and select "MCP". The tools follow the same interface:

- `profiles_list` - List profiles
- `project_inspect` - Inspect project needs
- `env_materialize` - Write .env.local
- `env_inject` - Get run command
- `audit_tail` - View audit log
- `secrets_list` - List secret names

## Troubleshooting

- **Tools not appearing**: Restart VS Code after modifying config.yaml
- **YAML parse error**: Ensure proper indentation in config.yaml
- **Multiple mcpServers keys**: Merge entries under a single `mcpServers:` key

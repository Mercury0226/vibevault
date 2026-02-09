# Continue Integration

## Automatic Setup

```bash
vibevault install continue
# Restart VS Code / Continue to activate
```

This appends the MCP server configuration to `~/.continue/config.yaml`.

## What Gets Written

```yaml
# --- VibeVault MCP Server (added by vibevault install) ---
mcpServers:
  - name: vibevault
    command: "/path/to/vibevault"
    args:
      - mcp-server
      - --client
      - continue
      - --token-env
      - VIBEVAULT_MCP_TOKEN
    env:
      VIBEVAULT_MCP_TOKEN: "<generated-token>"
```

## Token Management

- Install/repair config (safe to re-run): `vibevault install continue`
- Rotate token (replaces the old token): `vibevault install continue --rotate-token`
- Preview token/config: `vibevault install continue --dry-run`
- Disable: remove the `vibevault` entry from `config.yaml`

## Manual Setup

Edit `~/.continue/config.yaml` and add under `mcpServers`:

```yaml
mcpServers:
  - name: vibevault
    command: "/path/to/vibevault"
    args:
      - mcp-server
      - --client
      - continue
      - --token-env
      - VIBEVAULT_MCP_TOKEN
    env:
      VIBEVAULT_MCP_TOKEN: "<generated-token>"
```

Replace `/path/to/vibevault` with the actual binary path.

If you are doing a **first-time manual setup**, run:

```bash
vibevault install continue --dry-run --activate-token
```

Then copy the generated config into `config.yaml`. If you're already installed, `vibevault install continue --dry-run` will show the current token/config.

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.continue\config.yaml` |
| macOS | `~/.continue/config.yaml` |
| Linux | `~/.continue/config.yaml` |

## Usage in Continue

After installing, VibeVault tools appear when you type `@` in Continue and select "MCP". The tools follow the same interface:

- `profiles_list` - List profiles
- `project_inspect` - Inspect project needs
- `env_materialize` - Write .env.local
- `env_inject` - Get run command
- `env_diff` - Compare project needs vs vault contents
- `vault_status` - Check vault unlock status and counts
- `setup_guide` - Get next-step setup commands
- `doctor` - Run diagnostics and return fix suggestions
- `audit_tail` - View audit log
- `secrets_list` - List secret names

VibeVault also exposes MCP resources and prompts (if supported by the client).

## Troubleshooting

- **Tools not appearing**: Restart VS Code after modifying config.yaml
- **YAML parse error**: Ensure proper indentation in config.yaml
- **Multiple mcpServers keys**: Merge entries under a single `mcpServers:` key

# Claude Code Integration

## Automatic Setup

```bash
vibekey install claude-code
# Restart Claude Code to activate
```

This writes the MCP configuration to `~/.claude/mcp.json` (global, all projects).

## What Gets Written

```json
{
  "mcpServers": {
    "vibekey": {
      "command": "/path/to/vibekey",
      "args": ["mcp-server"]
    }
  }
}
```

## Manual Setup

Create or edit `~/.claude/mcp.json`:

```json
{
  "mcpServers": {
    "vibekey": {
      "command": "/path/to/vibekey",
      "args": ["mcp-server"]
    }
  }
}
```

Replace `/path/to/vibekey` with the actual binary path (run `which vibekey` or `where vibekey`).

## Config File Location

| OS | Path |
|---|---|
| Windows | `%USERPROFILE%\.claude\mcp.json` |
| macOS | `~/.claude/mcp.json` |
| Linux | `~/.claude/mcp.json` |

## Claude Code + CLAUDE.md

For best results, add a hint to your global `~/.claude/CLAUDE.md`:

```markdown
## Secrets Management

This machine uses VibeKey for API key management. When a project has a
`vibekey.toml`, use the VibeKey MCP tools to inspect and materialize secrets
instead of asking the user for API keys.
```

## Available MCP Tools

| Tool | What It Does |
|---|---|
| `profiles_list` | List your profiles and env var mappings |
| `project_inspect` | See what the current project needs |
| `env_materialize` | Write .env.local for the project |
| `env_inject` | Get the `vibekey run` command |
| `audit_tail` | Check recent secret access log |
| `secrets_list` | List stored secret names |

## Usage Example

In Claude Code, just say:

> "This project needs OpenAI and Supabase. Set up the environment."

Claude will use VibeKey MCP tools to inspect available profiles and write the .env.local file.

## Troubleshooting

- **MCP server not listed**: Restart Claude Code after install
- **"Vault not found"**: Run `vibekey init` in your terminal
- **Project not linked**: Run `vibekey link --profiles <names>` in the project directory

# Example: Next.js + Supabase + OpenAI

This walkthrough shows how to use VibeVault with a typical fullstack project.

## 1. Add Secrets (One Time)

```bash
cd my-nextjs-app

# Add secrets (stored encrypted; values are never echoed)
vibevault add openai.api_key -p fullstack
vibevault add supabase.url -p fullstack --env NEXT_PUBLIC_SUPABASE_URL
vibevault add supabase.anon_key -p fullstack --env NEXT_PUBLIC_SUPABASE_ANON_KEY
vibevault add supabase.service_role_key -p fullstack --env SUPABASE_SERVICE_ROLE_KEY
```

This creates/updates `vibevault.toml`:

```toml
# VibeVault project configuration
# This file is safe to commit -- it contains NO secret values.

[vibevault]
profiles = ["fullstack"]
```

## 2. Install MCP Server (Optional)

```bash
vibevault install cursor
vibevault install claude-code
```

## 3. Use It

### Option A: Run with injection (recommended)

```bash
vibevault run -- npm run dev
# [vibevault] Injected 4 env vars: OPENAI_API_KEY, NEXT_PUBLIC_SUPABASE_URL, ...
```

### Option B: Materialize to .env.local

```bash
vibevault materialize
# Wrote 4 variables to .env.local
# (.gitignore updated)

npm run dev
```

### Option C: Let AI do it

In Cursor or Claude Code, you can ask the assistant to:

> "Set up the environment for this project and start the dev server"

The AI will:
1. Call `project_inspect` to see the project needs `fullstack` profile
2. Call `env_materialize` to write `.env.local`
3. Run `npm run dev`

You never need to paste a single API key.

## 4. Override Env Var Names Per Project

If a specific project uses different env var names:

```toml
[vibevault]
profiles = ["fullstack"]

[env_overrides]
"openai.api_key" = "NEXT_PUBLIC_OPENAI_KEY"
```

## 5. Add Project-Specific Secrets

```toml
[vibevault]
profiles = ["fullstack"]

[extra_secrets]
"resend.api_key" = "RESEND_API_KEY"
```

(Make sure `resend.api_key` is stored in your vault: `vibevault add resend.api_key` or `vibevault set resend.api_key`)

## 6. Verify Audit Trail

```bash
vibevault audit
# ID  ACTION        CLIENT  PROJECT                    TIMESTAMP
# 3   materialize   mcp     /home/user/my-nextjs-app   2025-02-08 10:30:00
# 2   inject        cli     /home/user/my-nextjs-app   2025-02-08 10:25:00
# 1   materialize   cli     /home/user/my-nextjs-app   2025-02-08 10:20:00
```

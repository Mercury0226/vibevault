# Example: Next.js + Supabase + OpenAI

This walkthrough shows how to use VibeKey with a typical fullstack project.

## 1. Store Your API Keys (One Time)

```bash
# Initialize vault (if not already done)
vibekey init

# Store secrets interactively (values are never echoed)
vibekey set openai.api_key
# Enter value for openai.api_key: ****

vibekey set supabase.url
# Enter value for supabase.url: ****

vibekey set supabase.anon_key
# Enter value for supabase.anon_key: ****

vibekey set supabase.service_role_key
# Enter value for supabase.service_role_key: ****
```

## 2. Create a Profile

```bash
vibekey profile create fullstack

vibekey profile add fullstack openai.api_key          --env OPENAI_API_KEY
vibekey profile add fullstack supabase.url             --env NEXT_PUBLIC_SUPABASE_URL
vibekey profile add fullstack supabase.anon_key        --env NEXT_PUBLIC_SUPABASE_ANON_KEY
vibekey profile add fullstack supabase.service_role_key --env SUPABASE_SERVICE_ROLE_KEY
```

## 3. Install MCP Server (One Time)

```bash
# Install for whatever AI tools you use
vibekey install cursor
vibekey install claude-code
```

## 4. Link Profile to Your Project

```bash
cd my-nextjs-app
vibekey link --profiles fullstack
```

This creates `vibekey.toml`:

```toml
# VibeKey project configuration
# This file is safe to commit -- it contains NO secret values.

[vibekey]
profiles = ["fullstack"]
```

## 5. Use It

### Option A: Run with injection (recommended)

```bash
vibekey run -- npm run dev
# [vibekey] Injected 4 env vars: OPENAI_API_KEY, NEXT_PUBLIC_SUPABASE_URL, ...
```

### Option B: Materialize to .env.local

```bash
vibekey materialize
# Wrote 4 variables to .env.local
# (.gitignore updated)

npm run dev
```

### Option C: Let AI do it

In Cursor or Claude Code, just say:

> "Set up the environment for this project and start the dev server"

The AI will:
1. Call `project_inspect` to see the project needs `fullstack` profile
2. Call `env_materialize` to write `.env.local`
3. Run `npm run dev`

You never need to paste a single API key.

## 6. Override Env Var Names Per Project

If a specific project uses different env var names:

```toml
[vibekey]
profiles = ["fullstack"]

[env_overrides]
"openai.api_key" = "NEXT_PUBLIC_OPENAI_KEY"
```

## 7. Add Project-Specific Secrets

```toml
[vibekey]
profiles = ["fullstack"]

[extra_secrets]
"resend.api_key" = "RESEND_API_KEY"
```

(Make sure `resend.api_key` is stored in your vault: `vibekey set resend.api_key`)

## 8. Verify Audit Trail

```bash
vibekey audit
# ID  ACTION        CLIENT  PROJECT                    TIMESTAMP
# 3   materialize   mcp     /home/user/my-nextjs-app   2025-02-08 10:30:00
# 2   inject        cli     /home/user/my-nextjs-app   2025-02-08 10:25:00
# 1   materialize   cli     /home/user/my-nextjs-app   2025-02-08 10:20:00
```

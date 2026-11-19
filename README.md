# rofactory

`rofactory` discovers promising Roblox games, tracks their growth, and turns selected games into deployed SvelteKit websites.

The repository contains three cooperating applications:

- **Radar** — a Go service that collects Roblox chart and game metrics, stores them in PostgreSQL, reports candidates to Mattermost, and starts site builds.
- **Builder** — a TypeScript/Inngest service that generates a SvelteKit site with Codex, pushes it to GitHub, deploys it to Cloudflare Workers, and adds Google Analytics.
- **Rill** — dashboards over Radar's PostgreSQL data for watched, selected, and deployed games.

> This is automation for a specific infrastructure setup rather than a turnkey public service. Running the complete build pipeline can register a paid domain and create resources in GitHub, Cloudflare, and Google Analytics.

## How it works

```text
Roblox APIs
    │
    ▼
Radar ── PostgreSQL ── Rill dashboards
  │
  ├── candidate/momentum reports ── Mattermost
  │
  └── build request
        ▼
      Inngest
        │
        ├── Spaceship: register domain
        ├── Cloudflare: create DNS zone
        ├── Codex: generate SvelteKit site
        ├── GitHub: create and push repository
        ├── Cloudflare Workers Builds: deploy site
        └── Google Analytics: create property and install tag
```

### Radar schedules

Radar registers these Inngest functions:

| Function | Trigger | Purpose |
| --- | --- | --- |
| `collect-roblox-charts` | Hourly | Collect Roblox chart sorts and games. |
| `analyze-roblox-charts` | Chart run completed | Find newly charting games and notify Mattermost. |
| `add-roblox-watched-games` | Chart run completed | Add recent games and recommendations to the watch list. |
| `collect-roblox-watched-games-snapshot` | At minutes 15 and 45 | Record players, visits, votes, favorites, genres, and timestamps. |
| `analyze-roblox-watched-games` | Snapshot run completed | Rank momentum using day-over-day and week-over-week growth. |
| `prepare-domain` | Build command received | Register the domain and configure its Cloudflare zone. |
| `update-roblox-watched-game-to-deployed` | Worker deployed | Mark the game as deployed and notify Mattermost. |

Candidate games are currently limited to games created within the last six months. Momentum reporting considers watched games with at least 1,000 current players.

## Repository layout

```text
.
├── builder/                 # Node.js, TypeScript, Fastify, and Inngest
│   ├── skills/              # Codex instructions and SEO/site references
│   └── src/
│       ├── inngest/         # Generate, publish, deploy, and instrument sites
│       └── svelte/          # Custom Svelte CLI add-ons
├── radar/                   # Go API, collectors, clients, and PostgreSQL storage
│   ├── internal/api/        # Mattermost-compatible command endpoints
│   ├── internal/inngest/    # Scheduled and event-driven workflows
│   ├── internal/roblox/     # Roblox API client
│   ├── internal/spaceship/  # Spaceship API client
│   └── internal/sqlc/       # Queries, generated code, and migrations
├── rill/                    # Rill models, metrics views, and explores
└── compose.yaml             # Local service stack
```

## Requirements

For the Docker setup:

- Docker with Compose
- Credentials for Spaceship, Cloudflare, GitHub, Codex, and Google Analytics
- A Google service-account JSON file with Analytics Admin access
- A writable directory for generated projects
- Optionally, a Mattermost incoming webhook and HTTP slash commands

For native development:

- Go 1.25 or newer
- Node.js 24
- pnpm 10
- Rill, if dashboards are run outside Docker

## Configuration

The checked-in `compose.yaml` is a template. Supply secrets through a private Compose override, secret manager, or local edits; do not commit them.

### Radar

| Variable | Required | Default / purpose |
| --- | --- | --- |
| `DEBUG` | No | Enables trace/console logging. Default: `false`. |
| `ADDRESS` | No | Public HTTP command server. Default: `:8000`. |
| `INNGEST_ADDRESS` | No | Inngest SDK handler address. Default: `:3000`. |
| `DATABASE_URL` | No | PostgreSQL URL. |
| `ROBLOX_PROXY` | No | Proxy used for Roblox requests. |
| `SPACESHIP_API_KEY` | Yes | Spaceship API key. |
| `SPACESHIP_API_SECRET` | Yes | Spaceship API secret. |
| `SPACESHIP_CONTACT_ID` | Yes | Contact used when registering domains. |
| `CLOUDFLARE_ACCOUNT_ID` | Yes | Cloudflare account for checks, zones, and Workers. |
| `CLOUDFLARE_API_TOKEN` | Yes for Cloudflare | Read by the Cloudflare SDK. |
| `MATTERMOST_WEBHOOK_URL` | Yes in current config | Incoming webhook used for reports and deployment notices. |

`radar/.env.example` can be copied to `radar/.env` for native development. Database migrations run automatically when Radar starts.

### Builder

| Variable | Purpose |
| --- | --- |
| `CODEX_API_KEY` | Runs the site-generation agent. |
| `CODEX_BASE_URL` | Optional base URL for Codex. |
| `CODEX_MODEL` | Model for Codex. |
| `CODEX_HTTPS_PROXY` | Optional HTTPS proxy for Codex. |
| `GIT_USER_NAME`, `GIT_USER_EMAIL` | Author and committer for generated repositories. |
| `GIT_PUSH_PROXY` | Optional proxy for Git pushes. |
| `GITHUB_USERNAME`, `GITHUB_TOKEN` | Create private repositories and push generated sites. |
| `CLOUDFLARE_ACCOUNT_ID`, `CLOUDFLARE_API_TOKEN` | Create Workers Builds resources and deploy sites. |
| `GOOGLE_APPLICATION_CREDENTIALS` | Path to the Google service-account JSON file. |
| `GOOGLE_ANALYTICS_ACCOUNT_ID` | Parent account for generated GA properties. |

The builder validates most required values at startup.

## Run with Docker Compose

1. Create the local bind-mount paths:

   ```bash
   mkdir -p projects .inngest
   ```

2. Place the Google service-account credentials at `./rofactory.json`, or update its builder volume and `GOOGLE_APPLICATION_CREDENTIALS` in `compose.yaml`.

3. Fill in the required environment variables in a private Compose override or in `compose.yaml`.

4. Check the Inngest SDK URLs in `compose.yaml`. The builder URL must use the service name `builder`:

   ```yaml
   INNGEST_SDK_URL: http://radar:3000/api/inngest,http://builder:3010/api/inngest
   ```

5. Build and start the stack:

   ```bash
   docker compose up --build
   ```

6. Open:

   - Radar API: <http://localhost:8000>
   - Inngest Dev Server: <http://localhost:8288>
   - Rill: <http://localhost:9009>

PostgreSQL stores data in the `postgres-data` Docker volume. Radar uses pgx, and Rill ingests PostgreSQL tables into DuckDB every minute. Generated sites are written under `projects/`. The Compose database credentials are for local development; configure credentials and TLS for a hosted database.

## Radar HTTP endpoints

The endpoints accept form-encoded `POST` requests and are intended for Mattermost slash commands.

### Search games

```bash
curl -X POST http://localhost:8000/search \
  --data-urlencode 'text=lucky block'
```

Returns up to ten matches from the latest watched-game run, including metrics, chart sorts, update history, and domain availability.

### Disable a watched game

```bash
curl -X POST http://localhost:8000/disable \
  --data-urlencode 'text=123456789'
```

The value is the Roblox universe ID.

### Build a site

```bash
curl -X POST http://localhost:8000/build \
  --data-urlencode 'text=123456789 example-game.wiki'
```

The build endpoint currently accepts only `.wiki` domains. It requires the universe ID to exist in the latest snapshot and starts the external-resource workflow described above.

## Native development

### Radar

```bash
cd radar
cp .env.example .env
# Fill in required values in .env and start PostgreSQL:
# docker compose -f ../compose.yaml up -d postgres
make run
```

Useful commands:

```bash
make build                 # compile radar
make lint                  # tidy modules and run golangci-lint --fix
make sqlc                  # regenerate SQL query code
make clean                 # remove the local binary
```

Radar serves commands on port `8000` and its Inngest handler on port `3000` by default.

### Builder

```bash
cd builder
pnpm install
pnpm dev
```

Useful commands:

```bash
pnpm build                 # compile TypeScript into dist/
pnpm lint                  # check Prettier and ESLint
pnpm format                # rewrite files with Prettier
```

Builder serves its Inngest handler on port `3010`. Generated projects are rooted at `/projects`, so native runs either need that directory or a corresponding code/configuration change.

### Rill

With PostgreSQL running and Radar migrations applied:

```bash
rill start rill
```

The Rill project exposes explores for all active watched games, selected high-quality recent games, and deployed games. Metrics include average players, incremental visits/favorites/votes, rating, and favorites per visit.

## Site-generation pipeline

For each accepted build request, the system:

1. Checks or registers the `.wiki` domain through Spaceship.
2. Creates a Cloudflare zone and updates the domain nameservers.
3. Scaffolds a static SvelteKit project with TypeScript, Prettier, ESLint, and Cloudflare configuration.
4. Invokes Codex with `builder/skills/roblox-site-architect` to implement the site.
5. Creates a private GitHub repository and pushes `main`.
6. Creates a Cloudflare Worker and Workers Builds GitHub connection, then triggers deployment.
7. Attaches the custom domain to the Worker.
8. Creates a Google Analytics property/data stream, injects its Google tag, and pushes the change.

The custom Svelte add-on enables full prerendering, uses SvelteKit's single-bundle strategy, and writes `wrangler.jsonc` for static assets.

## Security and operational notes

- Keep API tokens, `.env` files, Google credentials, generated projects, and PostgreSQL data out of version control.
- Restrict the Radar command endpoints at the network layer; they currently do not authenticate requests themselves.
- Test with sandbox or low-privilege accounts first. `/build` can purchase a domain and provision billable resources.
- Inngest steps are retryable, but external creation operations should still be monitored for partially completed resources.
- The tracked `.codex/config.toml` contains an environment-specific Rill MCP address; update it for your network if you use that integration.

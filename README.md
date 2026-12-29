# go-svelte-starter

[![Blog](https://img.shields.io/badge/deep%20dive-njannasch.dev-10b981)](https://njannasch.dev/blog/go-svelte-single-binary-blueprint/)

A minimal, zero-Go-dependency blueprint for building **single-binary Go applications with an embedded Svelte 5 Web UI**, Dark/Light responsive tiles, live SSE streaming, Bearer token auth, hardened `systemd` deployment, and a full GitHub Actions CI pipeline.

Fork it or point your coding agent at `AGENTS.md` to build fast, self-contained tools in minutes. Read the architecture write-up: [Go + Svelte Single-Binary Blueprint](https://njannasch.dev/blog/go-svelte-single-binary-blueprint/).

## What's Inside

- **Zero external Go dependencies** (pure Go 1.24+ stdlib: `net/http`, `embed`, `crypto/subtle`, `log/slog`)
- **Embedded Svelte 5 + Vite 6 UI** (`internal/webui/embed.go`) with SPA fallback routing
- **Modern Dark & Light mode** (`prefers-color-scheme` + topbar toggle, responsive tile layout, category & search filtering)
- **Live Server-Sent Events (`/api/v1/events/stream`)** + REST CRUD example (`/api/v1/items`, `/api/v1/status`, `/healthz`)
- **Security-first defaults:** refuses non-loopback binds without `--auth-token` / `APP_AUTH_TOKEN`, constant-time token comparison, frontend guard test forbidding `{@html}`, `innerHTML`, and `localStorage` tokens
- **Reproducible container build & cross-platform CI:** multi-stage `Containerfile` (Node 22 → Go static binary → `scratch`), `Makefile`, `deploy/app.service`, and `.github/workflows/ci.yml` building **Linux, macOS, and Windows** (`amd64` + `arm64`) binaries automatically

## Quick Start

### Containerized test & build (no local Node/Go version mismatch)
```sh
make check   # Prettier + frontend security tests + Vite build + gofmt + go vet + go test -race
make build   # produces static ./bin/app
./bin/app --listen 127.0.0.1:8080
```

### Authenticated LAN bind
```sh
APP_AUTH_TOKEN="your-secret-token" ./bin/app --listen 0.0.0.0:8080
```

### Local hot-reload development
```sh
# Terminal 1
go run ./cmd/app --listen 127.0.0.1:8080

# Terminal 2
cd frontend && npm install && npm run dev
```

## Project Layout

```text
cmd/app/main.go             # CLI flags, graceful shutdown, routing
internal/auth/              # constant-time Bearer middleware + tests
internal/api/               # JSON endpoints + SSE pub/sub + tests
internal/webui/             # go:embed SPA handler + built assets
frontend/                   # Svelte 5 + Vite 6 + Dark/Light CSS + security tests
deploy/app.service          # hardened systemd unit
.github/workflows/ci.yml    # GitHub Actions CI (lint, test, race, Linux/macOS/Windows builds)
Containerfile               # multi-stage Node 22 + Go 1.24 + scratch image
AGENTS.md                   # agent-ready architecture & quality rules
```

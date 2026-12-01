# Agent Instructions (`go-svelte-starter`)

This repository is a minimal blueprint for single-binary Go + embedded Svelte 5 applications. Follow these conventions when extending or forking it.

## Architecture & Conventions

- **Backend (`cmd/app`, `internal/`):**
  - Prefer Go standard library (`net/http` Go 1.22+ method routing, `embed`, `log/slog`, `crypto/subtle`). Add external modules only when clearly justified.
  - Keep `/healthz` public and mount all application APIs under `/api/v1/` behind `auth.Middleware`.
  - Never allow non-loopback binds (`0.0.0.0` / LAN IP) without an explicit `--auth-token` or `APP_AUTH_TOKEN`.
- **Frontend (`frontend/`):**
  - Svelte 5 + Vite 6 building directly into `internal/webui/assets/`.
  - Maintain both Dark and Light themes via CSS custom properties in `frontend/src/app.css` (`:root` and `:root[data-theme="light"]`).
  - Keep the UI responsive down to `390px` mobile width with zero horizontal overflow.
  - **Security invariants (enforced by `frontend/src/lib/security.test.js`):** never use `{@html}`, `innerHTML`, `outerHTML`, `insertAdjacentHTML`, or `localStorage` (keep session tokens in `sessionStorage` or `HttpOnly` cookies).

## Required Verification Before Finishing Changes

Run the full containerized verification gate:
```sh
make check
make build
```

Or natively (requires Node 22 and Go 1.24+):
```sh
cd frontend && npm run format:check && npm test && npm run build
cd .. && test -z "$(gofmt -l cmd internal)" && go vet ./... && go test -race ./...
```

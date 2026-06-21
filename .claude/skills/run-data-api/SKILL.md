---
name: run-data-api
description: |
  Build, run, and smoke-test the data-api Go server locally.
  Use when asked to run, start, screenshot, verify, or test the server.
  Also use before reporting a fix as done.
---

# run-data-api

`data-api` is a synchronous Go HTTP server. This skill drives it via a
`curl`-based smoke script ([.claude/skills/run-data-api/smoke.sh](.claude/skills/run-data-api/smoke.sh)).

## Prerequisites

Go toolchain must be installed (`go version`). No other system dependencies.
All config has safe defaults — auth is disabled locally with `OMNIAUTH_TOGGLE=false`.

## Build

```bash
go build -o bin/server cmd/server/main.go
```

## Run (agent path) — smoke driver

```bash
bash .claude/skills/run-data-api/smoke.sh
```

The script:
1. Builds the binary to `/tmp/data-api-server-smoke`
2. Starts the server on `PORT=18080` with `OMNIAUTH_TOGGLE=false`
3. Waits for `/health` to respond (up to 7.5s)
4. Probes every endpoint for expected HTTP status
5. Kills the server and exits 0 on success, non-zero on failure

Override port: `PORT=9090 bash .claude/skills/run-data-api/smoke.sh`

### Manual curl probes (after starting manually)

```bash
# Start
PORT=18080 OMNIAUTH_TOGGLE=false go run cmd/server/main.go &

# Health
curl -s http://localhost:18080/health
# → {"status":"up"}

# Swagger spec
curl -s http://localhost:18080/swagger/doc.json | head -5

# Verify PF — 422 without credentials (expected)
curl -s -X POST http://localhost:18080/verify/pf -F "document=12345678901"

# Verify PJ — 422 without JSON (expected)
curl -s -X POST http://localhost:18080/verify/pj

# Stop
kill %1
```

## Run (human path)

```bash
make run   # go run cmd/server/main.go — starts on :8080, Ctrl-C to stop
```

## Test suite

```bash
go test ./... -v
```

Packages with tests: `internal/domain`, `internal/handler`, `internal/usecase`.

## Gotchas

- **Auth is on by default in staging/prod** (`OMNIAUTH_TOGGLE=true`). For local
  smoke testing always set `OMNIAUTH_TOGGLE=false`.
- **BDC credentials required for real verify calls**. Without `BDC_ACCESS_TOKEN`
  and `BDC_TOKEN_ID`, verify endpoints return `502` after timeout — this is
  correct behavior, not a bug.
- **Port conflict**: if port 18080 is already in use, override with `PORT=19080`.
- **Replace dependency**: `omniauth-sdk/golang` is a local replace directive
  (`go.mod`) pointing to `../omniauth-sdk/golang`. That sibling repo must be
  present for `go build` to succeed.
- **OTel disabled locally**: leave `OTEL_EXPORTER_OTLP_ENDPOINT` empty; the
  server starts without it and logs a startup message confirming `otel_enabled:false`.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `cannot find module providing data-api/docs` | Run `make swagger` to regenerate docs |
| `no required module provides ...omniauth-sdk` | Check `../omniauth-sdk/golang` exists |
| `/health` times out during smoke | Check if port 18080 is already bound: `lsof -i:18080` |
| Build fails with `go: toolchain go1.26.4` not found | `go version` must be ≥ 1.22; upgrade if needed |

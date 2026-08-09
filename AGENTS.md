# AGENTS.md

Single-module Go service (`github.com/banggibima/kong-rmq-service`, Go 1.25). No git repo, no tests, no lint/CI config in this project.

## Build / verify

- There are NO tests and NO lint config. The only verification is:
  ```bash
  go build ./... && go vet ./...
  ```
- **Toolchain quirk (must know):** the `go` binary (goenv 1.26.5) and `GOROOT` (goenv 1.25.3) mismatch, so a plain `go build` fails with `compile: version "go1.25.3" does not match go tool version "go1.26.5"`. Fix:
  ```bash
  GOROOT=/Users/banggibima/.goenv/versions/1.26.5 go build ./...
  ```
  (Use the GOROOT that matches the active `go version`.)
- `go mod tidy` is safe to run; it regenerates `go.sum`.

## Module path vs runtime name

- Go imports MUST use the full module path: `github.com/banggibima/kong-rmq-service/...`.
- The bare string `kong-rmq-service` also appears as **runtime naming** that is NOT the module path and should stay unchanged when renaming anything: route prefix `/micro/kong-rmq-service` (`app/features/example/delivery/http/handler.go`), Kong service/route names (`kong/kong.yml`), container name (`docker-compose.yml`), binary name (`Dockerfile`), ES index pattern (`kong/filebeat.yml`), and `app.name` (`config/env.json`).

## Architecture

Clean architecture with one-way dependencies:

```
delivery (http / consumer) → usecase → repository (mysql / redis / rabbitmq)
```

- `app/domain/<feature>_domain/` holds the interfaces + models that are the contracts between layers; it must import no other internal layer (avoids cyclic imports). Each layer depends on these interfaces, so usecase/repository can be mocked in tests.
- `usecase` orchestrates repositories only through the domain interfaces — never import concrete repos/drivers (gorm/redis/amqp) there.
- `repository/mysql|redis|rabbitmq` may import domain + its driver only.
- `app/modules/` wires infra (MySQL GORM, Redis, RabbitMQ) and exposes globals `modules.DB`, `modules.Rds`, `modules.RmqCh`, `modules.RmqConn`; `main.go` wires everything together, starts the RabbitMQ consumer goroutine, and handles graceful shutdown.
- Config is `config/env.json` read via viper with **hot-reload** (`app/modules/viper.go` calls `ReconnectAll()` on change — beware: edits to `config/env.json` while the service runs trigger connection resets).
- Response envelope: `{code, message, data}` via `pkg/response`; codes in `app/constants/common.go` (`00` success, `400`/`404`/`500`/`401`/`409`).

## Conventions

- Routing prefix follows `micro/[nama-micro]/[fungsi]/[version]?`.
- Naming: folders/files `snake_case`, vars `camelCase`, constants `SCREAMING_CASE`, exported funcs/types `PascalCase`.
- Datetime in API responses is RFC 3339.
- README.md is the full architecture reference (diagrams, request flows, config table) — read it before assuming how things are wired.

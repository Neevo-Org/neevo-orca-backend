# Neevo Orca

**Neevo Orca** is an *AI orchestration platform* that gives users precise control over how AI agents are created, configured, connected, executed, and monitored.

The goal is not just to “chat with agents,” but to define how **agents** think, what **tools** they can use, when they can act, what data they can access, and how they collaborate with other agents.

Neevo Orca should act as the control layer between **users**, **AI models**, external **tools**, **APIs**, data **sources**, and automated **workflows**.

## Backend baseline
The initial backend platform baseline is documented in `docs/architecture/initial-platform.md`.

Current defaults:
- Go for the control-plane backend
- Go standard library `net/http`
- PostgreSQL
- Ent ORM
- database-backed jobs for initial asynchronous execution
- structured logging and OpenTelemetry-ready instrumentation
- Python workers only behind a clear executor boundary

## Initial service scaffold
The repository now includes a minimal control-plane scaffold:
- `cmd/orca-api/main.go` bootstraps the HTTP service
- `internal/platform/config` loads environment-based runtime configuration
- `internal/platform/httpserver` defines the first `net/http` server shape and request logging middleware

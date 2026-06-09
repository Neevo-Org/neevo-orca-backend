# Initial backend platform architecture

## Status
Accepted as the initial backend baseline for Neevo Orca.

## Decision summary
Neevo Orca will use Go as the primary backend language and control-plane runtime. The first service shape is a single deployable HTTP API built on the Go standard library `net/http`, backed by PostgreSQL, using Ent as the ORM, with database-backed jobs for asynchronous execution. Python workers are allowed only behind a clear executor boundary for specialized execution paths.

## Why this is the baseline
This architecture keeps the control plane operationally simple while giving the platform strong ownership over APIs, orchestration state, scheduling, permissions, auditability, and run tracking.

The baseline optimizes for:
- predictable deployment and low operational overhead
- strong concurrency and cancellation semantics for orchestration work
- clear separation between platform control concerns and worker execution concerns
- observability-ready service behavior through structured logging and OpenTelemetry-friendly boundaries

## Initial service shape
The initial backend should start as one Go service that owns:
- HTTP API endpoints
- authentication and authorization enforcement
- project, agent, workflow, orchestration, and run metadata
- job persistence and dispatch coordination
- audit events and operational observability hooks

This keeps early backend development inside one coherent control plane. Service extraction can happen later if runtime pressure or ownership boundaries make it necessary.

## Runtime boundaries
### Go control plane
Go owns the API layer, orchestration metadata, scheduling decisions, run lifecycle coordination, persistence, and permission checks.

### Python executors
Python is not the default service foundation. It is introduced only for execution workloads where Python libraries or AI tooling provide a concrete advantage. Those workloads must sit behind a stable executor contract owned by the Go control plane.

## Technology constraints for downstream backend tickets
Follow-up backend tickets should assume:
- Go is the default implementation language
- `net/http` is the HTTP stack unless a concrete gap forces reevaluation
- PostgreSQL is the primary datastore
- Ent is the persistence mapping layer
- asynchronous work starts with database-backed jobs instead of an external queue
- logs are structured from day one
- instrumentation should be OpenTelemetry-ready even if the first implementation is lightweight

## Consequences
### Positive
- fast path to a stable control-plane implementation
- fewer infrastructure dependencies in the first milestone
- clean path for adding specialized Python execution without splitting core ownership

### Tradeoffs
- some convenience features from heavier Go web frameworks are intentionally deferred
- database-backed jobs may need revisiting if throughput or isolation requirements outgrow the initial design
- worker contracts must stay explicit to avoid leaking Python-specific assumptions into the control plane

## Follow-up implications
This decision is the baseline for tickets covering:
- backend domain modeling
- service boundaries and execution architecture
- runtime contracts for agent execution and chat sessions
- library selection for persistence, jobs, and integrations

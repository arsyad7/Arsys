# F0-01 — Inventory and migration decisions

Status: inventory of the committed legacy baseline at `ac99e1e`, read against the current working tree on 2026-10-10. This is not a target API description and does not claim any target behavior is implemented. Source paths below refer to the baseline source tree.

## Runtime surface observed

The only HTTP group is `/api`, registered in `internal/api/router.go`. Echo recovery, request logging, and permissive CORS (`AllowOrigins: *`) are installed globally. There is no authentication, authorization, project scope, request body limit, or version prefix in the current router.

| Method and route | Actual behavior | Target decision |
|---|---|---|
| `GET /api/health` | Pings PostgreSQL and Ollama; pings Loki when configured. Returns `healthy` or `degraded`; errors include dependency text. | Keep capability health in a compatibility period, then add `/api/v1/health` and `/api/v1/readiness` with sanitized and separate dependency/capability statuses. Do not expose secret-bearing error details. |
| `POST /api/analyze` | Requires `pod_name`; defaults namespace to `default` and time range to `5m`; synchronously queries Loki, embeds logs, optionally retrieves similar incidents/code globally, calls Ollama, parses free-form text, then attempts to save an incident. It returns HTTP 200 even if incident persistence failed because that error is ignored. | Deprecate in favor of durable event ingestion plus asynchronous analysis. During migration, compatibility handler may map only supported requests and must not create a second authoritative incident. |
| `POST /api/query` | Runs synchronous free-form DevOps Q&A; query embedding and global retrieval; optional Loki query if both namespace and range are provided; calls Ollama. It does not create an incident. | Keep as a separately documented operator query only if secured/scoped and useful; otherwise deprecate. It is not the `/api/v1/code-search` contract and must not silently trigger incident analysis. |
| `GET /api/incidents` | Lists rows with namespace, pod, error type, severity, source, and `resolved=true/false` filters. Pagination defaults page=1, size=20; invalid or >100 size resets to 20. | Keep read/history compatibility behind authorization. Replace resolved filter with observation/analysis/delivery state; `quiet` must never mean human-resolved. |
| `GET /api/incidents/:id` | Returns the legacy incident row by UUID. Any repository error is surfaced as 404. | Keep read/history during migration; new v1 incident detail is project-scoped and includes analysis/evidence/delivery history. Preserve old records as `legacy_unverified` when imported. |
| `POST /api/incidents/:id/resolve` | Sets `incidents.resolved_at` to current wall time and returns `Incident resolved`; no actor, reason, or verification is retained. | **Do not carry into target v1.** It represents human workflow expressly outside scope. During migration, freeze writes or expose a temporary compatibility endpoint that records only legacy status without affecting new episode/alert policy; document a cutoff and then return 410. Never reinterpret `quiet` or absent events as resolved. |
| `POST /api/knowledge/ingest` | Accepts caller-supplied `repo_path` and optional `repo_name`; `202` with process-local job. The worker deletes all existing chunks for the name before scanning/embedding the replacement. | Replace with authorized local/Git repository registration and immutable revision capture; no caller-supplied arbitrary path. Build and validate a new snapshot before atomic publication. |
| `GET /api/knowledge/ingest/status/:id` | Reads current in-memory job status; job disappears on restart. | Replace with durable `/api/v1/jobs/:id` status. |
| `GET /api/knowledge/ingest/jobs` | Lists all process-local jobs without scope or pagination. | Deprecate; use project-scoped durable job query. |
| `GET|POST /api/knowledge/search` | GET query parameters or POST JSON (`query`, optional repo name/top_k); query embedding then global or repo-name-only vector search. Errors from query/body are weakly validated; search has no service/project/revision scope. | Replace with async scoped retrieval request and immutable evidence; retain lexical/path search when semantic provider is unavailable. |
| `GET /api/knowledge/repos` | Lists repo names and chunk counts. | Replace with scoped repository/snapshot status. |
| `DELETE /api/knowledge/repo/:name` | Permanently deletes all chunks matching a repo name. | Replace with authorized retention/purge workflow that honors active pins, audits actor/reason, and does not share ambiguous name scope. |

No Discord adapter exists. Telegram and Slack adapters send directly from the process. A returned HTTP 200 is treated as success; each notifier uses a 10-second client timeout. `BroadcastIncident` iterates channels serially, returns only the last error, and continues after a channel error. There is no durable delivery state, retry, rate limit, idempotency key, revocation check, or send ambiguity record. Telegram sends `parse_mode=HTML` without escaping untrusted log/model text. The watcher emits only after analysis succeeds, so an urgent alert is blocked by Loki/embedding/LLM failure.

The watcher polls Loki immediately at startup and every configured interval, queries twice the interval backward, groups by namespace/pod (or container label), and keeps a process-local cooldown map keyed only by namespace/pod. It loses dedupe state on restart; distinct fingerprints in one pod coalesce; no source checkpoint or known-gap state exists. Kubernetes is represented only indirectly by labels in Loki/Promtail configuration; there is no Kubernetes client/adapter. Docker logs are collected via Promtail mounting the Docker socket in `docker-compose.yaml`; there is no in-process Docker adapter. HTTP log event ingestion is absent.

## Persisted schema and data shape

Four SQL migrations create:

| Table | Current columns and role | Migration decision |
|---|---|---|
| `documents` | UUID, content, `vector(768)`, JSONB metadata, source, created/updated times. Repository methods exist, but no current API or application flow uses this table. | Keep for legacy export/history during transition; do not import vectors unless model/profile/dimension are verified. Mark imported data legacy/unverified. |
| `incidents` | UUID; pod, namespace, error type, severity, log snippet, summary/root cause/impact/suggested fix, confidence, `vector(768)`, metadata, source, created time, nullable `resolved_at`. | Import identity/history as `legacy_unverified`; preserve previous analysis text as an unconfirmed hypothesis, not verified fix. New episode/event/analysis/delivery records use target schema. `resolved_at` remains legacy history only, never target workflow state. |
| `code_chunks` | UUID, repo name, file path, language, chunk type/name/text, start/end lines, `vector(768)`, metadata, created/updated times. | Re-index repository source at immutable revision. Preserve old chunks for history/export; do not treat repo name or vector alone as source revision/profile evidence. |

Migrations use `CREATE TABLE IF NOT EXISTS` on up scripts, but down scripts drop whole tables and migration 002 down drops the `vector` extension. They are not a safe mixed bootstrap and have no migration-version tracking in the app. Compose mounts all `.sql` files into the Postgres initialization directory, which executes only on first volume initialization; this is not a tested upgrade path. Keep old tables through rollback window; use a versioned forward migration tool and explicit backup/restore rehearsal before cutover. Never run the destructive downs against operational data.

Legacy Go JSON shapes are `Incident`, `AnalysisResponse`, `IngestionJob`, `CodeChunk`, and `Document` under `internal/models`. Incident `Source` is a free string (`manual`/`auto` comment); there is no persisted event identity, project/service/environment, fingerprint, deployment revision, source checkpoint, analysis generation, job schema version/deadline, evidence bundle, per-destination delivery, or distinction between text and semantic readiness. Both `documents` and `code_chunks` hard-code vector dimension 768 in SQL. A model change therefore requires reindex; existing rows lack enough profile identity to establish compatibility.

## Configuration actually consumed

`internal/config.Load` reads `.env` implicitly via godotenv and environment variables. Only an empty `DB_PASSWORD` is rejected; database password defaults to `arsys123`. Integer, float, and bool parsing silently falls back to defaults on malformed input. There is no range validation. `.env.example` and compose set Postgres, Ollama/model, server, RAG, Loki, watcher, ingestion, Telegram, Slack, logs, and app environment values. Runtime config additionally includes DB pool and lifetime values. The compose sample includes a machine-specific source bind mount (`D:\Ulysses\Users-Portal`) and plaintext development credentials. No Git source, repository allowlist, auth principal, Discord destination, egress policy, service mapping, release mapping, or notification policy is configurable.

Decisions: retain environment/secret references as the initial deployment mechanism, but validate every non-secret value at startup and fail closed on malformed configuration; remove built-in credentials from production defaults; keep secrets out of API/logs; require administrator-configured allowlisted provider and destination; add config generation/audit behavior in the target operational design.

## Baseline execution

Baseline source was produced by archiving committed revision `ac99e1e` to a clean temporary directory so concurrent F0 files in the shared working tree were not mistaken for legacy regressions. Environment: Windows/amd64, Go 1.24.0. `GOCACHE` was redirected to a temporary directory; `GOFLAGS=-buildvcs=false` avoided Git VCS stamping in an archive without `.git`.

| Command | Result | Interpretation |
|---|---|---|
| `go build ./...` | Exit 0; no diagnostic output. | Legacy source compiles. |
| `go test ./...` | Exit 0; every package reported `[no test files]`. | Command passes but provides no behavioral regression evidence. This is a material baseline gap, not a product pass. |
| `go vet ./...` | Exit 0; no diagnostic output. | Static vet reports no findings under this toolchain. |

Raw logs and per-command environment/exit summaries are in [`docs/qa/F0/initial`](../qa/F0/initial/). These commands do not test PostgreSQL/pgvector, Loki, Ollama, Docker/Kubernetes, Telegram/Slack, migrations, API assertions, delivery, or model quality. No external provider/channel was contacted. The build/test/vet results are baseline-only and do not close F0.

## Prioritized change/deprecation record

1. **Preserve read history; stop treating resolution as product state.** Preserve the old `resolved_at` field when importing, label its origin/actor unknown, and omit it from new episode state. Compatibility writes must be time-bounded and isolated; new target route returns no human resolve operation.
2. **One authoritative ingestion path.** During cutover, prevent legacy watcher writes from duplicating target event/incident records. Keep legacy routes isolated and version/deprecate them explicitly; do not make sync-to-async response changes silently.
3. **Replace volatile/destructive background work.** In-memory jobs and watcher cooldown are not authoritative. Durable jobs, event identity, transaction/outbox boundaries, immutable snapshots, and atomic publication are target behavior. Legacy full-repo delete-before-reindex must be removed before production migration.
4. **Scope before retrieval or mutation.** Caller-provided repository paths, global vector search, broad CORS, and unauthenticated mutation endpoints are not compatible with target security. Gate them behind explicit auth, allowlists, and project/service/revision scope during migration.
5. **Delivery migration.** Preserve Telegram/Slack destinations only as secret references; replace direct broadcast with durable per-destination delivery and add Discord. Never infer message receipt means a human read/solved the alert.
6. **Data compatibility.** Preserve/export old incidents, documents, and chunks; new retrieval must only use revision-pinned source and profile-identified vectors. Unknown model/revision remains unverified; do not promote a legacy result to ground truth.

No operational database migration or legacy endpoint deprecation was executed as part of this inventory.

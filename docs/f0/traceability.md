# F0-04 — Requirement, feature, test, and gate traceability

This is a forward test plan for the v2 requirements in `docs/REFACTOR_REQUIREMENTS.md`; mappings are not evidence that any target behavior exists or passes. Feature ownership refers to implementation phases in `DEVELOPMENT_PLAN.md`. The feature engineer owns implementation/targeted regression tests; an independent QA owner authors and runs requirement-oriented cases; an independent reviewer checks the same tested revision. Every result must be revision-bound as required by `QA_STRATEGY.md`.

## Functional requirements

| Requirement | Owning feature IDs | QA responsibility and assertion family | Future closing gate |
|---|---|---|---|
| FR-01 source registration/lifecycle | F1-03, F4-01, F5-05, F6-01–03 | Config lifecycle tests; auth/scope; reconnect/checkpoint/gap; disabled source revocation; per-capability preflight. | F6 (F7 regression) |
| FR-02 Docker/Kubernetes/Loki/HTTP adapters | F4-01, F6-01–03 | Protocol/fixture tests per adapter; event normalization parity; checkpoint/replay; restart/replacement/gap; actual Docker/Kubernetes integration. | F6 |
| FR-03 event normalization/context/redaction | F4-02, F5-04 | JSON/plain text, multiline bounds, event vs receive time, malformed/late/oversized handling, synthetic secret canary and leak checks. | F4 with egress check F5 |
| FR-04 fingerprinting/episodes | F4-03 | Same-event replay vs new occurrence, stable fingerprint under changing timestamps/request IDs, distinct errors, inactivity state without resolved inference. | F4 |
| FR-05 service/repository/version mapping | F2-01–02, F3-02, F4-01 | Monorepo subdir mapping, exact release-to-commit, unknown/conflicting version, historical available vs revoked, no global fallback. | F3 |
| FR-06 repository acquisition/indexing | F2-01–04, F3-01 | Root/symlink/size/secret checks; immutable local/Git capture; AST/fallback chunk ranges; deleted file handling; atomic text publish; embedding profile compatibility. | F3 |
| FR-07 scoped retrieval/evidence | F3-02–04 | Scope-before-ranking, exact/path/symbol/text/vector fusion, no-match vs storage error, line/range/hash/revision citation, semantic outage fallback. | F3; surfaced diagnosis behavior F5 |
| FR-08 LLM diagnosis/action suggestions | F5-01–02 | Schema invalid/timeout/retry; evidence-only citations; fact/hypothesis split; abstention; actionable/safe investigate/fix/verify; prompt injection isolation. | F5 and model gate F7 |
| FR-09 episode/analysis history | F1-01, F4-03, F5-01 | Durable before model; generation history and monotonic latest result; automatic/manual/replay origin; quiet distinct from resolved; absence of human resolution workflow. | F5 |
| FR-10 multi-channel notifications | F5-03–04 | Independent channel outcomes, routing, length/escaping/mention safety, retry/rate limit, idempotency and ambiguous sends; urgent alert bypasses LLM. | F5 |
| FR-11 durable queue/recovery | F1-01–04, F4-01, F5-03 | Commit boundaries, crash/reclaim/stale lease, deadline and retry exhaustion, backpressure, queue isolation, outbox/provider ambiguity. | F1 foundation; full cross-pipeline F7 |
| FR-12 onboarding/preflight/support matrix | F5-05, F6-03 | Read-only preflight; exact blocker reasons; text readiness distinct from semantic readiness; supported adapter/parser/source mapping and explicit test alert authorization. | F5 for current adapters; F6 full matrix |
| FR-13 classification/notification policies | F4-03–05, F5-03 | Record-only/digest/urgent, severity basis, suppression/expiry, cooldown, escalation, replay, overload/fairness/reserved capacity. | F4–F5 |
| FR-14 generation budgets/fairness | F1-04, F4-05, F5-01, F7-01 | Persisted absolute deadline across queue/dependency/retry/restart; per-service fairness, token/provider budget, urgency independent from model wait. | F5 with load/fault closure F7 |
| FR-15 coverage/replay state | F4-05, F6-03, F7-01 | Source contact vs event silence, known gap, clock skew, late event revision, historical replay policy, reconnect/restore coverage. | F6; reliability regression F7 |
| FR-16 data access/egress policy | F1-03, F2-01–02, F5-04, F7-04 | Auth and repository scope at storage query; secret/path protection; queued credential revocation before read/model/send; redaction/purge and audit. | F5 core egress; F7 security closure |
| FR-17 risk-aware action suggestions | F5-02 | Investigate/mitigate/permanent fix separated; prerequisites, risks, rollback, verification; no claim action executed/succeeded; default Indonesian text without mutating identifiers. | F5 plus held-out QA F7 |

## Nonfunctional requirements

| Requirement | Feature IDs | Required test responsibility | Future closing gate |
|---|---|---|---|
| NFR-01 domain/adapter boundaries | F1-01, F5-01/03, F6-01/02 | Compile-time/package dependency checks and adapter contract tests; core tests run without source/provider-specific clients. | F1 foundation, F6 adapters, F7 architecture regression |
| NFR-02 validated configuration/secrets | F1-03 | Valid/invalid/range/missing settings; secret values absent from API/errors/logs; startup fails on malformed input. | F1 |
| NFR-03 auth/project scope | F1-03, F3-03, F5-04 | Unauthorized/forbidden positive and negative paths at both transport and repository query; cross-project reads/mutations rejected. | F1 foundation; F7 security regression |
| NFR-04 least privilege/path safety | F2-01/02, F6-01/02 | Root allowlist, symlink/path traversal, remote host and Git credential boundaries, Docker/Kubernetes minimum permissions. | F2/F6 |
| NFR-05 redaction/untrusted input | F4-02, F5-01/04 | Synthetic canaries at persistence/model/channel boundaries; HTML/Markdown/mention escaping; prompt injection does not change tools/scope/egress. | F5 |
| NFR-06 provider egress allowlist | F1-03, F5-04 | Configured destination allowed; disabled/revoked provider and queued payload generate no request; recorded request body is redacted/scoped. | F5 |
| NFR-07 operational telemetry | F1-04, F4-05, F5-03, F7-01 | Metrics/log assertions for lag, queue, gap, retry, retrieval/model duration, delivery; secrets/prompts absent; external health sees Arsys outage. | F7 |
| NFR-08 capability readiness | F1-04, F5-05, F6-03 | Dependency/channel degradation isolation; text vs semantic readiness; health status and preflight reason align with fault injection. | F6 |
| NFR-09 retention/evidence lifecycle | F1-01, F3-02, F7-02 | Separate retention classes; pinned evidence survives normal GC; revoked/purged evidence becomes explicitly unavailable; references remain consistent. | F7 |
| NFR-10 automated regression | F0-03/04 and every feature test row | Parser/fingerprint/mapping/retrieval/job/LLM/channel/retry suites; real PostgreSQL/pgvector and controlled adapter integration; artifact tied to tested revision. | Every gate; full suite F7 |
| NFR-11 independent gate process | Every F0–F7 feature; QA Strategy process | Simulate failed test, open defect/finding, and post-signoff code change; verify gate cannot PASS until fix, retest, independent review, re-review. | Every phase |
| NFR-12 model quality evidence | F0-04, F3-03, F5-01/02, F7-03 | Held-out detection/retrieval/citation/diagnosis/actionability denominators, actual provider/profile, baseline log-only/retrieval-only, reviewer evidence, latency/tokens/variance. | F5 pilot profile; final F7 |
| NFR-13 recovery/restore | F1-01/02, F7-02 | Declare RPO/RTO, restore database and source state, verify jobs/outbox/checkpoints/evidence/pins, suppress historical send storm, retain ambiguous outcomes. | F7 |

## Acceptance criteria

| Acceptance | Owning feature IDs | QA case responsibility | Final gate |
|---|---|---|---|
| AC-01 Docker stack trace to alert | F3-02/03, F5-01/03, F6-01 | End-to-end fixture checks service/revision, exact file/range, diagnosis, delivery; run on real isolated Docker adapter. | F6 |
| AC-02 pod/container replacement | F4-01, F6-01/02 | Restart/rollover, identity continuity, replay/gap and permission failure. | F6 |
| AC-03 Loki and HTTP parity | F4-01/02 | Same normalized event contract, source identity, auth, payload limit, acceptance semantics. | F4 |
| AC-04 replay vs occurrence/cooldown | F4-03/04 | Replay identical event 100 times vs 100 new occurrences, assert counters and delivery policy. | F4 |
| AC-05 distinct errors on same pod | F4-03 | Fingerprint separability with shared runtime identity. | F4 |
| AC-06 service/revision isolation | F3-02/03 | Similar code in distinct repos/revisions; scope filtering occurs before candidate ranking. | F3 |
| AC-07 unknown version/repository | F3-02/04, F5-02 | Correct degraded/unverified status, no guessed file/line, specific missing information. | F5 |
| AC-08 atomic text / semantic degradation | F2-03/04, F3-01 | Failed partial text keeps old snapshot; embedding failure keeps complete text searchable; readiness distinct. | F3 |
| AC-09 invalid/timed-out LLM and fake citation | F5-01 | Bounded retry, citation rejected, incident remains with accurate analysis status. | F5 |
| AC-10 per-channel failure isolation | F5-03 | One channel rate-limits/fails while the remaining two deliver and record independent state. | F5 |
| AC-11 crash after acceptance | F1-02, F4-01, F5-03, F7-01 | Kill/restart at acceptance, state commit, and send boundaries; verify idempotence and ambiguity. | F7 |
| AC-12 secret/mention/prompt injection | F2-01, F4-02, F5-01/03/04 | Canary redaction and inert mentions/instructions across stored/model/delivery payloads. | F7 |
| AC-13 non-code infrastructure error | F5-02, F7-03 corpus | Abstain from code cause; provide targeted checks from supplied evidence only. | F5 |
| AC-14 quiet, triggers, history, no human resolve | F4-03, F5-01 | Trigger source accurate; analysis generations preserved; quiet never resolved; no target API resolve/assignment/ack. | F5 |
| AC-15 read-only preflight | F5-05, F6-03 | Mapping/provider/destination faults reported by capability; assert no outgoing test message. | F6 |
| AC-16 urgent alert independent of model/index | F4-04, F5-03 | Fault model/index; urgent durable notification intent remains prompt and analyzable later. | F5 |
| AC-17 maintenance/suppression/flood | F4-04/05 | Expiry, reason retention, urgent policy, digest/cooldown under high cardinality. | F4 |
| AC-18 cross-service fairness | F1-04, F4-05, F7-01 | Saturate service A; ensure reserved capacity and urgent B state visible and progresses. | F7 |
| AC-19 source gap/silence/skew/replay | F4-05, F6-03 | Distinguish healthy silence from lost contact; preserve original event time and historical policy. | F6 |
| AC-20 available historical revision | F2-02, F3-02 | Explicit allowed retired snapshot works; revoked/purged or missing revision reports correct state. | F3 |
| AC-21 revoke queued egress | F1-03, F5-04 | Revoke repository/provider/channel after enqueue; assert later read/send is rejected and audited. | F5 |
| AC-22 restore/worker compatibility | F1-01/02, F7-02 | Restore jobs/outbox; unknown payload schema rejected; recovery epoch prevents historical flood. | F7 |
| AC-23 insufficient/config mismatch/risky action | F3-02, F5-02, F7-03 corpus | State limitation, config identity, prerequisites and verification; do not assert solved/executed. | F5 |
| AC-24 gate integrity | Every phase; QA process | Inject failed tests, open defects/findings, then post-signoff changes; each prevents PASS until required retest/re-review. | Every phase; final audit F7 |

## F0 test responsibility and current evidence boundary

F0-01 engineer/QA responsibility is the observable legacy endpoint/schema/config inventory and migration/compatibility decisions in [`legacy-inventory.md`](legacy-inventory.md); baseline commands are recorded separately. F0-04 responsibility is the manifest and corpus contract in [`corpus-contract.md`](corpus-contract.md) plus the 60 held-out inputs. An independent QA reviewer must check source-to-label correctness, category counts, denominator rules, and rubric before any evaluation. F0-03 harness integration is owned by the harness engineer; this mapping does not claim it passed. F0-02 contract validation is owned by the contract engineer; this mapping does not claim it passed.

Current baseline `go test ./...` at `ac99e1e` returned exit 0 but every package had `[no test files]`; it proves no behavioral assertion. Build/vet evidence is only about that clean committed snapshot. Corpus parsing/count checks are author-side artifact checks, not independent QA, not retrieval tests, and not LLM evaluation. F0 remains in progress until all four features, harness, independent QA, defect/retest, and review gates are complete.

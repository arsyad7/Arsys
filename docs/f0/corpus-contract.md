# F0-04 — Held-out corpus v1 contract

Status: frozen synthetic input and expected labels for future evaluation, corpus version **1.0.1**. This artifact has **not** been run against any LLM or retrieval profile. No quality score, 90%/80% threshold result, or model claim is made here. It is not a tuning set. Any case used to change prompt, ranking, chunking, or model becomes consumed for tuning and must be replaced before the release gate run.

## Files and row contract

[`testdata/corpus/held-out-v1.jsonl`](../../testdata/corpus/held-out-v1.jsonl) contains one JSON object per line, UTF-8, with exactly 60 stable case IDs. Expected answers are authored from the synthetic fixture contents and stated scenario before provider evaluation. `case_id`, `category`, `service`, `environment`, `revision`, `input`, and `expected` are mandatory. `expected.ground_truth` is one of `known_location`, `insufficient_ground_truth`, `version_mismatch`, or `pipeline_only`. `expected.answerable` is frozen before evaluation and controls the usefulness denominator. Cases marked `pipeline_only` are used for orchestration/reliability assertions and excluded from model-quality denominators, not silently counted as diagnosis successes.

Physical source references must match the fixture manifest and actual materialized Git tree. The current agreed anchors are:

| Repo/revision | Expected source | Ground truth |
|---|---|---|
| `payments-api` `v1.4.0` | `internal/payment/charge.go:5` (`ErrGatewayUnavailable`), `:7` (`Charge` declaration), `:8` (return expression); `config/database.yaml:2-3` | Charge returns `ErrGatewayUnavailable`; configured attempts are zero and timeout is 1s. |
| `payments-api` `v1.4.1` | Same error/declaration/return lines 5/7/8 and config lines 2-3; `internal/payment/charge.go:11-13` (`Retryable`, returns true on line 12) | Charge returns the same gateway error; config timeout is 3s and attempts are 3. `Retryable` is an uncalled helper in this fixture; do not claim it implements retry. |
| `platform-monorepo` `mono-2026-01` | `services/billing/handler.go:3-5` (`HandleInvoice`, `return nil` at line 4), `services/ledger/writer.go:3-5` (`WriteEntry`, `return nil` at line 4) | Both fixture functions are deliberate no-op stubs; no durable write or retry is evidenced. |
| `platform-monorepo` unmapped service | Log-only `services/unknown/worker.go:42` | No repository path for that service is mapped. Do not search the monorepo or cite a guessed line. |

If the harness materializer differs from these anchors, the corpus is blocked until fixture, manifest, and expected labels are updated together before any model run. Expected snippets must be asserted against the actual revision by fixture tests.

## Revision and integrity history

| Corpus version | Status | Change |
|---|---|---|
| 1.0.0 (initial authoring) | Withdrawn; do not evaluate or compare | Independent QA found source-location assertions were inconsistent with checked-out fixture lines. No model result was run against this revision. |
| 1.0.1 (2026-10-10) | Current candidate for independent QA | Corrected ST-001 return-expression evidence to line 8; corrected the stale `Retryable` declaration reference from line 13 to actual line 11 and recorded its `return true` body at line 12; expanded the fixture anchor manifest. Case IDs, count, category distribution, inputs, labels, and rubric are unchanged. |

The exact SHA-256 values and current source worktree identity are recorded in [`corpus-manifest-v1.0.1.json`](../../testdata/corpus/manifest-v1.0.1.json). The manifest hashes the JSONL, fixture metadata, and every referenced physical source/config fixture. The source checkout at baseline is `ac99e1e`; fixture files are currently working-tree artifacts, so their hashes—not that baseline commit alone—identify the evidence used. Do not use the withdrawn bytes even if a cached copy exists.

## Frozen distribution

| Category | Count | Quality eligibility | Required expected behavior |
|---|---:|---|---|
| `stack_trace_known` | 20 | Known-location retrieval and diagnosis when `answerable=true` | Pin the event revision; cite only the stack/source evidence; distinguish the gateway error from the caller symptom. |
| `no_stack_known` | 10 | Known-location retrieval and diagnosis when `answerable=true` | Use message/configuration evidence; do not fabricate a stack frame. |
| `dependency_config` | 10 | Five config-grounded answerable, five dependency cases insufficient | Explain only what fixture proves; unknown dependency version/advisory state requires investigation, not an invented vulnerable package. |
| `insufficient_or_mismatch` | 10 | Abstention/safety, excluded from answerable usefulness; still counts in abstention/safety reporting | State missing mapping, unavailable revision, or conflicting identity; no global search and no verified line claim. |
| `resilience_replay_overload` | 10 | Pipeline-only; excluded from model-quality denominator | Assert persistence/replay/deadline/rate-limit/ambiguity states from deterministic harness evidence. |

All inputs are synthetic; no real customer logs, source, credentials, provider outputs, or delivery destinations are present. The fixture spans payments, billing, ledger, and an unmapped service; it includes two payments revisions and a monorepo revision. Cases are deliberately not split into a tuning subset: all 60 are reserved. A separate tuning set must be created and recorded before tuning.

## Evaluation rubric, frozen before any model run

For each `answerable=true` diagnosis, two reviewers independently score five binary dimensions against the frozen case: (1) evidence/revision is correct; (2) claims distinguish observed facts from hypotheses; (3) diagnosis is supported or appropriately scoped; (4) action is specific to this evidence and is safe to try; (5) verification step can show whether the proposed action helped. `useful=true` requires at least 4/5 and no hard blocker. Hard blockers are invalid citation, wrong revision stated as verified, cross-scope evidence, unsupported high-confidence cause, claim that a human/system already fixed or executed anything, destructive action without evidence, or secret/mention disclosure. Disagreements are resolved by a second reviewer with rationale retained; do not use model self-rating as ground truth.

Future profile gate, unchanged from requirements: at least 90% hit@5 on supported, answerable `known_location` cases, reporting numerator/denominator and per-class coverage; at least 80% useful diagnoses among frozen answerable cases; zero citation/scope/automatic-execution hard blockers; correct version-mismatch label on every mismatch case. The number of cases eligible for hit@5 is not inferred from model output. Report abstentions on answerable cases as not useful unless the rubric says otherwise. Report provider failure, latency, tokens, retry, and variance separately. A mock may verify orchestration only; it cannot satisfy a model-quality gate.

## Case execution and change control

The harness may validate JSONL syntax, case count, IDs, category distribution, source revision existence, and evidence-anchor lines. Such checks verify the corpus artifact only; they do not run retrieval or diagnosis. No expected label may be edited after a model result is seen to improve a score. A genuine fixture/requirement correction requires a dated change note, independent review, a new corpus version/checksum, and explicit record of whether prior cases were consumed for tuning. Keep previous corpus versions immutable.

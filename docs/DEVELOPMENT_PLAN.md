# Rencana Pengembangan Arsys

Status: rencana implementasi dan ledger gate. F0 berstatus `PASSED` berdasarkan bukti implementasi, QA, perbaikan, dan review; F1–F7 tetap `NOT_STARTED`.

Patokan perilaku: [REFACTOR_REQUIREMENTS.md](REFACTOR_REQUIREMENTS.md). Patokan teknis: [ARCHITECTURE.md](ARCHITECTURE.md) dan [CODEBASE_JOBS.md](CODEBASE_JOBS.md). Prosedur QA, severity defect, dan bukti kelulusan: [QA_STRATEGY.md](QA_STRATEGY.md).

## 1. Hasil yang dituju dan batas produk

Arsys menerima log, mendeteksi dan memisahkan error, mengambil bukti dari codebase sesuai versi aplikasi, menyusun hipotesis akar penyebab serta saran solusi menggunakan LLM, lalu memberi notifikasi. Manusia menilai dan menjalankan tindakan di luar Arsys. Arsys tidak menjamin bahwa hipotesis benar atau solusi berhasil tanpa bukti.

Rilis ini mencakup HTTP ingestion, Loki, Docker, Kubernetes, repository lokal dan Git, PostgreSQL/pgvector, serta Discord, Telegram, dan Slack. Core tidak bergantung pada salah satu sumber atau kanal. Ollama menjadi provider awal; kontrak embedding dan diagnosis terpisah.

Tidak termasuk workflow acknowledge, assignment, resolve oleh manusia, feedback produk, eksekusi perbaikan, restart/deployment, perubahan repository, atau pembuatan PR otomatis. Metadata kontak/routing service diperbolehkan. Episode error otomatis menggambarkan aktivitas log; berhentinya log tidak membuktikan bahwa masalah telah diselesaikan. Status analisis dan delivery tetap diperlukan untuk operasi sistem.

## 2. Aturan pelaksanaan dan gate

Urutan wajib adalah **F0 → F1 → F2 → F3 → F4 → F5 → F6 → F7**. Implementasi, QA, dan review fitur suatu fase boleh dikerjakan paralel dengan batas file/kontrak yang disepakati; pekerjaan fase berikutnya tidak dimulai sebelum fase saat ini `PASSED`. Agen dapat membantu sebagai principal engineer, software engineer, senior QA, atau reviewer. Penulis perubahan tidak boleh menjadi satu-satunya pemberi persetujuan.

Setiap fitur wajib melewati urutan berikut:

1. Engineer mengikat feature ID pada requirement, acceptance criteria, kontrak, dan risiko; kemudian mengimplementasikan perubahan.
2. QA menjalankan pengujian berdasarkan requirement dan failure scenario, bukan hanya berdasarkan bentuk implementasi.
3. Defect atau ketidaksesuaian dikembalikan kepada principal engineer/software engineer dengan reproduksi, expected/actual, severity, dan bukti. Jika akar masalah ada di desain, kontrak dan implementasi diperbaiki bersama.
4. Engineer memperbaiki dan menambahkan pengujian regresi yang relevan. QA menjalankan ulang kasus gagal dan cakupan terdampak.
5. Setelah QA lulus, reviewer yang independen dari penulis meninjau kode, migrasi, boundary keamanan, failure handling, dan kecukupan bukti QA.
6. Temuan review diperbaiki, diuji ulang, dan direview ulang. Review terakhir harus merujuk revision final yang sama dengan hasil QA.
7. Gate fitur ditutup; gate fase baru lulus setelah semua fitur wajib, integrasi antarfitur, dan bukti keluar fase selesai.

`FAILED`, `BLOCKED`, dan `NOT_RUN` tidak berarti lulus. Ketiadaan Docker, cluster, database, model, credential kanal, atau alat pengujian harus dicatat sebagai hambatan; tidak boleh diganti klaim sukses berdasarkan mock. Unit/contract tests tetap berguna, tetapi tidak menggantikan pengujian integrasi wajib. Penyediaan akses yang belum ada dapat memerlukan bantuan pengguna sebelum gate terkait dapat ditutup.

Tidak boleh memindahkan fitur wajib ke fase selanjutnya hanya untuk menutup gate. Perubahan scope harus dinyatakan eksplisit pada requirement, rencana, matriks QA, dan ledger sebelum pelaksanaan dilanjutkan. Daftar test dan hasil aktual mengikuti QA strategy; daftar di bawah adalah kewajiban minimum, bukan pengganti matriks pengujian.

### Traceability acceptance criteria dan nonfungsional

Matriks ini memetakan AC-01–AC-24 dan NFR-01–NFR-13 pada requirement v2. AC yang mencakup beberapa komponen dibuktikan bertahap; test komponen tidak boleh diberi label lulus E2E sebelum seluruh dependency tersedia. Gate suatu fase menuntut seluruh acceptance fitur fase tersebut, sedangkan AC lintas fase tetap terbuka sampai fase penutupan yang disebut di bawah.

| Fase dan fitur terkait | AC yang harus dibuktikan | NFR yang diperkuat | Batas dan penutupan bukti |
|---|---|---|---|
| F0-01–F0-04 | AC-24; kontrak/fixture untuk AC-01–AC-23 | NFR-01, NFR-10–NFR-12 | Bukti F0 adalah baseline, harness, kontrak, dan proses gate; belum membuktikan seluruh perilaku produk. |
| F1-01–F1-04 | AC-11, AC-22, AC-24 | NFR-01–NFR-03, NFR-06–NFR-11, NFR-13 | AC-11: durable runner/transaction; AC-22: payload version dan recovery foundation. Crash pipeline lengkap serta restore ditutup F7. |
| F2-01–F2-04 | AC-08, AC-24 | NFR-04, NFR-05, NFR-09–NFR-11 | AC-08 bagian capture/text publication; semantic degradation diselesaikan F3. Exact/text storage dibuktikan melalui harness internal. |
| F3-01–F3-04 | AC-06–AC-08, AC-20, AC-24 | NFR-03, NFR-05, NFR-09–NFR-12 | AC-06/AC-08/AC-20 retrieval ditutup; AC-07 status keterbatasan tersedia, penyajian dalam diagnosis/notifikasi ditutup F5. |
| F4-01–F4-05 | AC-03–AC-05, AC-14, AC-16–AC-19, AC-24 | NFR-02, NFR-03, NFR-05, NFR-07, NFR-08, NFR-10, NFR-11 | Pipeline HTTP/Loki, episode/policy/timer diuji. Bagian delivery AC-04/AC-16–AC-19 ditutup F5; coverage Docker/Kubernetes menyusul F6. |
| F5-01–F5-05 | AC-04, AC-07, AC-09, AC-10, AC-12, AC-13, AC-15–AC-19, AC-21, AC-23, AC-24 | NFR-03, NFR-05–NFR-12 | Diagnosis/provider/kanal aktual dan policy revocation ditutup; preflight semua sumber baru lengkap F6. Security/restore regression tetap F7. |
| F6-01–F6-03 | AC-01, AC-02, AC-15, AC-19, AC-24 | NFR-01, NFR-04, NFR-07, NFR-08, NFR-10, NFR-11 | Docker/Kubernetes E2E serta capability/coverage diuji pada runtime nyata. |
| F7-01–F7-04 | AC-01–AC-24, terutama AC-11, AC-18, AC-21, AC-22 | NFR-01–NFR-13 | Seluruh AC ditutup dengan bukti revision rilis, termasuk fault/restore lintas pipeline. Retest mengikuti dampak perubahan; hasil lama hanya dapat dipakai bila identitas artefak dan relevansinya tervalidasi QA/reviewer. |

AC-24 dan NFR-11 berlaku di setiap gate fitur/fase. Mismatch aktif tidak boleh dipindahkan ke backlog agar fase tampak lulus. Matriks test detail di [QA_STRATEGY.md](QA_STRATEGY.md) harus mempertahankan hubungan feature ID → FR/NFR → AC → test → evidence; laporan fase menyatakan AC mana yang selesai dan mana yang masih menunggu dependency fase selanjutnya.

## 3. F0 — Baseline, kontrak, dan test harness

Dependensi: tidak ada. Requirement utama: FR-01–FR-17, NFR-01–NFR-13 sebagai kontrak target; gate mengikuti AC-24.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F0-01 | Inventaris implementasi saat ini, endpoint, schema, konfigurasi, dan perilaku; catat keputusan kompatibilitas/migrasi. | Setiap perilaku yang dipertahankan, diubah, atau dihentikan memiliki keputusan tertulis. Resolve/assignment manusia tidak masuk target. Baseline build/test aktual tersimpan, termasuk failure yang perlu diperbaiki. |
| F0-02 | Bekukan kontrak event, incident/episode, job, snapshot/text readiness, embedding profile, evidence, diagnosis, dan delivery; versi payload/API. | Contoh valid/invalid dapat diuji. Event-time, ID/idempotency, ownership data, deadline, dan pemisahan fakta/hipotesis dinyatakan eksplisit. |
| F0-03 | Harness PostgreSQL/pgvector, fixture repository, provider/channel stub terkontrol, clock/fault injection; jalur CI lokal. | Harness benar-benar dijalankan. Fixture mencakup dua repo, dua commit, monorepo, missing mapping, stack trace dan error infrastruktur. Fixture tidak memakai credential atau source privat nyata. |
| F0-04 | Matriks requirement → fitur → test; corpus diagnosis dengan expected evidence dan kondisi insufficient evidence. | Tetapkan kriteria penilaian/ambang sebelum evaluasi fitur; jangan mengubah expected agar sesuai output model. Setiap FR punya fase dan test owner. Dokumentasi rencana saja tidak meluluskan F0. |

Gate keluar: baseline terukur; harness lulus pada lingkungan tercatat; kontrak dan test plan direview independen. Defect baseline yang memengaruhi kontrak atau harness harus ditangani sebelum gate. Catat utang legacy lainnya secara eksplisit tanpa menyatakannya sudah diperbaiki.

## 4. F1 — Persistence, durable jobs, autentikasi, dan konfigurasi

Dependensi: F0 `PASSED`. Requirement utama: FR-09, FR-11, fondasi FR-14–FR-16; NFR-01–NFR-09.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F1-01 | Migrasi schema domain, event/checkpoint, analysis, jobs/dependencies, outbox/delivery; repository dan batas transaksi. | Upgrade fixture schema lama dan database kosong diuji. Rollback operasional/restore memiliki langkah yang dapat dijalankan. Insiden dan continuation tidak terpisah oleh crash window yang menyebabkan kehilangan pekerjaan. |
| F1-02 | Job claim, lease fencing, heartbeat, retry/backoff, deadline, cancellation, dependency reconciliation, failure terminal. | Dua worker tidak mengesahkan hasil conflicting; stale worker ditolak; crash sebelum/sesudah commit pulih; pekerjaan waiting berlanjut setelah restart; payload invalid tidak retry tanpa batas. |
| F1-03 | Konfigurasi tervalidasi, secret references, otorisasi administratif/ingestion, scope project/repository, audit dasar. | Akses unauthorized dan lintas scope ditolak; credential tidak keluar di API/log; konfigurasi tidak valid gagal jelas. Jangan hanya menguji middleware sementara repository query tidak dibatasi. |
| F1-04 | Queue/concurrency terpisah, metrik dasar, readiness, registry scheduler dan maintenance job. | Worker analysis lambat tidak memblokir commit event; status dependency gagal terlihat; registry mendeteksi jenis job tidak dikenal; clock terkontrol membuktikan deadline dan recovery. |

Gate keluar: pengujian transaksi dan crash menggunakan PostgreSQL nyata lulus; auth/scope enforcement dan migrasi direview; durable runner siap dipakai seluruh fase selanjutnya.

## 5. F2 — Pengambilan repository dan publikasi indeks teks atomik

Dependensi: F1 `PASSED`. Requirement utama: FR-05–FR-07, FR-11, FR-16; NFR-04, NFR-05, NFR-09.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F2-01 | Local acquisition dengan allowed roots, immutable capture, manifest/hash, batas ukuran, include/exclude dan redaction. | File berubah saat capture tidak dianggap commit production terverifikasi; symlink/path traversal keluar root ditolak; binary/secret fixture dikecualikan; snapshot dapat dibaca tanpa working tree asli. |
| F2-02 | Git resolve/fetch ke revision immutable, credential reference, sync manual/terjadwal, batas source yang diizinkan. | Branch bergerak setelah resolve tidak mengganti revision retry; commit hilang dilaporkan; fetch tidak mengeksekusi hook/kode repository; credential tidak muncul pada error/log. |
| F2-03 | Source blob/file storage, Go AST dan fallback line chunking, lexical/symbol index, job `code.publish_text` untuk publikasi text readiness atomik. | Baris dan teks benar pada fixture; file dihapus tidak masuk snapshot baru; kegagalan scan tidak menghapus indeks valid; pembacaan source/exact/text tersedia tanpa embedding. |
| F2-04 | Ensure snapshot, deduplikasi acquisition/index job, generation check, reuse hash, progres persisten. | Permintaan serentak revision sama berbagi pekerjaan; cancel satu subscriber tidak merusak subscriber lain; job revision lama tidak menimpa fallback baru; restart melanjutkan pekerjaan. |

Gate keluar: teks source benar dan immutable tersedia dari local maupun Git; pembacaan source berdasarkan path/baris serta query indeks symbol/text dibuktikan melalui storage/query harness internal sebelum model tersambung. Gate ini belum menyatakan retrieval API, fusion/ranking, atau evidence orchestration F3 selesai. Semua recovery dan atomic text publication tests lulus.

## 6. F3 — Embedding, hybrid retrieval, dan pemetaan versi

Dependensi: F2 `PASSED`. Requirement utama: FR-05–FR-08, FR-11, FR-14, FR-16, FR-17.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F3-01 | Embedding profile/provider port, batch jobs, reuse, job `code.publish_semantic`; readiness semantik terpisah dari `code.publish_text`. | Dimensi salah, NaN, partial response, timeout, dan pergantian profile ditangani; vector inkompatibel tidak dibandingkan. Kegagalan embedding tetap memungkinkan retrieval teks yang valid; semantic publication tidak memutasi source/text yang sudah dipublikasikan. |
| F3-02 | Service/repository/subdir binding, deployment metadata, revision pinning, fallback eksplisit dan historical snapshot selection. | Commit berbeda menghasilkan source sesuai commit; mapping hilang tidak memicu pencarian global; versi tidak diketahui diberi label; retired snapshot tetap dapat dipilih untuk versi historis yang sah. |
| F3-03 | Scoped path/line, symbol, lexical, vector ranking; fusion, dedup, hydration dan immutable evidence bundle; API pencarian untuk pemeriksaan. | Seluruh metode/hydration menaati scope sebelum ranking; evidence menunjuk teks/range aktual; no-match dibedakan dari database error; path build yang tidak terpetakan tidak menghasilkan tebakan baris. |
| F3-04 | Index wait deadline, log-only fallback, subscriber recovery dan bounded follow-up saat kode siap. | Deadline tidak menunggu selamanya; satu follow-up sesuai generation/policy; snapshot yang dipin tidak berubah saat branch bergeser; invalid evidence tidak diteruskan ke LLM. |

Gate keluar: corpus retrieval memenuhi ambang QA; fixture exact stack trace memiliki lokasi dan revision benar; negative cases tidak bocor lintas repository. Diagnosis LLM belum boleh menutupi retrieval yang gagal.

## 7. F4 — HTTP/Loki ingestion, deteksi, dan kebijakan alert

Dependensi: F3 `PASSED`. Requirement utama: FR-01–FR-04, FR-09, FR-11, FR-13–FR-16.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F4-01 | Adapter HTTP single/batch dan Loki polling, durable acceptance/checkpoint, filter dan reconnect. | Event accepted sudah durable; batch partial/rejected memiliki kontrak jelas; checkpoint tidak maju sebelum commit; overlap polling tidak menggandakan event; auth dan payload limit diuji. |
| F4-02 | JSON/plain-text normalization, bounded multiline/context capture, event-time/received-time, parser fallback dan redaction. | Stack trace terpecah tergabung dengan batas memori/waktu; malformed/oversized/late event memiliki hasil yang teramati; secret fixture tidak tersimpan/terkirim. |
| F4-03 | Fingerprint, event dedup versus occurrence count, otomatisasi episode, severity dan klasifikasi error. | Replay tidak menambah occurrence; error berbeda tetap terpisah; request ID/timestamp tidak memecah fingerprint; quiet episode tidak diklaim resolved; pemicu otomatis/manual/replay akurat. |
| F4-04 | Record-only, digest, immediate alert; exclusion/maintenance/suppression/cooldown; urgent intent tanpa menunggu LLM. | Policy precedence deterministik; timer persisten pulih setelah restart; suppression tetap menyimpan alasan; escalation/update mengikuti batas kebijakan; urgent intent tidak menunggu indeks atau model. |
| F4-05 | Per-service admission/budget/fairness, replay policy, coverage/lag/gap status. | Service bising tidak mengambil semua kapasitas; backlog/backpressure terlihat; replay lama tidak membanjiri notifikasi; collector terputus dibedakan dari workload tanpa error. |

Gate keluar: HTTP dan Loki menghasilkan event/episode/job/notification intent yang benar dalam integrasi database nyata, termasuk restart, replay, dan burst. Delivery eksternal baru disambungkan F5; intent tanpa delivery tidak diklaim sebagai notifikasi terkirim.

## 8. F5 — Diagnosis, tiga kanal notifikasi, dan preflight

Dependensi: F4 `PASSED`. Requirement utama: FR-08–FR-12, FR-14, FR-16, FR-17.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F5-01 | LLM port dan Ollama adapter, prompt/schema versioning, diagnosis terstruktur dan citation validator. | Respons invalid/citation palsu ditolak atau dibatasi sesuai kontrak; timeout dan token budget tidak memblokir urgent alert; model membedakan fakta, hipotesis dan keterbatasan; prompt injection tidak mengubah scope/tool/egress. |
| F5-02 | Kontrak solusi: investigasi, mitigasi, perbaikan permanen, risiko/prasyarat dan verifikasi; riwayat analisis sebagai hipotesis. | Output actionable untuk corpus tanpa mengklaim sudah diuji/solved. Error infra/no-code-match tetap menghasilkan keterbatasan dan investigasi spesifik. Diagnosis lama tidak dianggap solusi terkonfirmasi. |
| F5-03 | Adapter Discord, Telegram, Slack; routing, formatter, durable per-destination delivery, rate limit/retry dan update. | Satu kanal gagal tidak membatalkan lainnya; limit panjang/escaping/mention injection diuji; timeout-after-send ambiguity dilaporkan; key delivery menghindari duplikasi internal; retry tidak mengirim diagnosis superseded tanpa policy. |
| F5-04 | Dispatch-time egress authorization/revocation, payload redaction, provider/kanal allowlist. | Pencabutan akses saat job mengantre menghentikan egress; payload lama tidak bypass policy baru; unauthorized source text tidak keluar; credential tidak muncul di notifikasi. |
| F5-05 | Service preflight/support matrix dan operasi synthetic error test terpisah; operator melihat source/parser/mapping/revision/text/vector/provider/channel readiness. | Preflight read-only tidak mengirim pesan. Hasil menyebut dependency spesifik yang belum siap; embedding down tidak menyamarkan kesiapan teks. Untuk adapter F6 tampilkan belum tersedia sampai implementasinya diuji. Test notification eksplisit memakai tujuan uji yang dikonfigurasi dan diotorisasi. |

Gate keluar: alur HTTP/Loki → retrieval → diagnosis → masing-masing Discord/Telegram/Slack berhasil pada lingkungan uji terkontrol; model/provider real yang ditargetkan telah diuji selain stub; corpus memenuhi ambang QA. Pengiriman pesan uji hanya dilakukan setelah pengguna memberi instruksi eksplisit untuk tujuan tersebut; test yang belum diizinkan tetap `NOT_RUN`, bukan lulus.

## 9. F6 — Adapter Docker dan Kubernetes

Dependensi: F5 `PASSED`. Requirement utama: FR-01–FR-04, FR-12, FR-13, FR-15; NFR-04, NFR-07, NFR-08.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F6-01 | Docker discovery/filter, stdout/stderr streaming, identity/labels, reconnect dan pergantian container. | Fixture Docker nyata menghasilkan error hingga notifikasi; restart/recreate mengikuti target sesuai filter; duplicate/gap saat reconnect teramati; credential/akses daemon dibatasi sesuai kebutuhan adapter. |
| F6-02 | Kubernetes discovery namespace/labels/workload, container streams, pod replacement/reconnect dan RBAC minimum. | Cluster uji membuktikan pod rollover/multi-container; pod di luar scope tidak dibaca; permission denied tidak dianggap sehat; log rotation/reconnect tidak menghasilkan janji exactly-once palsu. |
| F6-03 | Preflight dan coverage untuk dua adapter; dukungan parser/runtime metadata serta lifecycle cancellation. | Source dimatikan menghentikan pembacaan dan melepas resource; loss/gap/last contact terlihat; quiet workload bukan bukti adapter sehat; runtime revision ikut mapping F3. |

Gate keluar: keempat sumber wajib sekarang memiliki E2E yang lulus pada lingkungan representatif; kontrak pipeline inti tidak berubah khusus untuk pod/container; limitations masing-masing source didokumentasikan.

## 10. F7 — Reliability, kinerja, keamanan, restore, dan rilis

Dependensi: F6 `PASSED`. Requirement utama: seluruh FR dan NFR, khususnya FR-11–FR-17.

| Feature ID | Pekerjaan dan deliverable | Acceptance dan pengujian bermakna |
|---|---|---|
| F7-01 | Fault campaign lintas pipeline, overload, fairness, observability serta monitoring Arsys dari luar prosesnya. | Crash/provider/DB outage dan reconnect tidak menghilangkan accepted event; error storm satu service tidak melumpuhkan service lain; failure Arsys diketahui tanpa bergantung pada pipeline diagnosis yang gagal. |
| F7-02 | Retention/GC, evidence integrity, backup/restore, migration rehearsal dan replay safeguards; RPO/RTO deployment dideklarasikan sesuai NFR-13. | Restore nyata mempertahankan state konsisten dan memenuhi RPO/RTO yang dicatat; expired/deleted evidence dilaporkan; snapshot pinned terlindungi atau keterbatasannya eksplisit; restore tidak otomatis mengirim banjir alert lama. |
| F7-03 | Benchmark ingestion/retrieval/diagnosis/delivery, cost/token budgets, evaluasi corpus final dan support matrix. | Target requirement diuji dengan hardware/corpus tercatat; latensi provider dilaporkan terpisah; retrieval/diagnosis dinilai terpisah; seluruh batas QA dipenuhi pada revision rilis. |
| F7-04 | Security regression, paket deployment, runbook onboarding/operasi/recovery dan release checklist. | Auth/scope/path traversal/secret leakage/egress revocation/injection cases lulus; konfigurasi default tervalidasi; seluruh fitur mandatory dan bug gate ditutup; reviewer independen menyetujui revision rilis. |

Gate keluar: tidak ada requirement wajib tanpa evidence; tidak ada test wajib `NOT_RUN` atau `BLOCKED`; seluruh gate fitur dan fase lengkap. Hasil ditulis sebagai angka/fakta yang terukur, bukan klaim umum bahwa semua solusi model pasti benar.

## 11. Ledger fase dan bukti

Status fase: `NOT_STARTED`, `IN_PROGRESS`, `QA`, `FIX_REQUIRED`, `REVIEW`, `BLOCKED`, atau `PASSED`. Status `PASSED` hanya diisi setelah gate tervalidasi. Ledger di bawah mencatat keadaan terbaru berdasarkan bukti yang ditautkan.

| Fase | Status | Revision diuji/review | Hasil QA | Hasil review | Bukti gate |
|---|---|---|---|---|---|
| F0 | PASSED | baseline `ac99e1e`; target worktree identity in `docs/qa/F0/initial/qa-final.md` | PASS (`qa-final.md`) | PASS (`review-final.md`) | `docs/f0/`; `docs/contracts/`; `docs/qa/F0/initial/`; `logs/harness/` |
| F1 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |
| F2 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |
| F3 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |
| F4 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |
| F5 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |
| F6 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |
| F7 | NOT_STARTED | — | NOT_RUN | NOT_RUN | — |

Gunakan struktur bukti yang ditetapkan [QA_STRATEGY.md](QA_STRATEGY.md): `docs/qa/<fase>/<run-id>/`, atau artifact CI yang ditautkan dari gate report. Path tersebut adalah target artefak; dokumen ini tidak menyatakan folder/hasil sudah dibuat. Setiap feature ID harus memiliki requirement mapping, revision/content hash, implementer, QA, reviewer, test command/environment, expected/actual, defect/retest, dan keputusan gate. Catat commit beserta worktree manifest; jika belum ada Git revision, simpan manifest hash file yang diuji agar review tidak menunjuk keadaan workspace yang berubah.

Template record gate, belum merupakan hasil:

```yaml
phase: F0
feature: F0-01
status: NOT_STARTED
requirements: []
revision_or_manifest: null
implementer: null
qa_reviewer: null
code_reviewer: null
test_evidence: []
defects: []
retest_evidence: []
review_findings: []
gate_decision: null
```

Hasil test harus berasal dari command/tool yang benar-benar dijalankan. Jangan mengisi template dengan `PASS` untuk pemeriksaan yang hanya direncanakan. Ketika fase dihentikan oleh dependency eksternal, laporkan feature ID, test yang belum dapat dijalankan, dan prasyarat konkret; fase berikutnya tetap belum dimulai.

## 12. Backlog setelah rilis wajib

- Bounded evidence expansion tambahan, call graph lebih luas, LLM reranker, dan diagnosis lintas service. Retrieval satu service tetap dapat mencakup beberapa repository yang secara eksplisit dipetakan; ini bukan diagnosis lintas service.
- Parser AST bahasa tambahan, source map, adapter sumber/kanal baru, webhook Git, dan optimasi approximate vector index berdasarkan benchmark.
- Dashboard atau integrasi tiket hanya setelah kebutuhan baru disepakati. Workflow penyelesaian manusia dan auto-remediation tetap di luar scope yang disetujui.

Backlog ini tidak mengurangi kewajiban empat sumber log, tiga kanal notifikasi, local/Git acquisition, dan pgvector dalam F0–F7.

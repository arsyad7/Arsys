# Arsitektur Arsys

Status: baseline desain v2 untuk refactor setelah penetapan scope pengguna 10 Oktober 2026; belum merupakan dokumentasi fitur yang sudah diimplementasikan.

Requirement: [REFACTOR_REQUIREMENTS.md](REFACTOR_REQUIREMENTS.md). Detail job mengambil repository, indexing, dan retrieval: [CODEBASE_JOBS.md](CODEBASE_JOBS.md).

Pelaksanaan mengikuti [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) dan gerbang [QA_STRATEGY.md](QA_STRATEGY.md). Arsys berhenti pada alert, diagnosis/solusi, dan notifikasi. Manusia menangani masalah di luar produk; tidak ada assignment, acknowledge, resolve workflow, feedback pengguna, atau auto-remediation pada API baru.

## 1. Keputusan inti

Arsys dibangun sebagai **backend Go modular dengan worker asynchronous dan PostgreSQL sebagai penyimpanan state sekaligus antrean awal**. pgvector menyimpan embedding kode. Source code yang dapat dibaca kembali disimpan sebagai teks versi tertentu; embedding saja tidak cukup untuk menjelaskan error.

Ada dua pipeline independen:

1. **Pipeline codebase:** ambil source → bekukan revision → parse/chunk → publikasikan source/text lengkap → embedding dan publikasi semantic index terpisah.
2. **Pipeline insiden:** terima log → deteksi/group error → tentukan versi kode → retrieve dan baca bukti → diagnosis LLM → notifikasi.

Mengambil repository dari Git/mount adalah `repository.sync`; mencari dan membaca potongan kode untuk sebuah error adalah `code.retrieve`. Kedua proses memiliki job, output, dan retry yang berbeda. Satu error tidak mengakibatkan clone dan embedding ulang seluruh repository.

| Keputusan | Alasan dan konsekuensi |
|---|---|
| Go modular monolith pada deployment awal | Mempertahankan stack proyek dan transaksi lokal. API, collector, dan worker dapat dijalankan sebagai role berbeda dari binary yang sama. |
| PostgreSQL untuk data dan durable jobs | Menghindari kewajiban broker tambahan; transaksi mencakup state dan pekerjaan lanjutannya. Pertumbuhan antrean harus dipantau. |
| pgvector + pencarian path/simbol/teks | Error sering memiliki petunjuk deterministik yang lebih spesifik daripada similarity embedding. |
| Source/text snapshot dan semantic index immutable dengan pin per analisis | Diagnosis tetap menunjuk teks/profile yang sama. Source/text siap dapat dipakai sebelum embedding selesai. Metadata availability/policy dapat berubah tanpa mengubah isi artifact. |
| Teks file/chunk persisten di PostgreSQL pada versi awal | Retrieval tidak tergantung checkout lokal worker atau ketersediaan Git server saat insiden. Backend blob storage dapat diganti kemudian. |
| Provider eksternal berada di adapter | Integrasi Docker, Kubernetes, Loki, Ollama, Git, dan kanal notifikasi tidak masuk ke model domain. |
| At-least-once dengan idempotency internal | Job dapat dipulihkan setelah crash. Panggilan eksternal yang timeout mungkin diulang; tidak menjanjikan exactly-once delivery. |
| Konfigurasi statis tervalidasi + API operasional | File mendefinisikan koneksi/routing; API memicu sync, mendaftarkan deployment, ingestion log, dan mengelola insiden. Credential hanya berupa referensi secret. |

## 2. Komponen dan batas tanggung jawab

```mermaid
flowchart TB
    subgraph Inputs[Sumber]
        Logs[Docker / Kubernetes / Loki / HTTP]
        Code[Git / local mount]
        Deploy[Deployment metadata dari CI atau operator]
    end
    subgraph Arsys[Arsys Go]
        API[Control API]
        Collector[Collector dan durable inbox]
        Detection[Normalisasi / deteksi / grouping]
        Sync[Repository sync worker]
        Index[Code index worker]
        Retrieval[Code retrieval worker]
        Diagnosis[LLM diagnosis worker]
        Delivery[Notification worker]
        Scheduler[Scheduler / dependency resolver / lease recovery]
    end
    DB[(PostgreSQL + pgvector)]
    Models[Embedding dan LLM provider]
    Channels[Discord / Telegram / Slack]
    Logs --> Collector
    Collector --> Detection
    Code --> Sync
    Deploy --> API
    Sync --> Index
    Detection --> Retrieval
    Retrieval --> Diagnosis
    Diagnosis --> Delivery
    Delivery --> Channels
    Index --> Models
    Retrieval --> Models
    Diagnosis --> Models
    API --> DB
    Collector --> DB
    Detection --> DB
    Sync --> DB
    Index --> DB
    Retrieval --> DB
    Diagnosis --> DB
    Delivery --> DB
    Scheduler --> DB
```

Panah antarkerja pada diagram adalah dependensi logis. Pemindahan pekerjaan dilakukan melalui transaksi database dan job persisten, bukan pemanggilan berantai dalam satu HTTP request.

| Modul | Memiliki tanggung jawab | Tidak memiliki tanggung jawab |
|---|---|---|
| `ingestion` | Source ownership, checkpoint, inbox, normalisasi, redaction, bounded context | Menjalankan LLM |
| `incidents` | Fingerprint, occurrence, episode active/quiet, generation analisis | Penanganan/penyelesaian manusia atau query langsung ke Docker/Loki |
| `codebase` | Repository, revision, snapshot, chunk, embedding, retrieval evidence | Menentukan severity insiden |
| `diagnosis` | Prompt, provider LLM, validasi hasil/citation, riwayat analisis | Mengubah file atau mengeksekusi saran |
| `notifications` | Alert policy, routing, suppression/digest, template, cooldown, delivery per tujuan | Mencari source code atau melacak respons manusia |
| `jobs` | Claim, lease, retry, dependency, cancellation, recovery | Logika diagnosis |
| `deployment` | Service binding dan runtime release → revision | Menganggap branch terbaru sama dengan deployment |

## 3. Deployment awal dan evolusi

Role executable yang ditargetkan:

```text
arsys serve --roles=api,collector,worker,scheduler
arsys serve --roles=api
arsys serve --roles=collector
arsys serve --roles=worker --queues=repository,index
arsys serve --roles=worker --queues=detection,retrieval,analysis,notification
arsys serve --roles=scheduler
```

Command di atas adalah kontrak target, belum tersedia. Deployment awal dapat memakai satu proses dengan pool concurrency terpisah. Jika beban meningkat, pisahkan role tanpa mengubah bentuk event atau job.

Database menjadi shared durable state. Cache Git/checkouts bersifat lokal dan dapat dibangun ulang. Worker retrieval membaca source dari database, sehingga tidak perlu mount cache milik indexer.

Collector membutuhkan akses jaringan/izin ke sumbernya. Untuk jaringan berbeda, agent eksternal dapat mengirim melalui HTTP ingestion. Setiap collector mengambil lease per source/stream; hanya pemilik lease yang boleh memajukan checkpoint. API menerima batch dengan backpressure eksplisit.

Embedding untuk ingestion dibatasi terpisah dari embedding query insiden. Terapkan prioritas/reservasi kapasitas provider agar indexing besar tidak menghabiskan semua slot. Worker notifikasi tidak berbagi pool dengan LLM.

## 4. Log menjadi insiden

1. Adapter membaca event dengan identitas source dan posisi pembacaan jika tersedia. Collector menerapkan batas payload dan redaction awal sebelum penyimpanan.
2. Transaksi menyimpan event/batch di `log_inbox`, memajukan checkpoint yang aman, dan menjadwalkan `log.process`. HTTP baru mengembalikan penerimaan setelah commit.
3. Worker menyusun multiline event dari inbox persisten, melakukan normalisasi dan redaction ulang, lalu menjalankan rule deteksi. Timeout multiline menutup event parsial dengan flag; restart tidak membuang fragmen yang sudah diterima.
4. Worker menjaga konteks sebelum/sesudah dari inbox dengan window terbatas. Event nonerror memiliki retention pendek dan dibersihkan setelah lewat window serta tidak dibutuhkan pekerjaan tertunda.
5. Dalam transaksi, worker menambahkan relasi event-ke-insiden secara unik, memperbarui occurrence hanya untuk event baru, serta menjadwalkan `incident.prepare` jika dibutuhkan.
6. Error pertama membuat analisis generation baru. Error berulang digabung sampai kebijakan reanalysis terpenuhi. Tidak ada satu job LLM untuk setiap baris log.

Fingerprint menyertakan project, service, environment, exception/error class, serta pesan/stack frame yang dinormalisasi. Runtime instance disimpan sebagai occurrence metadata, sehingga pergantian pod tidak otomatis membuat insiden baru. Deployment revision menjadi konteks generation; perubahan deployment dapat memicu analisis ulang. Episode `quiet` setelah inactivity hanya berarti tidak ada kejadian baru yang diamati; tidak pernah berarti resolved atau aplikasi sudah sehat.

Transaksi deteksi mengevaluasi alert policy terpin versinya dan, bila urgent, membuat delivery intent segera bersama perubahan episode. Jalur tersebut tidak memiliki dependency codebase, embedding, atau LLM. Maintenance/suppression, counter per route, digest window, dan urutan notifikasi disimpan durable.

Jika service tidak dapat diidentifikasi, event tetap tersimpan dalam bucket unmapped dengan identitas sumber. Event tersebut tidak boleh memakai codebase service lain. Mapping yang ditambahkan kemudian dapat memicu analisis ulang.

**Batas deduplikasi:** HTTP memakai event ID unik dalam source; Loki/stream memakai cursor/identitas yang disediakan adapter. Jika sumber hanya memberikan timestamp dan teks, gunakan identitas stream + timestamp + ordinal yang stabil bila tersedia. Deduplikasi pada sumber tanpa ID/cursor stabil bersifat best effort dan dilaporkan; hash pesan saja tidak cukup karena error identik dapat benar-benar berulang. Satu stream sebaiknya hanya memiliki satu jalur ingestion otoritatif untuk mencegah duplikasi Docker langsung dan Loki.

## 5. Mapping versi dan orchestration analisis

Identitas kode dipilih dengan urutan berikut:

1. Runtime image digest/release dipetakan ke deployment record dari principal berizin yang berisi commit atau snapshot per repository. Identitas config/build/dependency nonrahasia dicatat bila tersedia; scope tidak boleh ditentukan pesan log bebas.
2. Metadata commit tepercaya dari sumber terkonfigurasi dipakai setelah validasi terhadap repository binding.
3. Jika versi tidak diketahui, pin source/text snapshot fallback terakhir yang siap dan available dari binding tersebut dan beri status `version_unverified`. Semantic index dipin terpisah bila siap.
4. Jika commit diketahui tetapi source/text belum tersedia, buat/join acquisition/text-index job untuk commit itu. Jika source/text sudah siap, lanjutkan exact/symbol/text tanpa menunggu semantic index. Default tidak diam-diam menggantinya dengan branch terbaru.
5. Jika mapping tidak tersedia, lanjutkan dengan bukti log dan status `mapping_missing`.

Pada rolling deployment, beberapa release aktif dapat hidup bersamaan. Pemilihan berdasarkan metadata occurrence, bukan satu field `current_commit` global. Jika satu generation berisi beberapa versi, pilih event representatif dan scope per versi yang jelas; jangan mencampur bukti kode antarversi dalam satu klaim.

```mermaid
sequenceDiagram
    participant D as Detection worker
    participant Q as PostgreSQL jobs
    participant P as Prepare worker
    participant I as Codebase pipeline
    participant R as Retrieval worker
    participant L as Diagnosis worker
    participant N as Notification worker
    D->>Q: Commit episode + urgent delivery atau fallback timer + prepare job
    Q->>P: Claim incident.prepare
    P->>Q: Pin mapping, release, dan generation
    alt Source/text snapshot siap
        P->>Q: Persist analysis scope + code.retrieve
    else Revision diketahui, indeks belum siap
        P->>Q: Attach dependency + deadline
        P->>I: Ensure sync/index melalui durable job
        I->>Q: Publish source/text + satisfy dependency
        Q->>R: Wake retrieval tanpa menunggu embedding
    end
    R->>Q: Persist evidence bundle + analysis.generate
    Q->>L: Claim analysis.generate
    L->>Q: Persist diagnosis + deliveries secara atomik
    Q->>N: Send per destination
```

Deadline menunggu source/text default 30 detik, dapat dikonfigurasi. Setelah deadline, generation tersebut dapat berjalan dengan bukti log saja dan `index_pending`. Jika source/text selesai kemudian, dependency subscriber meminta generation baru satu kali untuk pasangan episode/snapshot itu dalam budget. Semantic index yang selesai belakangan tidak otomatis membuat analisis tambahan secara default. Generation yang sudah berjalan tidak diganti evidence-nya.

Alert urgent dijadwalkan segera setelah durable detection. Untuk kelas nonurgent yang menunggu diagnosis, timer fallback default 60 detik sejak episode baru membuat notifikasi `analysis_pending` atau alasan gagal jika hasil belum tersedia. Routing mengunci state notifikasi episode/destination dan memeriksa hasil terbaru sehingga diagnosis dan timer yang bersamaan tidak membuat pemberitahuan pending setelah hasil final. LLM tidak boleh menaikkan urgency berdasarkan confidence saja.

## 6. Penyimpanan data dan invariant

Semua tabel domain memiliki ID stabil, waktu pencatatan, dan scope project bila relevan. ID di API tidak menjadi pengganti pemeriksaan otorisasi. Struktur berikut adalah logical schema; DDL akan dibuat dalam tahap implementasi.

| Kelompok/tabel | Kolom inti atau hubungan |
|---|---|
| `projects`, `services`, `environments` | Identitas domain dan scope akses. |
| `log_sources`, `source_leases`, `source_checkpoints` | Adapter/config version, owner/fencing token, cursor per stream. |
| `log_inbox` | Source event key, payload tersamarkan, waktu, metadata, status pemrosesan. Unique `(source_id, event_key)`. |
| `incidents`, `incident_events` | Fingerprint, episode active/quiet, occurrence, event-time; unique relasi event-ke-episode. Tidak ada state human resolution baru. |
| `repositories`, `service_repository_bindings` | Provider, locator, secret reference, subdir, path mapping, fallback snapshot pointer. |
| `deployments`, `deployment_repositories` | Project/service/environment + release/digest → daftar repository dan revision. Simpan history. |
| `repository_revisions`, `source_files`, `source_blobs` | Source immutable, manifest, path, hash, teks yang telah disaring. Detail di CODEBASE_JOBS. |
| `code_snapshots`, `code_chunks`, `semantic_indexes`, `chunk_embeddings` | Source/text snapshot terpisah dari semantic index per profile; file/line/symbol dan vectors yang dipin. |
| `embedding_profiles` | Provider/model digest atau explicit revision, dimensi, preprocessing version. Tag model mutable tidak cukup untuk reproducibility. |
| `analyses`, `analysis_scopes` | Episode generation, event selection, release, text snapshot IDs + nullable semantic index IDs, status bukti dan model/prompt version. Unique `(incident_id, generation)`. |
| `evidence_bundles`, `evidence_items` | Bukti immutable: teks, hash, source ID, snapshot/file/lines, metode dan rank retrieval. |
| `jobs`, `job_dependencies`, `job_attempts` | Queue, key, payload schema version, parent/child, progress, retry/lease, error history. |
| `alert_policies`, `notification_routes`, `notification_windows`, `notification_deliveries` | Policy/routing version, expiry suppression, counter/digest, tujuan, sequence notifikasi numerik, analysis generation, payload/status/provider message ID. |
| `audit_events` | Perubahan konfigurasi/policy, replay, reindex, revocation, dan aktor. Tidak menyimpan secret atau workflow resolution manusia. |

Invariant wajib:

- Source/text snapshot yang ready dan semantic index yang ready memiliki konten immutable. Parser/capture policy berubah menghasilkan text snapshot baru; profile embedding berubah menghasilkan semantic index baru untuk text snapshot yang sama.
- Pemilihan memeriksa tiga dimensi: integritas/kesiapan artifact, default selection per binding, serta availability/policy. `retired` hanya berarti tidak dipilih sebagai fallback default; explicit historical revision yang valid/available tetap dapat dipilih scope baru. `revoked/purged/invalid` selalu ditolak.
- `analysis_scopes` mempin text snapshot dan optional semantic index yang siap saat retrieval. Semantic completion tidak mengubah pin atau evidence lama. Revocation tetap mengalahkan pin dan immutable metadata historis.
- `source_revision`, `code_snapshot` (text), dan `semantic_index` berbeda; mapping versi source tidak dipengaruhi pergantian model embedding.
- Pointer fallback hanya boleh diperbarui request dengan `promotion_intent=default_ref` dari sync ref default terkonfigurasi atau perubahan default oleh admin berizin. Incident on-demand, explicit historical sync, dan deployment pre-index memakai `promotion_intent=none`, walaupun request itu lebih baru. Update default memeriksa binding/ref yang diizinkan dan compare-and-swap `expected_binding_version`; publication artifact tetap boleh sukses ketika promosi ditolak. CAS saja tidak menentukan apakah request berhak mempromosikan revision.
- Hasil lama disimpan sebagai history; `latest_analysis` diperbarui hanya bila generation lebih baru. Delivery analisis lama yang belum terkirim dapat disupersede.
- Update episode + alert policy state + enqueue, publish text/semantic artifact + wake dependencies masing-masing, dan hasil diagnosis + delivery intent memiliki transaksi atomik.
- Hapus snapshot hanya jika tidak dipin job aktif/deployment/retention. Simpan evidence yang diperlukan untuk audit; GC tidak menghapus versi yang masih dipakai.

## 7. Job runtime dan transaksi

Queue: `detection`, `repository`, `index`, `retrieval`, `analysis`, `notification`, dan `maintenance`. Satu tabel jobs boleh dipakai dengan index `(queue, status, run_after, priority)`; pool worker mengambil queue yang dikonfigurasi.

State job: `queued → running → succeeded`; kegagalan transient menjadi `retry_wait`, dependency menjadi `waiting`, batas retry menjadi `failed`, dan pembatalan menjadi `cancelled`. Lease kedaluwarsa menjadwalkan kembali job dengan fencing token baru. Job progress bukan state insiden.

Worker mengambil job dengan transaksi singkat dan row lock. `SKIP LOCKED` memungkinkan konsumen antrean melewati pekerjaan yang sedang dikunci; mekanisme ini hanya digunakan untuk claim, bukan untuk membuat view data bisnis yang konsisten. [PostgreSQL SELECT](https://www.postgresql.org/docs/16/sql-select.html#SQL-FOR-UPDATE-SHARE)

Contoh bentuk claim yang akan diimplementasikan:

```sql
WITH candidate AS (
    SELECT id FROM jobs
    WHERE queue = $1
      AND status IN ('queued', 'retry_wait')
      AND run_after <= now()
    ORDER BY priority DESC, run_after, id
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
UPDATE jobs j
SET status = 'running', lease_owner = $2,
    lease_until = now() + interval '60 seconds',
    lease_token = lease_token + 1, attempts = attempts + 1
FROM candidate c
WHERE j.id = c.id
RETURNING j.*;
```

Lease default 60 detik dengan heartbeat 15 detik; timeout kerja/provider terpisah. Setiap transaksi hasil memeriksa `job_id`, owner, token, dan lease yang masih berlaku sebelum menulis efek domain atau enqueue job berikutnya. Pemeriksaan hanya saat acknowledge tidak cukup. Worker kehilangan lease membatalkan konteks kerja; hasil provider dari attempt lama tidak boleh dipublikasikan.

Panggilan jaringan dilakukan di luar transaksi. Setelah respons datang, lakukan transaksi hasil dengan fence. External send tidak dapat dibatalkan secara pasti setelah diterima provider, sehingga delivery mencatat kondisi ambiguous bila timeout terjadi.

Default retry awal: maksimum 5 attempt untuk error transient, exponential backoff dengan jitter mulai 5 detik sampai 5 menit; hormati `Retry-After`. Error konfigurasi/auth/schema yang tidak dapat dipulihkan otomatis masuk failed. Parameter ini adalah nilai awal desain, bukan batas provider.

Generation menyimpan `created_at` dan `deadline_at=created_at+180s` secara immutable ketika transaksi pertama membuat generation. Waktu antrean, prepare, menunggu source/text, retrieval, provider calls, repair, dan retry-backoff semuanya mengonsumsi deadline itu. Setiap claim/call memakai `min(stage_timeout, remaining_generation_time)`; tidak membuat timer baru saat retry/restart. Setelah expired, jangan mulai retry baru; simpan outcome terbatas/deferred/failed dan biarkan notifikasi berjalan. Maksimum 3 panggilan adalah batas **LLM generate/repair** per generation; query embedding memiliki counter/budget provider terpisah tetapi deadline generation sama. Timer notifikasi 60s dan urgent delivery tidak bergantung pada deadline diagnosis.

`job_dependencies` dan unique job key membuat banyak insiden dapat menunggu satu indexing job. Dependency resolver memeriksa ready/failed/deadline dari state persisten; tidak menahan goroutine tidur, transaksi, atau koneksi DB. Scheduler melakukan recovery berkala; notifikasi in-process hanya optimasi untuk membangunkan worker.

## 8. LLM dan validasi bukti

`analysis.generate` menerima `analysis_id` dan `evidence_bundle_id`, bukan path checkout dan tidak melakukan clone. Prompt disusun dari bundle dengan batas token dan pemisahan instruksi dari data log/kode.

Output target (field action disederhanakan untuk contoh):

```json
{
  "summary": "Permintaan checkout gagal saat membaca respons payment",
  "category": "application",
  "hypotheses": [{
    "cause": "Objek respons mungkin nil setelah panggilan dependency gagal",
    "evidence_ids": ["log-1", "code-1"],
    "confidence": "medium"
  }],
  "known_impact": "Request pada log berakhir dengan error",
  "diagnostic_steps": ["Periksa error return sebelum mengakses respons"],
  "temporary_mitigation": [],
  "proposed_fixes": [{
    "description": "Tambahkan penanganan error sebelum dereference",
    "evidence_ids": ["code-1"],
    "risk": "changes_state",
    "preconditions": ["Verifikasi behavior fungsi dependency"],
    "rollback_note": "Kembalikan perubahan jika regression test gagal"
  }],
  "verification_steps": ["Reproduksi dengan dependency mengembalikan error"],
  "missing_information": ["Respons dependency untuk request tersebut"]
}
```

Server merender lokasi file/baris dari evidence ID. LLM tidak menjadi sumber otoritatif nomor baris atau URL. Validator memeriksa schema, ID evidence, batas field, dan scope; validasi referensi tidak membuktikan dugaan akar masalah benar. Respons invalid mendapat satu repair attempt dalam budget job, lalu mengikuti kebijakan kegagalan yang terbatas.

LLM tidak memiliki tool untuk menjalankan command atau menulis repository. Kegagalan/timeout menyimpan status analysis failed dan memicu fallback notification. Evaluasi kualitas dilakukan pada corpus error yang memiliki jawaban acuan.

Tidak ada workflow feedback/resolution manusia dalam produk. History analisis digunakan untuk audit dan dedupe; retrieval otomatis saran LLM terdahulu sebagai solusi terkonfirmasi dinonaktifkan. Data ground truth untuk QA disimpan terpisah dari histori keluaran model.

## 9. Notifikasi

Deteksi urgent, timer/digest, eskalasi, dan diagnosis commit dapat membuat delivery intent untuk destination hasil routing. Unique key adalah `(incident_id, notification_revision, destination_id)`, dengan `notification_revision` angka monoton yang dialokasikan transaksional. `kind` (`error_detected`, `analysis_available`, `escalated`, `digest`) dan `analysis_generation` adalah field terpisah; kind saja tidak menjadi idempotency key. Worker mengirim payload immutable yang sudah disamarkan dan diformat sesuai kanal setelah memeriksa policy egress saat ini.

Cooldown ditentukan per episode/destination. Diagnosis pertama yang tersedia setelah pending alert dan eskalasi severity boleh melewati cooldown episode, tetapi tetap mengikuti maintenance/suppression, budget destination, current egress policy, dan rate limit provider. Update berulang lainnya masuk cooldown/digest. Sebelum kirim, worker memeriksa superseded/pending state agar pesan lama tidak menimpa hasil terbaru. Jika provider mendukung update message dan message ID tersedia, adapter boleh memperbarui pesan; fallback adalah pesan baru dengan ID episode yang sama. Status sent tidak berarti dibaca atau masalah telah ditangani. Tidak ada tombol acknowledge/resolve baru dalam scope rilis ini.

Pesan memuat summary, service/environment, occurrence, severity, status versi kode, diagnosis, langkah solusi/verifikasi, serta referensi kode. Secret, mention massal, dan formatting yang berasal dari log tidak boleh diteruskan tanpa sanitasi.

## 10. Kontrak API target

Gunakan `/api/v1` untuk kontrak baru. Semua operasi memeriksa project scope; role admin mengelola policy/config, operator dapat melakukan sync/reanalysis/replay yang diizinkan, viewer membaca hasil sesuai scope, dan ingestion principal hanya menulis event untuk source yang terikat. File konfigurasi tervalidasi menyediakan koneksi source/repository/provider/channel. Register/enable/disable sumber dilakukan melalui file + restart tervalidasi pada rilis pertama, tanpa API CRUD konfigurasi. Config generation direkonsiliasi sebelum collector aktif; akses source yang dinonaktifkan dicabut saat apply, dan current-policy epoch dipakai worker untuk enforcement.

| Endpoint target | Perilaku |
|---|---|
| `POST /api/v1/log-events` | Terima event/batch dengan source-scoped event IDs; respons accepted setelah durable commit. |
| `POST /api/v1/deployments` | Daftarkan release/digest dan commit per repository; dapat memicu pre-index melalui job. |
| `POST /api/v1/repositories/:id/sync` | Jadwalkan acquisition/index untuk ref/revision yang diizinkan. Return 202 + job/status URL. |
| `GET /api/v1/repositories/:id/snapshots` | Status revision/index dan alasan snapshot belum siap. |
| `POST /api/v1/code-search` | Buat retrieval request scoped untuk debugging/manual search; return 202 + retrieval/job ID. Tidak memicu LLM. |
| `GET /api/v1/retrievals/:id` | Hasil evidence/ranking dan status mismatch atau no-match. |
| `GET /api/v1/jobs/:id` | State, stage, progres, child jobs, dan sanitized last error. |
| `POST /api/v1/jobs/:id/retry` | Retry terkontrol job gagal; tetap gunakan output/dependency idempotent. |
| `POST /api/v1/jobs/:id/cancel` | Batalkan request/subscriber; shared dependency hanya dibatalkan jika tidak dibutuhkan pemakai lain. |
| `GET /api/v1/incidents` dan `GET /api/v1/incidents/:id` | Daftar/filter/detail episode error, analisis, bukti, dan delivery history; tidak ada status resolution manusia baru. |
| `POST /api/v1/incidents/:id/analyze` | Jadwalkan generation baru, dapat menyebut snapshot tertentu yang diizinkan. |
| `GET /api/v1/services/:id/status` | Readiness per kemampuan, last source contact, coverage, queue lag, dan alasan degraded. |
| `POST /api/v1/services/:id/preflight` | Pemeriksaan kemampuan tanpa mengirim pesan atau memicu synthetic event. |
| `POST /api/v1/services/:id/test-alert` | Uji synthetic error/notifikasi eksplisit oleh operator ke destination test yang diizinkan; ID/idempotency terpisah dari error produksi. |
| `GET /api/v1/health` dan `GET /api/v1/readiness` | Proses hidup versus kemampuan menerima pekerjaan; status provider terpisah. |

API mutasi menerima idempotency key dalam scope principal/project/operation dan menyimpan request hash; penggunaan ulang key dengan body berbeda ditolak. Payload tidak boleh menentukan raw filesystem path/remote URL baru di luar repository yang terdaftar.

Endpoint lama dipertahankan melalui compatibility handler selama migrasi jika masih berada dalam scope. Resolve lama hanya legacy compatibility selama periode transisi dan tidak mengubah keputusan analisis/alert baru; API v1 tidak menyediakannya. Saat cutover yang terdokumentasi, route lama mengembalikan 410 dengan penjelasan scope baru. Perubahan sinkron ke asynchronous atau bentuk respons tidak dianggap kompatibel secara otomatis; dokumentasikan deprecation dan uji kontraknya.

## 11. Struktur kode target

```text
cmd/arsys/                       # CLI dan role startup
internal/bootstrap/              # wiring dan lifecycle proses
internal/domain/                 # entity/value object/invariant
internal/application/
  ingestion/ incidents/ deployment/
  codebase/ diagnosis/ notifications/
internal/ports/                  # kontrak yang dipakai application
internal/adapters/
  logsource/docker/ kubernetes/ loki/
  repositorysource/local/ git/
  codeparser/golang/ lines/
  embedding/ollama/ llm/ollama/
  notifier/discord/ telegram/ slack/
  persistence/postgres/
internal/jobs/                   # registry, worker, leases, dependencies
internal/transport/http/          # handler/auth/validation
internal/config/
migrations/
testdata/                        # source/log/error corpus
docs/
```

Dependency mengarah dari adapter/transport ke application/domain. Domain tidak mengimpor Echo, SDK Docker/Kubernetes, HTTP provider, atau pgx. Unit of work PostgreSQL menawarkan transaksi lintas incident/job/delivery; repository interface yang terpisah tidak boleh memaksa beberapa commit untuk satu invariant.

## 12. Keamanan, operasi, dan pengujian

- Source/repository roots dan remote hosts berasal dari konfigurasi administrator. Secret references di-resolve saat pemakaian, tidak disalin ke payload job.
- File repository adalah data: jangan menjalankan build, hook, script, submodule command, atau package install untuk indexing. Cache acquisition memiliki izin terbatas dan tidak disajikan melalui API.
- Validasi symlink/path traversal, ukuran file/repository, encoding, dan data sensitif sebelum mempersistenkan source untuk retrieval. Redaction mempertahankan jumlah baris dan sintaks bila memungkinkan; parser boleh memakai data mentah hanya dalam memori acquisition terbatas untuk metadata nonsensitif, lalu menyimpan teks tersamarkan. Parse failure akibat sanitasi memakai fallback blok berlabel coverage; jangan mempersistenkan raw source demi mempertahankan AST.
- Data log/kode yang dikirim ke model eksternal mengikuti kebijakan project. Penggunaan provider lokal tidak otomatis membuat seluruh pipeline bebas risiko kebocoran.
- Metrik per stage mencakup lag inbox, queue age/depth, lease recovery, gap sumber, indeks siap/gagal, no-match, version mismatch, durasi dan token LLM, serta delivery retry.
- Test transaksi menjalankan crash/retry pada batas commit; test retrieval memverifikasi service/revision isolation dan citation; test adapter menggunakan fixture/protocol stub; integration test memakai PostgreSQL + pgvector nyata.
- Release gate mengacu pada AC-01 sampai AC-24 di requirement, kasus acquisition/retrieval, serta matriks [QA_STRATEGY.md](QA_STRATEGY.md). Artifact test/review harus menunjuk revisi perubahan yang sama.

## 13. Urutan implementasi dan migrasi

Urutan fase F0–F7 pada [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) adalah satu-satunya urutan implementasi authoritative. Setiap fase memerlukan implementasi, QA/fix/retest, dan code review/fix/retest/re-review sebelum fase berikutnya dimulai. Pemeriksaan dokumen ini belum merupakan test aplikasi atau gate fase yang lulus.

Migrasi memakai tool migrasi versioned yang menjalankan hanya arah yang dipilih; jangan mount campuran script `.up.sql` dan `.down.sql` sebagai bootstrap umum. Buat backup sebelum migrasi data operasional. Import data lama sebagai `legacy_unverified`; vektor tanpa identitas model terverifikasi tidak otomatis masuk indeks baru. Legacy chunks tetap dapat dibaca untuk history, sedangkan repository direindex untuk retrieval baru.

Rollback aplikasi mempertahankan tabel lama selama periode transisi. Penulisan insiden baru hanya satu pipeline otoritatif; shadow evaluation boleh berjalan tanpa notifikasi dan tanpa menggandakan insiden. Compatibility API, data migration, serta rollback perlu diuji sebelum schema lama dihapus.

## 14. Rujukan teknis

- Antrean row-lock dan batas `SKIP LOCKED` mengikuti [dokumentasi PostgreSQL 16](https://www.postgresql.org/docs/16/sql-select.html#SQL-FOR-UPDATE-SHARE).
- Pilihan exact/approximate vector search, cosine operator, dan filtering mengacu pada [dokumentasi pgvector](https://github.com/pgvector/pgvector#querying). Detail penggunaannya ada pada desain retrieval.

Nilai timeout, concurrency, budget retrieval, dan ukuran batch dalam dokumen adalah default desain awal yang harus divalidasi melalui benchmark; tidak merupakan klaim kapasitas produksi.

## 15. Registry pekerjaan dan tugas scheduler

Satu registry implementasi harus berisi type, payload schema version, queue, input contract, dedupe key, timeout, retry classification, cancellation behavior, dan handler. Payload tidak mengandung credential/raw code; hanya IDs serta batas/version input. Penambahan type memerlukan test dispatch/schema dan penanganan unknown version.

| Job type | Queue | Key / batas atomik hasil | Timeout awal |
|---|---|---|---|
| `log.process` | detection | Source + inbox batch ID; normalized events, occurrence, policy state dan next jobs commit bersama. | 30s |
| `incident.prepare` | retrieval | Episode + analysis generation; scope/dependency dan retrieval request commit bersama. | 30s per attempt; wait dependency tidak menahan worker |
| `repository.sync` | repository | Repo + request ID; resolved revision dipin sebelum capture; captured manifest + text scan enqueue atomik. | 15m, heartbeat aktif |
| `code.scan` | index | Text snapshot + parser policy; manifest complete + publish_text atomik. | 10m |
| `code.publish_text` | index | Text snapshot; readiness, CAS fallback, subscriber wake, ensure semantic index + planner job atomik. | 60s |
| `code.plan_embeddings` | index | Semantic index; fan-out manifest/jobs berhalaman dengan checkpoint atomik; manifest_complete + publish dependency pada halaman terakhir. | 5m |
| `code.embed_batch` | index | Semantic index + batch hash; idempotent vector upserts dan batch progress dengan lease fence. | 5m, provider call max 120s |
| `code.publish_semantic` | index | Semantic index; validate counts/profile, semantic readiness + request aggregate atomik. | 60s |
| `code.retrieve` | retrieval | Retrieval request + frozen input/policy; immutable bundle + diagnosis job atomik. | 45s |
| `analysis.generate` | analysis | Analysis ID + generation; output/schema/citation valid + delivery intents atomik. | 150s per attempt, total generation deadline 180s |
| `notification.plan` | notification | Episode + destination/policy window + due kind; current-result check, monotonic notification revision, windows dan send job atomik. | 15s |
| `notification.send` | notification | Episode + numeric revision + destination; current-policy check sebelum network, provider result dengan fence. | 30s per attempt; retry mengikuti provider policy |
| `notification.test` | notification | Explicit operator request ID + test destination; test-only delivery terpisah dari episode produksi. | 30s |
| `maintenance.sweep` | maintenance | Sweep epoch + artifact class; bounded cleanup/revocation batches dengan audit. | 60s per batch |

`notification.plan` mencakup fallback nonurgent dan digest. Alert urgent membuat send intent langsung dari transaksi deteksi; tidak menunggu scheduler timer. Diagnosis update menggunakan transaksi hasil yang memanggil routing planner yang sama. Planner menyimpan perubahan state sebelum enqueue untuk menghindari timer/diagnosis race.

Tugas scheduler persisten (bukan pekerjaan bisnis yang disembunyikan di goroutine):

- **Lease recovery:** setiap 15s, claim bounded expired leases secara atomik, menaikkan fencing token/menjadwalkan retry; berlaku pada worker dan collector source ownership.
- **Dependency resolution:** setiap 1s, evaluasi ready/failed/deadline dan one-shot subscriber; update dependency + enqueue transaksional. Completion signal hanya optimasi.
- **Timer/digest:** setiap 1s, klaim due notification windows dan buat `notification.plan` dengan unique key.
- **Repository schedule:** setiap 30s, klaim due sync schedule; request ID memakai repo + scheduled slot + config generation sehingga beberapa scheduler tidak menggandakan poll.
- **Maintenance:** setiap 5m, enqueue sweep sesuai retention/expiry/queue cleanup. `code.gc` pada draft lama digantikan `maintenance.sweep` dengan artifact class code.

Semua tugas dapat dijalankan beberapa replica melalui row claim/unique constraints. Tidak memakai local timer sebagai satu-satunya sumber kebenaran. Cancellation parent hanya melepaskan subscriber; shared dependency masih berjalan bila dibutuhkan request lain. Revocation membatalkan penggunaan/pengiriman tanpa harus menunggu cancellation seluruh dependency.

## 16. Default operasional dan policy rilis awal

Default berikut berlaku untuk profile development/pilot dan menjadi input uji; operator dapat mengubahnya melalui konfigurasi tervalidasi. Peningkatan limit memerlukan pengukuran kapasitas. Credential, URL runtime, dan kanal nyata tidak diisi oleh dokumen.

| Area | Default / keputusan |
|---|---|
| Episode | Fingerprint per project/service/environment/error; window inactivity 15m. Last-seen window quiet bukan resolved. |
| Alert classes | `urgent` hanya rule eksplisit/service criticality + bukti; selain itu `standard`. Unknown impact ditulis unknown. Default ERROR membuat episode standard, bukan otomatis urgent. |
| Urgent delivery | Enqueue pada transaksi deteksi; tidak menunggu LLM. Target p95 durable-detect→attempt awal ≤5s pada benchmark nominal, diukur terpisah dari latency provider. |
| Standard delivery | Tunggu diagnosis maksimal 60s lalu pending/deferred notice; diagnosis berikutnya menjadi update. Cooldown 5m per episode/destination, digest nonurgent 15m. |
| Flood control | Maksimum 20 pesan/destination/5m termasuk initial, update, dan digest; reserve 5 slot untuk urgent/rangkuman overload, sisanya dapat dipakai semua kelas. Kelebihan digabung dalam pending digest dengan jumlah/severity tertinggi. Jika seluruh slot habis, urgent summary menunggu slot berikutnya dengan status throttled yang terlihat; tidak menjanjikan latency nominal saat overload. HTTP retry juga mematuhi limiter provider terpisah. |
| Suppression | Maintenance/suppression temporer wajib expiry (maksimum default 24h) dan alasan. Bypass urgent hanya bila policy eksplisit; default maintenance tetap suppress notifications yang cocok dan mencatat kejadian. |
| Provider capacity | Default global: 1 generation LLM, 2 embedding calls; minimal 1 embedding slot query saat ada backlog retrieval. Indexing turun prioritas. Scheduler fair per service, queue priority aging aktif. |
| Reanalysis budget | Maksimum 3 generation/episode/15m dan 10 generation/service/5m awal. First urgent notification tidak terkena budget LLM. One-shot text-ready follow-up masuk budget yang sama. |
| Generation | Max total 180s sejak persisted generation created_at, termasuk queue/dependency wait/retrieval/retry; max 3 LLM calls termasuk repair. Timeout tahap selalu dibatasi remaining budget. Max output 1.024 token dan total prompt mengikuti actual model context; code context maksimum 6.000 token hanya jika muat. |
| Ingestion | HTTP batch max 500 events dan 1MiB; satu line/event max 64KiB, assembled multiline max 256KiB dan timeout 2s. Penolakan/per-event error explicit; tidak ada truncation diam-diam. |
| Pending capacity | Pilot inbox max 1GiB dan total pending jobs 10.000, reserve 10% untuk notification/health work; DB disk watermark 80% menunda acquisition/indexing. Batas threshold/behavior diuji, belum klaim capacity produksi. |
| Capture | Max file 1MiB, max eligible source per revision 100MiB, max 10.000 files; pengecualian di coverage report. Git fetch cache dibatasi quota filesystem; excessive acquisition dibatalkan dengan status jelas. |
| Replay/time | Default historical replay tanpa live delivery. Allowed clock skew 5m; outlier ditandai dan memakai observed/received time. Preserve event-time asli untuk audit; data lama berlabel tidak membuka alert live baru secara default. |
| Data retention | Processed inbox 24h; episode/diagnosis/evidence/delivery 30d; terminal jobs/attempts 14d; unpinned source/text/semantic artifacts 14d setelah nondefault. Failed capture/cache sementara 24h. |
| Active pins | Tidak dihapus normal GC; deployment pin memerlukan heartbeat/refresh configuration atau explicit retirement. Peringatan stale setelah 30d, bukan auto-delete data yang masih dibutuhkan. Administrative revocation/purge terpisah. |
| Data egress | Local Ollama awal; external provider dan code snippets dalam kanal default disabled sampai configured policy mengizinkan. Ringkasan/redacted references tetap mengikuti scope destination. |
| Config operations | File tervalidasi + restart; static admin/operator/viewer/ingestion principals dengan secret references. Read-only preflight tersedia tanpa send. Test alert hanya explicit operator request. |
| Restore | Pilot deployment harus menyediakan backup harian terenkripsi atau perlindungan setara dan rehearsal RPO≤24h/RTO≤4h pada fixture terukur; target produksi dapat lebih ketat. Ini deployment requirement, bukan kemampuan backup otomatis Arsys. |

Saat DB tidak dapat menerima penulisan, HTTP tidak memberi accepted; collector menggunakan replay/checkpoint atau buffer terbatas sesuai adapter. Tidak ada klaim zero loss pada source yang tidak menyediakan replay ketika kapasitas habis. Connection health dan known gap diekspos agar monitoring luar Arsys dapat memberi tahu operator.

Restore memasang recovery epoch dan menahan historical delivery sampai reconciliation selesai; hanya event live baru mengikuti alert policy live. Delivery yang status eksternalnya tidak pasti tetap ambiguous. Worker menolak unknown payload schema version dan tidak retry-loop tanpa batas.

## 17. Kualitas dan batas pengembangan berikutnya

Gate kualitas profile/model, corpus held-out, dan target 90% localization hit@5 / 80% usefulness ditetapkan di requirement dan dioperasionalkan QA strategy. Evaluasi dijalankan offline oleh tim/agent QA; produk tidak menambahkan acknowledge, resolve, atau feedback workflow pengguna.

Runbook retrieval, bounded evidence expansion, source-map lanjutan, dan causal diagnosis lintas service berada di backlog setelah F7. Rilis awal mempertahankan metadata yang diperlukan tetapi tidak mengklaim kemampuan tersebut sudah tersedia. Mekanisme parsing/LLM yang tidak memiliki coverage model/language test ditampilkan sebagai belum terverifikasi di support matrix.

# Desain Job Codebase dan Retrieval Arsys

Status: baseline desain v2, belum diimplementasikan. Dokumen induk: [ARCHITECTURE.md](ARCHITECTURE.md). Requirement terkait: FR-05, FR-06, FR-07, FR-08, FR-11, FR-14, dan FR-16 pada [REFACTOR_REQUIREMENTS.md](REFACTOR_REQUIREMENTS.md). Implementasi dan gate mengikuti [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) dan [QA_STRATEGY.md](QA_STRATEGY.md).

## 1. Tiga pekerjaan yang berbeda

| Pekerjaan | Pertanyaan yang dijawab | Input | Output persisten |
|---|---|---|---|
| Acquisition / `repository.sync` | Bagaimana mendapatkan isi repository yang benar? | Repository terdaftar, Git ref/commit atau local mount, capture policy | Revision immutable, manifest, teks file yang diizinkan |
| Indexing / `code.scan` + publikasi text + perencanaan/eksekusi embedding + publikasi semantic | Bagaimana membuat source code dapat dicari tanpa menunggu seluruh embedding? | Revision, parser/chunker policy; semantic profile terpisah | Snapshot source/text lengkap, lalu optional semantic index yang dipublikasikan terpisah |
| Retrieval / `code.retrieve` | Bagian kode mana yang relevan untuk error ini, dan apa isinya? | Error/query, scope repository/revision, text snapshot siap, semantic index bila tersedia | Evidence bundle yang memuat teks, file, baris, dan alasan pemilihan |

LLM memakai evidence bundle dari retrieval. Retrieval tidak hanya mengembalikan ID vector: worker harus membaca kembali teks dari revision yang sama dan membuat cuplikan yang dapat diverifikasi.

## 2. Pipeline acquisition dan indexing

```mermaid
flowchart LR
    Trigger[Manual / jadwal / deployment] --> Request[Codebase request persisten]
    Request --> Sync[repository.sync]
    Sync --> Revision[Revision dan source files immutable]
    Revision --> Scan[code.scan]
    Scan --> Text[code.publish_text]
    Text --> Wake[Bangunkan retrieval text / exact]
    Text --> Fallback[Update fallback pointer bila generation cocok]
    Text --> Plan[code.plan_embeddings]
    Plan --> Batches[code.embed_batch N job]
    Batches --> Publish[code.publish_semantic]
    Publish --> Ready[Semantic index ready untuk retrieval baru]
```

`codebase_requests` melaporkan state pekerjaan (`queued/running/completed/failed/cancelled`) dan kemampuan secara terpisah: `text_status`, `semantic_status`, serta `result=full|text_only|none`. Request selesai full setelah text dan semantic yang diminta siap. Kegagalan semantik terminal setelah text siap adalah `completed/text_only` dengan failure reason; text yang gagal memberi `failed/none`. Selama semantic masih diproses, request tetap running tetapi text readiness sudah dapat dipakai subscriber. Pembatalan tidak menarik kembali artifact yang sudah dipublikasikan.

Sukses `repository.sync` hanya berarti acquisition selesai; tidak berarti seluruh codebase request siap. Request menunjuk source revision, text snapshot, semantic index yang diminta, config generation, dan job terkait. Dependency retrieval menunggu `text_ready`, bukan status selesai keseluruhan request.

`requested_capabilities` mendukung `[text]` atau `[text, semantic]`. Default deployment setelah F3 adalah text+semantic. Request text-only selesai setelah publication text dengan `semantic_status=not_requested` dan `result=text_only` tanpa error. Mode ini dipakai juga oleh harness F2 untuk menguji kontrak text secara lengkap sebelum handler semantic F3 tersedia; tidak boleh mengklaim semantic retrieval sudah lulus.

Trigger awal:

- Operator memanggil sync API setelah repository didaftarkan.
- Scheduler melakukan polling ref sesuai interval repository; default awal 5 menit dan dapat dinonaktifkan.
- CI/operator mendaftarkan deployment commit untuk pre-index sebelum error terjadi.
- `incident.prepare` meminta revision tertentu ketika indeks belum tersedia; kebijakan source menentukan apakah acquisition otomatis diperbolehkan.

Webhook Git bukan syarat alur awal. Jika ditambahkan, webhook tervalidasi hanya membuat request sinkronisasi dan tidak mengeksekusi kode repository.

### 2.1 Job acquisition untuk Git

1. Ambil repository config version dan resolve secret reference pada saat job berjalan. URL dan protocol berasal dari konfigurasi, bukan pesan error.
2. Gunakan cache Git per repository dalam direktori yang dikelola Arsys. Serialisasikan perubahan cache dengan lease/lock lokal; state authoritative tetap berada di database.
3. Fetch ref yang diizinkan atau commit yang dapat diambil melalui ref terkonfigurasi. Jika remote tidak menyediakan commit yang diminta, tandai `revision_unavailable`; jangan menggantinya dengan HEAD.
4. Resolve ref menjadi full commit ID dan persist sebagai `resolved_revision` pada request menggunakan fencing token. Setelah dipin, retry request yang sama tidak mengikuti pergerakan branch.
5. Enumerasi tree/file dari commit yang telah dipin melalui Git object reader atau CLI dengan argument array. Baca blob tanpa menjalankan checkout hook, build, dependency install, atau content filter milik repository.
6. Terapkan batas file/total ukuran, include/exclude, validasi path/encoding, dan sanitasi. Symlink tidak diikuti. Submodule dan LFS pointer dilaporkan sebagai tidak diambil pada versi awal; jangan menganggap pointer sebagai source aplikasi.
7. Simpan manifest dan source blobs dalam batch. Revision tetap `capturing` sampai seluruh file eligible berhasil ditulis dan hash diverifikasi.
8. Transaksi akhir menandai revision `captured`, memastikan satu source/text snapshot request untuk identitas pipeline, lalu menjadwalkan `code.scan`. Index request profile tambahan dapat memakai kembali snapshot text yang sama.

Cache Git berisi data mentah sehingga hanya acquisition worker yang boleh mengaksesnya; bukan artifact yang dapat diambil melalui API. Log command tidak boleh memuat token. Credential menggunakan helper/env sementara yang tidak dicatat, bukan URL yang disimpan dalam job.

Untuk tree/file format yang unsupported, coverage report harus menyebut file yang tidak diambil. Parse/index readiness berarti seluruh file eligible menurut policy selesai, bukan bahwa semua file repository telah dianalisis.

### 2.2 Job acquisition untuk local mount

- Baca hanya root yang diizinkan dan validasi resolved path; jangan mengikuti symlink keluar root.
- Jika mount adalah Git repository, mode default membaca committed tree dari commit tertentu. Perubahan working tree tidak disamakan dengan commit tersebut.
- Untuk direktori biasa, capture teks ke storage Arsys dan hitung manifest hash sebagai `snapshot:<hash>`. Identitas ini bukan Git commit dan tidak otomatis dianggap versi production.
- Periksa perubahan file/manifest selama capture; perubahan yang terdeteksi membatalkan capture dan menjadwalkan retry terbatas. Pemeriksaan tersebut bukan jaminan atomic snapshot untuk filesystem yang aktif berubah.
- Untuk konsistensi kuat, input harus berupa immutable export atau mount yang dibekukan producer. Capture dari direktori mutable diberi `capture_consistency=best_effort`; hanya dapat dianggap cocok dengan deployment jika producer memberikan identitas artifact yang terverifikasi.
- Setelah `captured`, worker selanjutnya membaca source persisten, bukan mengulang pembacaan working tree yang mungkin berubah.

## 3. Model data codebase

| Entitas | Data minimum dan invariant |
|---|---|
| `codebase_requests` | Request ID, repo, requested ref/revision, resolved revision, config generation, trigger, promotion_intent/expected_binding_version, requested capabilities/profile/policy, text/semantic IDs dan aggregate status. |
| `repository_revisions` | Repo, external revision ID atau local manifest hash, capture policy version, manifest hash, capture consistency, capture state. Unique atas repo + identity + capture policy. |
| `source_blobs` | Project scope, sanitized content hash, teks UTF-8 dengan line boundaries stabil, byte/line count, redaction version. Dedup hanya dalam scope yang diizinkan. |
| `source_files` | Revision ID, relative path, blob ID, source hash, indexed-content hash, language, metadata sanitasi. Unique `(revision_id, path)`. |
| `code_snapshots` | Revision ID, index/capture policy, parser/chunker version, manifest hash, content state, integrity, availability, coverage. Unique atas identitas text pipeline; tidak memasukkan embedding profile. |
| `semantic_indexes` | Text snapshot ID, embedding profile ID, manifest hash, build state, integrity/availability, expected/stored vector counts. Unique `(snapshot_id, profile_id, semantic_policy_version)`. |
| `code_chunks` | Snapshot/file ID, stable chunk key, type/symbol, start/end line, teks, content hash, lexical search document. Rentang baris selalu relatif source file persisten. |
| `chunk_embeddings` | Semantic index/chunk ID, embedding input hash, vector. Unique `(semantic_index_id, chunk_id)`. Foreign key/constraint menjamin chunk berasal dari text snapshot yang sama. |
| `embedding_cache` | Project, embedding profile, embedding input hash → vector. Isi cache harus memiliki dimensi/profile yang cocok. |
| `retrieval_requests` | Analysis atau manual query, input hash, policy version, deadline, state dan evidence bundle ID. |
| `retrieval_scopes` | Retrieval ID, binding/version, repo, revision, text snapshot, nullable semantic index, allowed subdirs, version status. Tidak boleh kosong pada query kode. |
| `evidence_items` | Bundle ID, evidence ID, source kind, snapshot/file/chunk, line range, teks, content hash, metode dan rank. |

Teks yang disamarkan mempertahankan jumlah baris dan newline agar citation tetap benar; byte offset asli tidak dijanjikan. Simpan hash source asli dan hash teks yang digunakan secara terpisah. Redaction menjaga sintaks bila mungkin; jika parsing hasil sanitasi gagal, fallback blok diberi coverage reason, tidak menyimpan raw source demi AST. Chunk yang terlalu besar dapat berupa beberapa rentang baris, dengan metadata simbol induk.

Semua versi snapshot tetap mengacu pada source revision tertentu. Teks dari path yang sama pada commit berbeda tidak boleh ditimpa secara in-place.

### 3.1 Penyimpanan vector

Baseline mempertahankan embedding 768 dimensi dari konfigurasi proyek. Definisikan profile eksplisit untuk provider, model revision/digest, preprocessing, dan dimensi; cosine metric menjadi bagian konfigurasi retrieval.

Untuk rilis awal, tabel vector menggunakan `vector(768)` dan memisahkan semantic index/profile dalam filter/constraint. Mengganti model dengan dimensi sama membutuhkan semantic index/profile baru, tanpa mengharuskan capture/text parsing ulang. Dimensi lain memerlukan storage migration/tabel vector yang sesuai sebelum profile diaktifkan; onboarding menolak profile yang tidak kompatibel. Jangan mencampur dimensi atau melakukan padding diam-diam. Ekstensibilitas provider awal berarti provider yang memenuhi kontrak/profile yang didukung, bukan semua model tanpa migrasi.

Profile aktif tidak diubah di tengah semantic indexing/retrieval. Query embedding memakai profile semantic index yang dipin. Bila multi-repo scope memiliki profile berbeda selama migrasi, query di-embed per profile dan hasil digabung lewat rank; jarak dari dua model berbeda tidak dibandingkan langsung. Tanpa semantic index ready, path/symbol/text tetap berjalan dan query embedding tidak wajib dipanggil.

## 4. Job indexing secara rinci

### `code.scan`

- Input: `snapshot_id`, revision `captured`, immutable index policy.
- Iterasi source files dan bentuk chunk menggunakan AST Go atau fallback blok baris. Simpan simbol, import, dan hubungan lokal yang dapat dihasilkan parser; tidak menjanjikan call graph lintas bahasa yang lengkap.
- Snapshot lama hanya dipakai sebagai sumber reuse. Snapshot baru tetap memiliki manifest/file/chunk membership lengkap; file yang dihapus tidak masuk ke snapshot baru.
- Reuse source/chunk parsing berdasarkan text input hash dan parser policy. Embedding reuse dilakukan oleh semantic planner/worker terpisah sehingga scan tidak bergantung profile/provider.
- Upsert chunk dengan unique stable key agar retry tidak menambah duplikat. Progress disimpan per file/batch; input source sudah immutable.
- Simpan `scan_complete=true`, expected file/chunk counts, serta manifest lengkap lalu jadwalkan `code.publish_text` dalam transaksi yang sama. Publish tidak boleh menganggap nol child job sebagai bukti scan selesai.
- Parser error yang dapat ditangani fallback blok dicatat sebagai coverage degradation; kegagalan membaca file eligible membatalkan publikasi text sampai ditangani. Unsupported/excluded file dilaporkan sesuai policy, bukan diam-diam dianggap sukses dianalisis.

### `code.publish_text`

- Input: text snapshot hasil scan lengkap. Validasi manifest, file/chunk coverage, hash, range baris, dan policy exclusions.
- Dalam satu transaksi, tandai text snapshot `ready`, integrity `valid`, availability `available`, bangunkan subscriber `text_ready`, serta ensure semantic index dan enqueue unique `code.plan_embeddings` jika diminta. Update fallback hanya untuk promotion intent yang diizinkan, dengan expected-binding-version CAS. Crash tidak boleh meninggalkan text-ready request tanpa continuation semantic yang durable ketika semantic diminta.
- Request semantic profile baru atas text yang ready melewati scan; ensure semantic index + enqueue planner dilakukan atomik. Fan-out besar dijalankan oleh planner terpisah, tidak menahan transaksi publikasi text.
- Seluruh pekerjaan lanjutan memakai unique semantic-index/batch keys; retry publication tidak menggandakan child jobs atau notification follow-up.
- Kegagalan semantic sesudah transaksi ini tidak menarik kembali text snapshot. Text artifact baru tidak dipublikasikan jika eligible capture/scan masih parsial.
- Request explicit historical/incident on-demand/deployment pre-index memakai `promotion_intent=none`. Nomor request/generation lebih baru tidak memberinya hak mengubah fallback. Hanya sync default-ref terkonfigurasi atau perubahan default admin yang sah menggunakan `promotion_intent=default_ref`; binding/ref/expected version harus cocok.

### `code.plan_embeddings`

- Baca manifest text snapshot immutable dengan stable chunk order. Buat batch membership dan unique `code.embed_batch` jobs dalam transaksi kecil maksimum 100 child jobs per halaman; setiap halaman memajukan checkpoint hanya setelah commit.
- Default 32 chunk per embedding batch. Provider adapter boleh memanggil satu per satu bila batch API tidak tersedia; policy/profile tetap sama.
- Reuse embedding berdasarkan exact embedding-input hash + profile + preprocessing version; perubahan path/simbol ikut hash bila berada dalam input. Cache hit tetap mencatat keanggotaan semantic index baru dan memenuhi constraint scope.
- Ketika semua halaman tercatat, set `manifest_complete=true` dan expected counts serta enqueue `code.publish_semantic` waiting dalam transaksi yang sama. Publisher tidak berjalan sebelum flag tersebut.
- Retry/recovery planner melanjutkan checkpoint dan unique keys, tidak menambah child job duplikat. Resolver juga merekonsiliasi semantic index building tanpa planner aktif sebagai defense tambahan.

### `code.embed_batch`

- Input: `semantic_index_id`, `snapshot_id`, `batch_id`, embedding profile ID; payload berisi ID, bukan salinan seluruh kode.
- Baca missing embeddings saja. Call provider di luar transaksi dengan context timeout dan bounded concurrency.
- Validasi dimensi, finite values, jumlah output, serta model profile sebelum menyimpan vector.
- Simpan output yang berhasil secara idempotent. Retry hanya bagian yang belum tersimpan; kegagalan parsial tidak disembunyikan sebagai sukses penuh.
- Progress file/chunk/embedding stored dibedakan; jumlah embedding selesai bukan jumlah chunk yang sudah dipublikasikan.

### `code.publish_semantic`

- Hanya runnable setelah text siap, manifest batch lengkap, dan dependency batch terminal. Periksa lease/policy sebelum efek domain.
- Verifikasi manifest vector, count, profile/dimensi/finite values, serta keanggotaan chunk pada snapshot. Vektor yang hanya sebagian berhasil tidak disajikan sebagai semantic index lengkap.
- Jika ada embedding wajib gagal terminal, semantic index menjadi failed dan request selesai `text_only`; text snapshot tetap ready. Retry explicit dapat melengkapi semantic build yang belum ready secara idempotent.
- Transaksi mengubah semantic index menjadi ready dan request full/completed, serta memperbarui metadata semantic capability. Tidak memindahkan fallback text revision dan tidak mengubah evidence/semantic pin analisis yang sudah ada.
- Secara default semantic completion tidak menjadwalkan reanalysis semua episode. Hanya kebutuhan log-only yang menunggu text menggunakan one-shot follow-up; reanalysis lain mengikuti budget dan request eksplisit.

```mermaid
stateDiagram-v2
    [*] --> TextBuilding
    TextBuilding --> TextReady: complete validated manifest
    TextBuilding --> TextFailed: eligible file failure
    TextReady --> SemanticBuilding: separate artifact and jobs
    SemanticBuilding --> SemanticReady: complete validated vectors
    SemanticBuilding --> SemanticFailed: retry exhausted
    SemanticFailed --> SemanticBuilding: explicit retry
```

Diagram menunjukkan dependency kemampuan, bukan perpindahan satu field status: setelah `TextReady`, text tetap siap pada semua status semantic. Text/semantic artifact masing-masing memiliki build state `building/ready/failed/cancelled`, integrity `valid/invalid`, dan availability `available/revoked/purged`. Pemilihan default berada pada pointer binding; `retired` adalah label tidak menjadi default, bukan invalidasi integritas.

Revision historis valid dan available boleh dipin oleh retrieval baru yang menyebut revision tersebut. Retired tidak memblokir analisis log terlambat. Policy revocation/purge selalu memblokir, termasuk pin lama. Penghapusan fisik normal menunggu retention/reference checks; artifact ready tidak diedit in-place.

## 5. Registry job dan idempotency

| Job | Queue | Key/logical identity | Sukses menghasilkan |
|---|---|---|---|
| `repository.sync` | repository | repo + sync request ID; resolved revision dipin pada request | Captured revision + ensure index request |
| `code.scan` | index | text snapshot + scanner version | Chunks + scan manifest + publish_text |
| `code.publish_text` | index | text snapshot | Text ready + subscriber outcomes + semantic planner job |
| `code.plan_embeddings` | index | semantic index + planning policy | Batch membership/jobs, expected counts, manifest_complete dan publish dependency |
| `code.embed_batch` | index | semantic index + batch content hash | Embeddings tersimpan |
| `code.publish_semantic` | index | semantic index | Semantic ready/failed + aggregate request outcome |
| `incident.prepare` | retrieval | incident + analysis generation | Pinned scope atau index dependency + retrieval request |
| `code.retrieve` | retrieval | retrieval request + input hash + policy version | Immutable evidence bundle + diagnosis job bila berasal dari insiden |
| `analysis.generate` | analysis | analysis ID + generation | Diagnosis tervalidasi + notification intents |
| `notification.send` | notification | episode + numeric notification revision + destination | Delivery result |
| `maintenance.sweep` | maintenance | retention sweep ID + artifact class code | Pembersihan artifact kode yang tidak dipin dan cleanup capture/cache gagal |

Tabel di atas adalah subset job terkait codebase. Registry lengkap lintas sistem dan scheduler contract ditetapkan di ARCHITECTURE §15; tidak boleh menambah job type hanya pada call site tanpa registry/schema/test.

Periodic sync memakai request ID baru sehingga branch dapat dicek lagi. Setelah revision diketahui, unique text-snapshot identity menggabungkan parsing yang sama; unique semantic-index identity menggabungkan embedding profile yang sama. Permintaan serentak memakai ensure-operation transaksional; satu artifact dapat memiliki banyak subscriber.

Failure capture/text dipropagasikan ke text dependency; semantic failure hanya ke semantic capability/request result. Menunggu artifact failed tidak boleh berlangsung selamanya. Subscriber log-only yang timeout dapat mendaftarkan satu follow-up ketika text siap dalam budget episode; failure tidak otomatis membuat retry tanpa batas.

Cancel satu request tidak otomatis membatalkan index job bersama. Jika pekerjaan sudah published, cancel tidak menarik kembali snapshot ready. Retry manual membuat attempt baru pada input yang sama atau request baru bila input/ref memang diubah.

## 6. Retrieval: cara membaca codebase untuk satu error

`code.retrieve` berjalan sebagai job tersendiri supaya query embedding, pencarian kandidat, dan pembacaan konteks dapat diulang tanpa memanggil ulang LLM. Hasilnya dapat diperiksa melalui API dan dipakai evaluasi terpisah.

### Tahap A — Bekukan input dan scope

- Baca retrieval request yang menyimpan representative event IDs, pesan error/stack trace yang dinormalisasi, service/environment, dan policy version.
- Pin text snapshot ready/valid/available dari mapping deployment/binding, termasuk historical nondefault. Semantic index/profile dipin jika ready/valid/available; jika belum, tandai `semantic_unavailable` dan lanjutkan jalur nonvector. Jika beberapa repository memang terkait satu service, buat scope eksplisit per repo/subdir.
- `mapping_missing`, `index_pending`, `revision_unavailable`, dan `version_unverified` adalah metadata bukti, bukan alasan untuk mencari semua repository tanpa filter.
- Jika tidak ada snapshot siap, selesaikan bundle dengan bukti log saja sesuai deadline/kebijakan. Request tidak boleh menerbitkan SQL pencarian kode tanpa scope.

### Tahap B — Ekstrak petunjuk

Ekstrak file path/line, nama fungsi/class/package, exception type, pesan error stabil, serta dependency/config key dari log. Path runtime dipetakan melalui longest-prefix rule yang terkonfigurasi, misalnya `/app/internal/` ke `internal/`. Resolusi hasil tetap harus berada di allowed subdir.

Path hasil build/minifikasi dan library eksternal tidak otomatis cocok dengan source aplikasi. Simpan status unmapped/unsupported; dukungan source map dan dependency repositories ditambahkan melalui binding/parser eksplisit.

### Tahap C — Cari kandidat melalui beberapa metode

1. **Path + line:** cari source file di snapshot, lalu chunk yang rentang barisnya mencakup stack frame. Jika baris berada di area yang tidak menjadi chunk, ambil line window langsung dari source file persisten.
2. **Symbol:** cocokkan nama fungsi/method/type pada metadata parser, dibatasi repository/snapshot/subdir.
3. **Text:** cari exception string, error message, dan config key melalui indeks lexical. Tokenisasi identifier dan string kode ditentukan policy, bukan asumsi bahasa natural saja.
4. **Vector:** bila semantic index sudah dipin, embedding query dari error dan petunjuk runtime lalu cosine search di pgvector pada semantic index/profile/snapshot yang diizinkan. Tanpa semantic readiness, metode ini dilewati secara eksplisit.

Keempat metode memiliki scope yang sama. Ambil hingga 20 kandidat per metode per scope sebagai default awal. Batasi jumlah scope per request dan total kandidat agar monorepo tidak membuat prompt/latensi tanpa batas.

pgvector menyediakan exact nearest-neighbor search dan indeks approximate. Pada approximate search, filtering dapat mengurangi jumlah kandidat yang dikembalikan; karena itu scope yang benar saja belum menjamin recall memadai. [Dokumentasi pgvector](https://github.com/pgvector/pgvector#filtering)

**Keputusan rilis awal:** gunakan exact vector ranking pada eligible chunk set yang sudah dibatasi snapshot/profile/subdir, supaya retrieval kecil dapat dievaluasi dengan hasil deterministik. B-tree membantu seleksi scope; indeks lexical membantu pencarian teks. HNSW ditambahkan/diaktifkan per profile atau partition yang sesuai setelah ukuran corpus dan recall terukur. Jangan menaikkan threshold global untuk menutupi masalah filter.

SQL ilustratif untuk jalur exact; schema/parameter final ditentukan saat implementasi:

```sql
WITH eligible AS MATERIALIZED (
    SELECT c.id, c.file_id, c.start_line, c.end_line, e.embedding
    FROM code_chunks c
    JOIN chunk_embeddings e ON e.chunk_id = c.id
    JOIN semantic_indexes si
      ON si.id = e.semantic_index_id AND si.snapshot_id = c.snapshot_id
    WHERE c.snapshot_id = ANY($1)
      AND si.id = ANY($2)
      AND si.build_state = 'ready'
      AND si.integrity = 'valid' AND si.availability = 'available'
      AND c.file_id = ANY($3)
)
SELECT id, file_id, start_line, end_line,
       embedding <=> $4::vector AS cosine_distance
FROM eligible
ORDER BY embedding <=> $4::vector, id
LIMIT $5;
```

`$1` (text snapshots), `$2` (semantic indexes satu profile per query), dan `$3` (eligible files) berasal dari scope tervalidasi server. Policy akses saat ini diperiksa sebelum query dan hydration, bukan hanya ketika job dibuat. Untuk corpus besar, allowed file set direpresentasikan melalui join scope/range path yang benar, bukan array raksasa; exact query tetap dibenchmark sebelum optimasi approximate. Tidak ada filter otorisasi yang hanya diterapkan sesudah top-K global.

### Tahap D — Gabungkan dan pilih

- Pertahankan kandidat exact stack frame yang valid, tetapi jangan menyebutnya akar penyebab hanya karena ada pada stack trace.
- Gabungkan daftar lain dengan reciprocal rank fusion versi policy: `sum(weight_method / (60 + rank_method))`. Bobot awal sama; exact frame mendapat prioritas eksplisit. Simpan kontribusi metode dan rank untuk audit.
- Dedup berdasarkan snapshot + file + rentang; gabungkan overlap dan batasi dominasi satu file. Stable tie-breaker memakai snapshot/path/start line.
- Pilih default maksimal 8 evidence code items di seluruh scope, dengan relevansi minimum yang dikalibrasi pada corpus. Tidak mengisi kuota dengan kandidat yang tidak layak.
- LLM reranker bersifat opsional tahap berikutnya. Rilis awal tidak memerlukan satu panggilan LLM tambahan untuk memilih kandidat.

### Tahap E — Hydration: baca source sebenarnya

- Baca `source_files → source_blobs` dari revision yang dipin, bukan branch live, remote Git, atau working tree worker.
- Ambil fungsi/blok terpilih dan window konteks di sekitarnya; default tambahan 15 baris di kedua sisi, dibatasi ukuran evidence.
- Untuk AST Go, perluas paling jauh satu hop ke simbol lokal atau import/config terkait yang dapat ditentukan parser, dalam scope yang sama. Tidak mengklaim call graph lengkap.
- Verifikasi hash, range baris, encoding, dan status redaction. File yang tidak dapat dibaca menjadi evidence error yang terlihat; jangan mengembalikan cuplikan dari versi lain.
- Budget code context awal 6.000 token, tetapi budget efektif selalu menyesuaikan batas model dikurangi instruksi, log, metadata, dan token output. Simpan truncation metadata dan line range dari teks yang benar-benar disertakan.
- Finalisasi evidence bundle secara immutable dalam transaksi dan enqueue `analysis.generate`. Manual code-search selesai pada bundle tanpa job diagnosis.

### Tahap F — Jika pencarian gagal atau kosong

| Kondisi | Perilaku |
|---|---|
| Query embedding provider gagal | Retry terbatas; exact path/symbol/text yang tersedia tetap dapat dipakai dengan status `retrieval_degraded`. |
| Embedding indexing belum selesai atau gagal | Gunakan text snapshot lengkap untuk exact/symbol/text dengan `semantic_unavailable`; jangan menunggu completion seluruh codebase request. |
| Tidak ada kandidat relevan | Bundle `no_code_match`, bukti log tetap ada. |
| Tidak ada pemetaan service | `mapping_missing`; tidak mencari repository lain secara otomatis. |
| Commit diketahui tetapi belum tersedia | Tunggu bounded deadline; log-only bundle `index_pending` atau `revision_unavailable`. |
| Versi runtime tidak diketahui | Snapshot fallback yang dipin diberi `version_unverified`. |
| Database tidak tersedia | Job retry; jangan menganggap kegagalan database sebagai no-match. |
| File/hash evidence tidak konsisten | Jangan publikasikan cuplikan tersebut; catat corruption/integrity error dan minta reindex/investigasi. |

## 7. Contoh input dan output job retrieval

Contoh berikut bersifat ilustratif; nilai ID menunjukkan hubungan data, bukan fixture yang sudah tersedia.

```json
{
  "job_type": "code.retrieve",
  "payload_version": 1,
  "retrieval_id": "retrieval-42",
  "analysis_id": "analysis-7",
  "incident_id": "incident-5",
  "generation": 2,
  "input_event_ids": ["event-901"],
  "scope_ids": ["scope-checkout-release-17"],
  "policy_version": "retrieval-v1"
}
```

Scope tersebut mengikat `checkout/production`, repository checkout, revision tertentu, snapshot siap, dan subdirektori yang diizinkan. Client tidak dapat mengganti scope melalui isi pesan error.

```json
{
  "retrieval_id": "retrieval-42",
  "status": "completed",
  "version_status": "verified",
  "evidence_bundle_id": "bundle-42",
  "items": [{
    "evidence_id": "code-1",
    "snapshot_id": "snapshot-checkout-17",
    "repository_id": "repo-checkout",
    "revision_id": "revision-release-17",
    "file_path": "internal/payment/client.go",
    "start_line": 118,
    "end_line": 143,
    "symbol": "Client.Charge",
    "methods": ["stack_frame", "symbol", "vector"],
    "text": "<teks source tersamarkan pada baris 118 sampai 143>",
    "content_hash": "<hash teks evidence>",
    "truncated": false
  }],
  "limitations": []
}
```

Evidence memiliki teks aktual; placeholder pada contoh diganti isi source saat implementasi. Diagnosis cukup mengembalikan `evidence_id`, lalu server merender file/baris dan tautan commit immutable jika template URL repository tersedia.

## 8. Kontrak port target

Kontrak logis berikut menjadi patokan dependency, bukan source Go yang sudah dapat dikompilasi:

```text
RepositorySource.Resolve(repoConfig, requestedRef) -> immutableRevision
RepositorySource.ReadManifest(revision) -> fileDescriptors
RepositorySource.ReadFile(revision, path) -> bytes

SourceStore.StoreCaptureBatch(revision, files, blobs)
SourceStore.ReadLines(revision, path, start, end) -> sourceExcerpt

CodeParser.Parse(file, policy) -> chunks, symbols, localRelations
EmbeddingProvider.Embed(profile, inputs) -> validatedVectors

CodeIndex.EnsureSnapshot(revision, indexIdentity) -> snapshotOrJob
CodeIndex.EnsureSemanticIndex(textSnapshot, embeddingProfile) -> semanticIndexOrJob
CodeSearch.FindExact(scope, hints) -> candidates
CodeSearch.FindText(scope, terms) -> candidates
CodeSearch.FindVector(scope, profile, vector) -> candidates

CodeRetriever.Retrieve(request) -> immutableEvidenceBundle
UnitOfWork.CommitJobResult(fencedLease, domainWrites, nextJobs)
```

`scope` wajib typed/nonempty dan divalidasi sebelum port search dipanggil. Adapter PostgreSQL mengulang enforcement scope pada query; tidak bergantung pada filter UI. Network request ke provider tidak dilakukan di dalam `UnitOfWork`.

## 9. Contoh konfigurasi target

```yaml
repositories:
  - id: checkout
    project: commerce
    source:
      type: git
      url: https://git.example.com/commerce/checkout.git
      credential_ref: env:ARSYS_GIT_TOKEN
      allowed_refs: [refs/heads/main]
    sync:
      interval: 5m
      allow_on_demand: true
    capture:
      exclude: [".env*", "**/*.pem", "vendor/**", "node_modules/**", "dist/**"]
      max_file_bytes: 1048576
    index:
      embedding_profile: nomic-768-v1
      parser_policy: code-v1

service_bindings:
  - project: commerce
    service: checkout
    environment: production
    repositories:
      - id: checkout
        subdirs: [internal, cmd, config]
        runtime_path_prefix: /app/
        repository_path_prefix: ""
    version_policy:
      prefer: deployment_record
      unknown_version: last_ready_unverified
      known_revision_missing: wait_then_log_only

retrieval:
  index_wait_timeout: 30s
  candidates_per_method: 20
  max_evidence_items: 8
  max_code_context_tokens: 6000
```

Glob semantics, max repository size, request limits, dan validasi field ditetapkan dalam config schema implementasi. Contoh ini tidak menyimpan token. File `.env.example` hanya dapat diikutkan melalui allowlist yang eksplisit setelah pemeriksaan isi. Subdir binding membatasi pencarian meskipun indeks repository mencakup lebih banyak file.

## 10. Failure/recovery yang harus diuji

| Kasus | Hasil wajib |
|---|---|
| Branch bergerak setelah sync resolve | Retry tetap memakai commit yang dipin; scheduled request berikutnya mengambil commit baru. |
| Dua insiden meminta commit yang sama | Satu snapshot/index pipeline; kedua subscriber menerima hasilnya. |
| Worker mati setelah sebagian vector tersimpan | Lease pulih; retry mengerjakan missing items; tidak ada duplikasi chunk/vector. |
| Job lama selesai setelah request revision baru | Snapshot lama boleh ready, tetapi tidak menimpa fallback pointer baru. |
| Historical on-demand request baru selesai setelah default terbaru | Artifact historis tersedia untuk explicit retrieval; promotion_intent none mencegah rollback fallback meskipun request generation lebih baru. |
| Commit hilang/tidak dapat diambil | Status `revision_unavailable`; tidak mengeklaim HEAD cocok. |
| File berubah selama local capture | Retry atau status consistency terbatas; tidak menyebutnya immutable production commit. |
| Embedding model diganti atau dimensinya salah | Profile mismatch ditolak; text tetap dapat dipakai; semantic index lama dipakai hanya dengan profile lamanya. |
| Sebagian batch embedding gagal permanen | Semantic index tidak diaktifkan, text snapshot lengkap tetap usable; penyebab dan coverage tersedia. |
| Source/text selesai setelah analisis log-only terkirim | Satu follow-up generation per episode/text snapshot dalam budget; notifikasi menyebut diagnosis diperbarui. |
| Semantic selesai setelah diagnosis text-only terkirim | Evidence lama tidak berubah dan tidak ada automatic reanalysis storm. |
| Snapshot historical sudah retired tetapi valid/available | Scope baru untuk revision historis dapat membaca source; revoked/purged ditolak. |
| Repo/subdir lain memiliki teks yang sangat mirip | Hasil retrieval tetap dalam scope, termasuk hydration dan perluasan konteks. |
| File diperbarui/dihapus pada revision baru | Diagnosis lama tetap membaca source/evidence revision yang dipin. |
| LLM menyebut file yang tidak ada di bundle | Validasi menolak citation; server tidak merender lokasi karangan. |
| Cancel request yang memakai shared index job | Subscriber lain tetap berjalan; hasil yang sudah ready tidak dihapus. |
| Restart ketika dependency sedang waiting | Resolver membangun kelanjutan dari DB tanpa memerlukan state goroutine lama. |

## 11. Urutan pengerjaan codebase

F0–F1 menyiapkan kontrak, fixture, storage, dan jobs; F2 mengerjakan local/Git acquisition, text publication, serta ReadLines; F3 mengerjakan semantic index, mapping versi, hybrid retrieval, dan evidence API. Integrasi diagnosis/notifikasi berada pada F5. Detail scope setiap fitur dan test gate berada di [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md); tidak ada urutan fase kedua yang terpisah dalam dokumen ini.

Gate sebelum menyambungkan LLM: untuk fixture error yang memiliki stack trace, Arsys harus mengembalikan file, rentang baris, dan teks pada revision yang benar; untuk fixture tanpa bukti, Arsys harus mengembalikan keterbatasan yang benar. Setelah gate ini lulus, kualitas solusi LLM dievaluasi sebagai tahap terpisah.

# Review Produk dan Engineering Arsys

Tanggal: 10 Oktober 2026.

Dokumen yang ditinjau: [requirement](REFACTOR_REQUIREMENTS.md), [arsitektur](ARCHITECTURE.md), dan [job codebase](CODEBASE_JOBS.md).

Status: **catatan review historis**, bukan requirement aktif. Setelah review ini, pengguna menetapkan bahwa Arsys hanya alert, diagnosis/solusi, dan notifikasi; manusia menyelesaikan masalah di luar produk. Baseline yang berlaku adalah [requirement v2](REFACTOR_REQUIREMENTS.md), [arsitektur v2](ARCHITECTURE.md), [development plan](DEVELOPMENT_PLAN.md), dan [QA strategy](QA_STRATEGY.md).

## Keputusan setelah review

| Usulan | Keputusan baseline v2 |
|---|---|
| RV-01, RV-03 | Onboarding/preflight dan pemisahan error/alert diterima pengguna, dimasukkan FR-12/FR-13. |
| RV-02, RV-05–09, RV-12 | Diadopsi sebagai requirement/desain teknis dengan budget, baseline kualitas, coverage, egress, action contract, dan recovery terukur. |
| RV-04 | Workflow assignment/acknowledge/resolve dan feedback pengguna **dikeluarkan dari scope atas instruksi pengguna**. Riwayat diagnosis tetap audit; tidak dianggap solusi terkonfirmasi. Evaluasi QA offline tetap ada. |
| RV-10, RV-11 | Metadata dasar dipertahankan; evidence expansion/runbook/diagnosis lintas service ditunda setelah rilis F7. |
| EC-01–06 | Dikoreksi pada baseline v2: text/semantic terpisah, historical selection, urgent alert independen, insiden sebelum LLM, registry lengkap, dan current policy enforcement. |

Isi review di bawah merekam alasan/usulan pada saat peninjauan. Label P0/P1 atau acceptance lama di dalamnya tidak mengalahkan keputusan di atas dan tidak menambah kewajiban release gate baru.

## 1. Penilaian utama

Fondasi desain sudah mencakup jalur teknis utama: log multi-sumber, codebase terversi, hybrid retrieval, evidence, diagnosis, job persisten, dan delivery multi-kanal. Pilihan modular Go dan PostgreSQL masih layak dipertahankan untuk tahap awal; belum ada bukti kebutuhan menggantinya dengan microservices atau broker tambahan.

Kesenjangan terbesarnya adalah definisi keberhasilan operasional: siapa yang merespons, kapan notifikasi layak mengganggu pengguna, bagaimana mengetahui rekomendasi benar, serta bagaimana Arsys menyatakan bahwa ia sedang kehilangan kemampuan mengamati aplikasi.

Janji produk yang disarankan:

> Ketika error aplikasi yang didukung terdeteksi, Arsys membantu tim menemukan bukti yang relevan pada versi kode yang tepat, menyusun dugaan penyebab dan tindakan berikutnya, lalu mengirim informasi tersebut kepada pemilik service dengan ketidakpastian yang terlihat.

Klaim "selalu menemukan penyebab dan solusi dari log" tidak dapat dijadikan acceptance criterion. Baris yang mencatat error, frame tempat exception muncul, dan lokasi perubahan yang diperlukan bisa berbeda. Sebagian insiden memang memerlukan data di luar log/source yang tersedia.

Klasifikasi temuan:

- **Baru:** perilaku pengguna/operasional belum ditentukan.
- **Perlu diperjelas:** prinsip sudah ada tetapi belum memiliki aturan dan acceptance criterion yang cukup.
- **Perlu dikoreksi:** aturan desain saat ini dapat menghalangi perilaku yang diinginkan.

Prioritas **P0** berarti diperlukan untuk pilot yang mengirim notifikasi kepada pengguna nyata. **P1** diperlukan sebelum penggunaan operasional lebih luas. **P2** adalah pengembangan setelah manfaat pilot terbukti. Prioritas berlaku pada kemampuan produk, bukan kewajiban membangun UI atau infrastruktur kompleks.

## 2. Register requirement yang diusulkan

| ID | Prioritas / jenis | Requirement yang perlu ditambah atau diperbaiki | Selesai ketika |
|---|---|---|---|
| RV-01 | P0 / baru | Onboarding service dan pemeriksaan kesiapan diagnosis | Operator dapat memvalidasi sumber log, mapping versi, cakupan kode, provider, dan kanal dengan satu alur uji. |
| RV-02 | P0 / diperjelas | Evaluasi kualitas dan release gate yang dapat diukur | Ada corpus terpisah dari tuning, baseline, definisi metrik, dan hasil per kategori error. |
| RV-03 | P0 / diperjelas | Kebijakan alert, suppression, dan pemberitahuan urgent | Error penting dapat dikirim tanpa menunggu LLM; error berulang/maintenance tidak membanjiri kanal. |
| RV-04 | P0 / baru | Pemilik, acknowledge, feedback, dan resolution evidence | Pengguna dapat mengambil tanggung jawab, menilai diagnosis, dan menyatakan hasil tindakan melalui API/CLI sederhana. |
| RV-05 | P0 / diperjelas | Kualitas konteks runtime dan provenance kode | Klaim versi cocok memiliki asal bukti; metadata yang hilang/bertentangan menghasilkan status yang jelas. |
| RV-06 | P0 / diperjelas | Budget analisis, fairness, dan aturan overload | Satu service yang error terus-menerus tidak memonopoli LLM atau memenuhi database tanpa batas. |
| RV-07 | P0 / diperjelas | Monitoring coverage, log terlambat, dan replay | Pengguna dapat membedakan aplikasi tenang dari collector tidak bekerja; replay tidak menyalakan alert lama secara default. |
| RV-08 | P0 dasar, P1 lifecycle / diperjelas | Kebijakan data per project dan tujuan pengiriman | Worker memeriksa izin egress yang masih berlaku, termasuk untuk payload yang sudah mengantre. |
| RV-09 | P0 / diperjelas | Saran yang dapat ditindaklanjuti dan tingkat risiko | Solusi menyebut prasyarat, bukti, risiko, verifikasi, dan kebutuhan rollback untuk tindakan berisiko. |
| RV-10 | P1 / baru | Perluasan bukti terbatas dan konteks operasional tambahan | Diagnosis dapat meminta tambahan bukti yang diizinkan, dengan budget dan alasan yang dapat diaudit. |
| RV-11 | P1 / diperjelas | Korelasi lintas service tanpa mencampur insiden sembarangan | Hubungan insiden menyimpan dasar korelasi dan ketidakpastian; batas akses tetap diterapkan. |
| RV-12 | P1 / diperjelas | Restore, upgrade, dan operasi jangka panjang | Ada restore drill, perilaku job setelah restore, kompatibilitas schema, serta metrik pertumbuhan storage. |

### RV-01 — Onboarding dan dukungan yang eksplisit

Dasar saat ini: FR-01, FR-02, FR-05, serta API operasional pada arsitektur. Konfigurasi ada, tetapi belum ada pengalaman pengguna untuk membuktikan seluruh sambungan bekerja.

Tambahkan:

- Service memiliki owner/team, environment, repository binding, language/runtime, sumber otoritatif log, dan notification route.
- Readiness per service menunjukkan: log tersambung, parsing dikenali, deployment diketahui, code revision tersedia, retrieval coverage, model siap, dan delivery test berhasil.
- Sediakan operasi preflight/dry-run dan satu synthetic test error yang dapat dikenali sebagai data uji. Test ke kanal eksternal harus dipicu operator, tidak terkirim otomatis saat startup.
- Tampilkan alasan gagal yang bisa ditindaklanjuti, misalnya "commit deployment belum diindeks", bukan hanya `degraded`.
- Buat support matrix: **dapat dikumpulkan**, **dapat diparse**, **dapat dicari secara semantik**, dan **dapat dipetakan ke source line** adalah kemampuan berbeda. Daftar ekstensi bukan bukti kualitas diagnosis lintas bahasa.
- Jika belum ada dashboard, CLI/API dengan output terbaca dan panduan setup cukup untuk pilot.

Acceptance: operator memasang satu service fixture tanpa mengubah kode Arsys, menjalankan preflight, memicu error uji, dan menemukan bukti pada commit yang tepat. Kasus mapping/credential salah menunjuk langkah perbaikan yang spesifik.

### RV-02 — Kualitas diagnosis dan nilai produk

Dasar saat ini: tujuan produk menyebut kualitas dan acceptance tests mencakup pipeline, tetapi belum ada ambang rilis atau cara membandingkan manfaat bagi manusia.

Pisahkan metrik berikut:

| Metrik | Definisi operasional |
|---|---|
| Detection precision/recall | Error yang memang perlu dicatat terdeteksi versus false positive dan error fixture yang terlewat. Dinilai terpisah dari alert policy. |
| Localization hit@k | Fraksi kasus dengan known relevant source yang memiliki minimal satu lokasi acuan dalam top-k. Tidak dihitung pada kasus tanpa ground truth kode. |
| Citation validity | Referensi menunjuk teks/rentang/versi yang benar-benar disediakan dalam evidence. Ini tidak mengukur kebenaran akar penyebab. |
| Hypothesis quality | Reviewer menilai apakah dugaan didukung bukti, menyatakan ketidakpastian, dan tidak mengabaikan bukti yang bertentangan. |
| Actionability | Langkah investigasi/perbaikan spesifik dan dapat dicoba pada fixture tanpa menebak informasi penting. |
| Appropriate abstention | Pada bukti tidak cukup, Arsys mengakui batasnya dan memberi langkah investigasi, bukan memaksakan diagnosis. |
| Time to useful evidence | Waktu sejak event diterima sampai pengguna memperoleh bukti/tindakan yang dinilai membantu, termasuk generation awal yang gagal. |
| Alert burden | Jumlah pesan per episode, pesan yang di-snooze/dismiss, dan penilaian relevansi oleh penerima. |
| Resource per incident | Token, durasi CPU/GPU/provider, retry, serta biaya aktual/estimasi bila tersedia. |

Usulan corpus awal: 60 kasus terpisah dari tuning, terdiri dari 20 error ber-stack-trace, 10 error tanpa stack trace, 10 masalah dependency/konfigurasi, 10 versi kode tidak cocok/bukti tidak cukup, dan 10 failure/replay/overload pipeline. Gunakan sedikitnya dua service dan beberapa revision; jangan menilai generalisasi bahasa yang tidak masuk corpus.

Usulan gate awal, belum merupakan hasil pengujian atau janji produk:

- Tidak ada pelanggaran scope akses, citation karangan yang lolos, atau silent loss setelah durable acceptance pada fixture ketahanan.
- Localization hit@5 minimal 90% pada kelompok known-code yang didukung.
- Minimal 80% diagnosis pada kasus yang memang dapat dijawab dinilai berguna oleh reviewer; laporkan jumlah sampel dan perbedaan penilaian.
- Kasus dengan versi tidak cocok selalu diberi label yang benar; kasus insufficient evidence dinilai juga terhadap klaim penyebab yang tidak didukung, bukan label saja.
- Kualitas dibandingkan dengan baseline log-only dan retrieval deterministik tanpa LLM, menggunakan model/config/hardware yang dicatat. Untuk pilot manusia, bandingkan waktu triage tugas sebanding; jangan mengatribusikan seluruh perbaikan MTTR kepada Arsys tanpa data.

Angka di atas adalah starting point evaluasi, perlu ditinjau sesudah dataset pilot tersedia. Dataset kecil tidak membuktikan reliabilitas produksi; laporkan hasil absolut dan kategori kegagalan.

### RV-03 — Pisahkan deteksi, insiden, dan keputusan mengirim alert

Dasar saat ini: FR-04 dan FR-10 sudah memiliki grouping/cooldown, tetapi belum ada aturan user-facing untuk error yang perlu membangunkan orang.

Tambahkan tiga keputusan berbeda: **catat event**, **buka/update insiden**, dan **kirim alert**. Log `ERROR` tidak otomatis berarti gangguan berprioritas tinggi.

- Policy per service meliputi severity, first occurrence, laju kejadian, environment, service criticality, maintenance window, snooze dengan expiry, dan digest untuk noise berulang.
- Alert urgent yang ditentukan rule/operator dikirim segera setelah durable detection, tanpa menunggu indeks atau LLM. Diagnosis menyusul sebagai update. Deadline 60 detik saat ini boleh menjadi fallback untuk kategori nonurgent, bukan hambatan semua kategori.
- Severity berasal dari bukti/rule dan criticality. Jika tidak ada bukti dampak, tampilkan impact unknown; confidence LLM tidak meningkatkan severity.
- Suppression harus tetap mencatat occurrence dan alasan; tidak menyembunyikan health failure Arsys sendiri.
- Uji fan-out besar, banyak fingerprint baru, dan maintenance berakhir. Cooldown satu insiden saja tidak cukup mengendalikan ribuan insiden berbeda.

Prinsip meminimalkan alert yang tidak memerlukan tindakan konsisten dengan pembahasan monitoring dan alerting dalam [Google SRE](https://sre.google/sre-book/monitoring-distributed-systems/). Aturan konkret di atas adalah usulan untuk Arsys.

### RV-04 — Alur manusia dan feedback yang tervalidasi

Dasar saat ini: FR-09 memiliki resolve, tetapi belum ada acknowledge, ownership, atau verifikasi hasil. Input LLM dapat memasukkan insiden lama, tanpa membedakan dugaan lama dari solusi yang terbukti.

- Pisahkan status `open/acknowledged/resolved` dari assignment, snooze, status analisis, dan status delivery. Tidak perlu bot interaktif di semua kanal; endpoint/CLI awal cukup.
- Delivery sukses berarti provider menerima pesan, bukan seseorang telah membaca atau menangani insiden.
- Simpan actor/time, owner, diagnosis feedback (`useful`, `incorrect`, `insufficient`), actual cause jika diketahui, tindakan yang dicoba, dan verification evidence opsional.
- Resolve boleh dilakukan tanpa mengetahui akar masalah, tetapi harus menyimpan reason. Tidak adanya log baru tidak otomatis membuktikan perbaikan berhasil.
- Insiden/solusi lama diberi `hypothesis`, `human_confirmed`, `rejected`, atau `unverified_resolution`. Hanya bukti yang dikonfirmasi boleh disajikan sebagai solusi yang pernah terbukti; hipotesis tetap dapat menjadi konteks dengan label.
- Reuse mempertimbangkan service, revision, dependency/config context, dan waktu. Dilarang membangun feedback loop dengan menganggap keluaran LLM sebelumnya sebagai ground truth.

Acceptance: diagnosis yang ditandai salah tidak muncul sebagai confirmed fix pada kasus berikutnya. Resolve dan acknowledge tidak menghapus histori. Relapse dapat membuka episode baru yang tertaut, tanpa menganggap solusi sebelumnya masih berlaku.

### RV-05 — Provenance runtime lebih dari commit

Dasar saat ini: mapping commit dan fallback sudah baik. Yang belum lengkap adalah kontrak kredibilitas metadata dan identitas runtime nonkode.

- Tetapkan precedence metadata: deployment record dari principal tepercaya, resource metadata dari collector terkonfigurasi, lalu attribute aplikasi yang belum terverifikasi. Pesan log bebas tidak boleh memilih repository atau menaikkan izin.
- Simpan image digest/release, build ID bila ada, config revision/feature-flag identity nonrahasia, dan dependency version yang tersedia. Nilai rahasia tidak perlu diambil untuk membuktikan perubahan konfigurasi.
- Bedakan `source_revision_verified` dari `runtime_context_complete`. Commit cocok tidak berarti konfigurasi cocok atau akar penyebab terverifikasi.
- Simpan fakta perubahan deployment/config yang diketahui pada timeline; jangan menyatakan perubahan sebagai penyebab hanya karena waktunya berdekatan.
- Event saat rolling deployment atau datang terlambat dipetakan ke instance/release asal. Jika terdapat konflik, status `version_conflict` dan bukti konflik terlihat.

Acceptance: dua instance dengan commit sama tetapi config revision berbeda tetap dapat dibedakan; log terlambat dari release sebelumnya tidak dianalisis memakai release terbaru.

### RV-06 — Budget, fairness, dan overload

Dasar saat ini: queue terpisah, concurrency, retry, dan backpressure sudah disebut. Belum ada kebijakan pembagian kapasitas, biaya, atau kapan diagnosis dihentikan karena sudah terlalu lama.

- Batasi job/token atau durasi provider per project/service/window, serta maksimum reanalysis per insiden dan jumlah evidence expansion.
- Pisahkan budget indexing dan diagnosis. Terapkan fairness antarlayanan, prioritas incident urgent, serta kapasitas minimum untuk health/notification.
- Definisikan deadline end-to-end berdasarkan freshness, bukan hanya timeout satu panggilan. Retry, repair prompt, dan follow-up semuanya mengonsumsi budget yang sama.
- Saat budget habis, simpan insiden dan status `analysis_deferred`/`budget_exhausted`; alert sesuai policy masih dapat dikirim tanpa LLM.
- Tentukan hard limit inbox bytes, queue depth, payload, snapshot storage, dan pending jobs. Penolakan HTTP tidak boleh berupa respons accepted. Sumber streaming yang tidak dapat direplay harus menampilkan gap/loss yang diketahui.
- Usulan mode overload: hentikan indexing nonurgent terlebih dahulu, gabungkan analisis duplikat, tunda diagnosis berprioritas rendah, dan pertahankan jalur pemberitahuan error penting.
- Benchmark menggunakan jumlah fingerprint unik, model latency, burst duration, codebase size, dan jumlah service. Target 100 event/detik dengan 1% error belum menentukan beban LLM tanpa informasi tersebut.

Acceptance: satu service mengirim burst selama layanan kedua menghasilkan satu error urgent; layanan kedua tetap mendapat jatah sesuai target uji, tanpa menyembunyikan backlog/loss pada layanan pertama.

### RV-07 — Coverage, event-time, dan replay

Dasar saat ini: health, gap, timestamp, dan checkpoint sudah ada. Perlu kontrak yang membedakan downtime aplikasi, sumber yang sunyi, dan Arsys yang kehilangan visibility.

- Tampilkan last successful source contact, last event observed, backlog age, cursor status, parser failure rate, dan expected/observed workload coverage. Ketiadaan log saja tidak membuktikan collector gagal.
- Sediakan pemeriksaan Arsys dari luar proses/database Arsys, sehingga kegagalan total Arsys tidak hanya dilaporkan melalui antreannya sendiri.
- Definisikan `occurred_at`, `observed_at`, `received_at`, allowed lateness, dan clock-skew handling. Grouping/reopen memakai event-time yang tervalidasi, sementara deadline job memakai waktu sistem penerima.
- Backfill/replay memiliki trigger dan policy eksplisit. Default menyimpan/menganalisis tanpa mengirim alert urgent untuk kejadian lama; operator dapat memilih replay dengan delivery dalam scope terbatas.
- Canonical model mempertahankan trace/span IDs, resource attributes, dan severity semantics. Ini tidak mengharuskan implementasi receiver OTLP penuh pada pilot. Field tersebut selaras dengan [OpenTelemetry Logs Data Model](https://opentelemetry.io/docs/specs/otel/logs/data-model/).
- Jaminan retention/replay harus spesifik per adapter. Kubernetes memiliki rotasi log dan keterbatasan akses riwayat container; Arsys tidak dapat menjanjikan mengambil kembali semua log yang sudah tidak tersedia di sumber. [Kubernetes Logging Architecture](https://kubernetes.io/docs/concepts/cluster-administration/logging/)

Acceptance: source sengaja diputus, log datang terlambat, dan replay setelah restore menghasilkan status yang benar tanpa memperlakukan seluruh event lama sebagai insiden urgent baru.

### RV-08 — Kebijakan data berlaku sampai saat pengiriman

Dasar saat ini: redaction, otorisasi, egress, dan retention sudah ada. Gap-nya adalah lifecycle saat izin/secret/policy berubah setelah job dibuat.

- Tetapkan policy per project untuk provider LLM/embedding, kanal tujuan, dan detail yang boleh keluar. Default notifikasi cukup berisi ringkasan dan referensi; cuplikan source memerlukan kebijakan eksplisit.
- Worker memeriksa izin saat retrieval, provider call, dan delivery. Snapshot konfigurasi lama berguna untuk audit, tetapi tidak mengalahkan pencabutan akses saat ini.
- Tambahkan destination allowlist dan pemisahan admin/operator/viewer/ingestion permissions. Tidak perlu membangun platform IAM sendiri untuk pilot.
- Saat repository aksesnya dicabut atau secret ditemukan dalam evidence: blokir penggunaan/pengiriman lebih dulu, lalu lakukan quarantine/purge pada source text, embedding/cache, evidence, delivery payload, serta cache Git sesuai policy.
- Immutability adalah larangan perubahan biasa; bukan larangan pencabutan/penghapusan data sensitif. Simpan audit tombstone tanpa mengulang isi rahasia. Backup mengikuti expiry/purge procedure yang terdokumentasi; jangan menjanjikan penghapusan instan di salinan eksternal.
- Policy baru tidak dapat menarik kembali seluruh pesan yang sudah diterima pihak luar; batas ini harus terlihat dalam operasi incident response data.

Prompt injection melalui log atau repository tetap memerlukan test adversarial meskipun LLM tidak memiliki tool eksekusi: output bisa diarahkan menghasilkan saran keliru atau menyalin data sensitif. Ini sejalan dengan risiko instruksi berbahaya dalam konten eksternal pada [OWASP Prompt Injection](https://genai.owasp.org/llmrisk/llm01-prompt-injection/).

### RV-09 — Kontrak solusi dan risiko tindakan

Dasar saat ini: FR-08 telah meminta langkah perbaikan/verifikasi. Tambahkan struktur agar saran dapat dipakai manusia secara bertanggung jawab:

- Pisahkan `diagnostic_steps`, `temporary_mitigation`, dan `proposed_fix`.
- Setiap tindakan menyebut target, prasyarat yang diketahui/tidak diketahui, risiko (`read_only`, `changes_state`, `destructive`), hasil yang diharapkan, dan cara verifikasi.
- Tindakan yang mengubah state membutuhkan catatan rollback atau penjelasan jika rollback tidak tersedia. Default ketika bukti lemah adalah investigasi, bukan command perubahan production.
- Perbaikan kode yang diusulkan harus menunjuk evidence yang relevan. Lokasi munculnya error tidak otomatis dipakai sebagai lokasi patch.
- LLM tidak boleh mengklaim command sudah dijalankan, patch sudah diuji, atau error sudah selesai tanpa evidence dari tindakan manusia/sistem yang benar-benar terjadi.

Acceptance: fixture database connection refused tidak boleh menghasilkan instruksi drop/recreate database sebagai perbaikan biasa. Contoh dengan dependency timeout harus membedakan mitigasi, dugaan masalah dependency, dan bukti kode aplikasi.

### RV-10 — Retrieval tambahan ketika bukti awal kurang

Dasar saat ini: retrieval satu kali, budget 8 items, 6.000 token, dan ekspansi lokal satu hop adalah default yang wajar. Belum ada alur terkontrol untuk meminta bukti yang ternyata hilang.

- Tambahkan hasil `needs_more_evidence` dengan permintaan bertipe: simbol, file/range, log time window, atau runbook ID. Server memutuskan izin, scope, dan budget; LLM tidak mengeluarkan URL/path bebas untuk diakses.
- Usulan awal maksimal satu putaran tambahan per generation; jika tetap tidak cukup, selesai dengan abstention/investigation steps.
- Runbook dan konfigurasi nonrahasia dapat menjadi evidence dengan owner, applicability, revision, dan expiry. Prioritaskan runbook manusia yang sesuai service daripada solusi historis yang belum diverifikasi.
- Evidence baru menghasilkan bundle turunan dengan lineage; bundle yang sudah dipakai tidak dimutasi diam-diam.

Ini P1: pilot tetap dapat menggunakan single-pass retrieval dan memberi tahu informasi yang masih dibutuhkan. Jangan menjadikannya alasan langsung membangun autonomous agent yang dapat menjelajah filesystem/jaringan.

### RV-11 — Korelasi lintas service

Dasar saat ini: trace/request ID disimpan, tetapi proses korelasinya belum ditentukan.

- Pertahankan insiden per service dan tambahkan relasi `possibly_related` berdasarkan trace ID, dependency terdaftar, deployment event, atau window waktu dengan alasan yang tersimpan.
- Kesamaan pesan atau waktu saja tidak membuktikan root cause bersama; jangan merge otomatis secara permanen.
- Pencarian evidence lintas service memerlukan binding dan izin eksplisit. Relasi A→B tidak otomatis membuka seluruh repository B kepada pemilik A.
- Kebutuhan minimal P0 adalah mempertahankan correlation fields; timeline lintas service dan diagnosis gabungan dapat P1.

Acceptance: payment gagal dan checkout mencatat timeout dapat ditampilkan terkait tanpa menyatakan baris timeout checkout sebagai bug yang pasti harus diubah.

### RV-12 — Recovery dan operasi jangka panjang

Dasar saat ini: backup migrasi, retry worker, dan retention telah dibahas; belum ada requirement recovery layanan lengkap.

- Tetapkan RPO/RTO sebagai keputusan deployment, uji restore database termasuk source snapshot, jobs, policy, dan evidence; jangan hanya memeriksa backup file terbentuk.
- Restore menggunakan recovery epoch/replay guard agar outbox hasil backup tidak membanjiri kanal dengan alert lama. Status external send yang tidak diketahui harus tetap ditandai ambiguous.
- Ukur storage per log window, revision, vector, evidence, dan job attempt. Tetapkan retention serta cleanup untuk revision capture gagal, snapshot parsial, dan orphaned jobs.
- Upgrade memiliki job payload schema compatibility, drain/cancel policy, dan rollback. Worker versi lama tidak boleh mengeksekusi payload versi baru yang tidak dikenal.
- Normal retention menghormati pin, tetapi pin harus memiliki lifecycle dan audit supaya deployment lama tidak menahan semua artifact selamanya.

## 3. Koreksi konkret pada desain saat ini

| ID | Aturan saat ini / lokasi | Masalah | Revisi yang disarankan |
|---|---|---|---|
| EC-01 | CODEBASE_JOBS §4: snapshot hanya dapat dipakai setelah semua embedding wajib siap | Error dengan exact stack frame harus menunggu embedding meskipun file yang benar sudah tersimpan. Fallback embedding hanya membantu setelah snapshot pernah siap. | Pisahkan source/text index readiness dari semantic index readiness. Publikasikan manifest source/text lengkap secara atomik; izinkan exact/symbol/text retrieval pada snapshot tersebut, dengan `semantic_unavailable`. Embedding completion menghasilkan readiness/profile artifact tersendiri yang dipin, bukan mengubah evidence lama. |
| EC-02 | ARCHITECTURE §6 dan CODEBASE_JOBS §4: scope baru hanya memilih ready; retired hanya boleh untuk pin lama | Log terlambat atau reanalysis baru untuk commit historis yang masih disimpan tidak dapat memilih snapshot retired. | Pisahkan integritas (`ready/invalid`) dari default selection (`active/retired`) dan availability (`available/purged/revoked`). Revision historis yang available dan valid dapat dipilih secara eksplisit; retired hanya melarang fallback otomatis. Revoked selalu ditolak. |
| EC-03 | ARCHITECTURE §5: fallback 60 detik | Jika dibaca sebagai aturan semua alert, insiden urgent tertahan oleh analisis. | Definisikan policy immediate detection alert versus deferred digest/diagnosis; timer hanya fallback sesuai kelas notifikasi. |
| EC-04 | Requirement diagram §3 menampilkan simpan insiden setelah LLM | Bertentangan dengan arsitektur yang benar-benar menyimpan insiden sebelum analisis. Implementer bisa membuat alur yang kehilangan insiden saat model gagal. | Ubah diagram requirement menjadi deteksi → durable incident/job → retrieval/LLM → update analysis → delivery. |
| EC-05 | Registry CODEBASE_JOBS §5 belum memuat semua job yang dipakai arsitektur | `log.process`, timer fallback, dependency resolution, source lease recovery, dan cleanup inbox tidak memiliki kontrak registry yang lengkap. | Satu registry authoritative: type/schema version, queue, dedupe key, timeout, retry classification, next-stage transaction, cancellation, dan recovery. Jelaskan scheduler task versus queue job. |
| EC-06 | Immutable evidence dan pinned config versus pencabutan akses | Artifact/payload yang sudah terbentuk dapat tetap dipakai sesudah izin berubah jika hanya config snapshot yang diperiksa. | Policy enforcement saat penggunaan/send, revocation/quarantine path dan audit tombstone; provenance config tetap tersimpan untuk audit. |

EC-01 tidak berarti menggunakan manifest source yang separuh berhasil tanpa label. Source/text publication tetap atomik dan coverage-nya tervalidasi; kemampuan semantik yang terpisah dapat belum tersedia. Model ini perlu diselaraskan di requirement, snapshot schema, dan retrieval dependency sebelum implementasi.

EC-02 tidak berarti mempertahankan snapshot tanpa batas. Historical selection hanya berlaku selama retention/izin memungkinkan; jika purged, hasilnya `revision_unavailable` dan kebutuhan re-acquisition mengikuti policy.

## 4. Batas pilot yang disarankan

Scope Docker, Kubernetes, Loki, HTTP, Git, tiga kanal notifikasi, dan berbagai bahasa tetap merupakan target produk. Namun menjadikan semuanya syarat pilot pertama memperlambat validasi apakah diagnosis benar-benar berguna.

Usulan urutan validasi, bukan pembatalan scope yang diminta:

| Tahap | Cakupan | Gate |
|---|---|---|
| A — Bukti kode | Satu project, 1–2 service, bahasa utama Go sesuai basis kode saat ini; local/Git revision; fixture error | File/baris/teks/revision benar, isolasi teruji, abstention benar. |
| B — Pilot operasional terbatas | Satu jalur log yang memang sudah dimiliki tim, satu kanal pilihan tim, owner dan feedback, urgent/basic suppression, budget | Pengguna dapat triage dan memberi outcome; tidak ada alert storm atau kehilangan state yang tersembunyi. |
| C — Perluasan integrasi | Docker/Kubernetes/Loki/HTTP dan Discord/Telegram/Slack sesuai requirement; bahasa berikutnya dipilih dari kebutuhan pilot | Contract test tiap adapter, support matrix dan reliability gate per lingkungan. |
| D — Diagnosis lebih kaya | Runbook, bounded evidence expansion, korelasi lintas service, event platform bila diperlukan | Manfaat tambahan terbukti pada corpus dan penggunaan nyata. |

Loki yang sudah terintegrasi dapat dipakai untuk tahap B jika memang sumber tim tersedia. Jika tim memakai Docker langsung, pilih Docker. Keputusan sumber/kanal pertama harus mengikuti lingkungan pengguna, bukan sekadar mana yang mudah diimplementasikan.

Untuk pilot backend tanpa dashboard, sediakan CLI/readable API untuk status service, detail insiden, acknowledge, feedback, dan resolve. Jangan memaksa pengguna membaca JSON kompleks untuk setiap diagnosis; rendered report sederhana sudah cukup.

## 5. Tambahan acceptance scenario

| ID | Skenario | Hasil target |
|---|---|---|
| RA-01 | Preflight service dengan repo salah atau deployment belum diindeks | Status menjelaskan masalah; tidak menandai diagnosis ready. |
| RA-02 | LLM dan embedding mati saat error urgent masuk | Error tetap durable, alert urgent berjalan, exact/text evidence tetap digunakan jika tersedia. |
| RA-03 | Ribuan fingerprint baru dari service A, satu error urgent service B | Budget/fairness bekerja; perilaku overload dan latency B terukur. |
| RA-04 | Maintenance window/snooze aktif lalu kedaluwarsa | Kejadian tetap dicatat; policy expiry dan escalation dapat diprediksi. |
| RA-05 | Diagnosis sebelumnya ditandai salah | Tidak menjadi confirmed fix; reviewer dapat melihat koreksi. |
| RA-06 | Provider menerima pesan tetapi belum ada manusia merespons | Delivery sent; incident masih unacknowledged. |
| RA-07 | Event terlambat dari release historis yang valid tetapi retired | Memakai revision asal yang masih available, atau menyatakan unavailable; tidak memakai HEAD diam-diam. |
| RA-08 | Kanal atau izin provider dicabut saat job sudah queued | Worker menolak egress; audit alasan tersimpan tanpa secret. |
| RA-09 | Collector terputus sementara aplikasi tidak mengeluarkan log | Source-contact/coverage health membedakan dua keadaan; monitor eksternal dapat mendeteksi Arsys mati. |
| RA-10 | Restore backup berisi notification jobs lama | Recovery policy mencegah alert storm dan mencatat delivery yang ambigu. |
| RA-11 | Config revision berbeda walau code commit sama | Evidence menyimpan perbedaan; code-version verified tidak ditampilkan sebagai root-cause verified. |
| RA-12 | Evidence awal tidak cukup | Hasil meminta investigasi atau bounded expansion; tidak mengarang file atau mengklaim sudah memperbaiki masalah. |

## 6. Keputusan produk yang masih membutuhkan konteks pengguna

Review dapat dilakukan tanpa jawaban ini, tetapi scope pilot dan target kapasitas perlu menggunakannya:

1. Tim/service mana yang pertama memakai Arsys; bahasa/runtime dan sumber log mana yang benar-benar tersedia?
2. Apakah deployment sudah memiliki mapping image/release ke commit, dan siapa yang dapat mendaftarkannya dari CI?
3. Siapa penerima alert pertama, tindakan apa yang diharapkan, dan kapan sebuah alert dianggap tidak berguna?
4. Apakah source/log boleh dikirim ke provider eksternal, serta kanal mana yang boleh memuat detail kode?
5. Berapa volume/burst log, jumlah service/repository, ukuran codebase, dan kapasitas inference yang tersedia?

Rekomendasi tindakan berikutnya: adopsi EC-01 sampai EC-06 sebagai revisi desain, tetapkan scope pilot dan evaluator, lalu ubah RV P0 menjadi requirement bernomor serta test yang dapat dijalankan. Tunda penambahan integrasi lanjutan sampai alur pertama menghasilkan bukti dan solusi yang dinilai berguna.

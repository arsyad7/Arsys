# Requirement Refactor Arsys

Status: baseline requirement v2 setelah penetapan scope oleh pengguna pada 10 Oktober 2026. Keputusan produk mengikuti instruksi pengguna; nilai operasional awal adalah keputusan desain yang harus diuji. Dokumen ini menetapkan perilaku target, bukan klaim fitur sudah tersedia.

Patokan desain implementasi: [ARCHITECTURE.md](ARCHITECTURE.md). Detail pengambilan repository, indexing, dan job pencarian/pembacaan kode: [CODEBASE_JOBS.md](CODEBASE_JOBS.md).

Urutan pelaksanaan: [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md). Pengujian, perbaikan bug, code review, dan gerbang antar fase: [QA_STRATEGY.md](QA_STRATEGY.md). Review sebelumnya adalah riwayat usulan; keputusan scope dalam dokumen ini lebih tinggi prioritasnya.

## 1. Tujuan produk

Arsys adalah asisten alert dan diagnosis error aplikasi. Arsys menerima log dari berbagai lingkungan, mendeteksi dan mengklasifikasikan error, mencari bukti pada source code yang diindeks di PostgreSQL + pgvector, menggunakan LLM untuk menyusun kemungkinan root cause dan solusi yang dapat dicoba, lalu mengirim hasilnya ke kanal notifikasi. Batas alur produk adalah notifikasi; investigasi lanjutan dan penyelesaian masalah dilakukan manusia di luar Arsys.

Pengguna utamanya adalah developer dan tim operasional yang ingin mengetahui: error apa yang terjadi, aplikasi mana yang terdampak, bagian kode mana yang mungkin terkait, mengapa error terjadi, dan tindakan apa yang dapat dilakukan.

Keberhasilan produk diukur dari ketepatan bukti dan kegunaan solusi, waktu sampai notifikasi, serta jumlah notifikasi berulang yang berhasil ditekan. Skor confidence dari LLM saja tidak cukup untuk menilai keberhasilan.

## 2. Ruang lingkup dan asumsi

Requirement eksplisit dari kebutuhan pengguna:

- Menerima log dari Docker, Kubernetes, dan sumber lain.
- Menyimpan indeks codebase di PostgreSQL + pgvector.
- Menghubungkan error dengan bagian kode yang relevan.
- Menghasilkan diagnosis dan solusi menggunakan LLM.
- Mengirim notifikasi ke Discord, Telegram, Slack, dan kanal tambahan melalui adapter.
- Memisahkan pencatatan error, pengelompokan kejadian, dan keputusan mengirim alert; menyediakan onboarding serta preflight per service.

Di luar scope rilis ini: auto-remediation, eksekusi command, patch/PR otomatis, assignment/ticketing, acknowledge oleh manusia, resolve workflow, pengumpulan feedback pengguna sebagai fitur produk, dan verifikasi bahwa manusia telah menyelesaikan masalah. Data kontak tim dapat dipakai untuk routing tanpa menjadi sistem penugasan. Evaluasi diagnosis oleh QA adalah proses development, bukan workflow feedback produk.

Asumsi kerja untuk versi awal:

- Backend tetap menggunakan Go; tidak membutuhkan dashboard untuk menyelesaikan alur utama.
- Satu instalasi digunakan oleh satu organisasi, dengan beberapa project, service, repository, dan environment. Isolasi SaaS multi-tenant belum menjadi target.
- Docker dan Kubernetes memiliki adapter langsung. Loki tetap didukung sebagai sumber log teragregasi. Sumber lain dapat mengirim event melalui HTTP sebelum memiliki adapter khusus.
- Repository berasal dari direktori lokal/mount yang diizinkan atau Git melalui acquisition job. Implementasi dimulai dari local source, kemudian Git sync manual/terjadwal dan pemicu deployment. Sinkronisasi melalui webhook dapat menyusul. Detail ini ditetapkan pada desain arsitektur setelah penyusunan requirement awal.
- Ollama menjadi provider awal yang mempertahankan kemampuan sekarang. Kontrak provider memungkinkan penggunaan LLM dan embedding provider lain.
- Arsys memberikan saran beserta bukti dan ketidakpastian. Tidak ada klaim seluruh root cause selalu dapat dipastikan atau semua solusi pasti menyelesaikan error tanpa diuji manusia.
- Error dapat berasal dari kode, konfigurasi, jaringan, dependency, atau infrastruktur. Arsys tidak wajib menemukan baris kode untuk setiap error.

## 3. Alur utama

```mermaid
flowchart TD
    Sources[Docker / Kubernetes / Loki / HTTP] --> Normalize[Normalisasi dan penyamaran data sensitif]
    Normalize --> Detect[Deteksi error dan pengelompokan insiden]
    Detect --> Incident[Commit episode error dan job secara atomik]
    Incident --> Policy[Kebijakan alert]
    Policy --> Urgent[Delivery alert urgent tanpa menunggu LLM]
    Incident --> Jobs[Antrean analisis persisten]
    Repos[Repository dan identitas versi kode] --> Index[Chunking dan embedding]
    Index --> PG[(Teks kode dan pgvector dalam PostgreSQL)]
    Jobs --> Retrieve[Pemetaan service dan pencarian bukti kode]
    PG --> Retrieve
    Retrieve --> LLM[Diagnosis dan solusi dengan LLM]
    LLM --> Result[Simpan diagnosis dan bukti]
    Result --> Delivery[Antrean pengiriman notifikasi]
    Urgent --> Channels[Discord / Telegram / Slack / adapter lain]
    Delivery --> Channels[Discord / Telegram / Slack / adapter lain]
```

Contoh: service `checkout` di production mengeluarkan exception dengan stack trace. Arsys memetakan service ke repository dan commit yang sedang berjalan, mencari fungsi yang disebut pada stack trace, lalu memperluas konteks dengan pencarian semantik. LLM menyusun dugaan penyebab dan langkah perbaikan dengan referensi kode. Hasil tersimpan sebagai insiden dan dikirim ke kanal tim checkout.

Jika source code belum diindeks atau tidak sesuai versi deployment, Arsys tetap mencatat insiden dan mengirim diagnosis terbatas dengan penjelasan bukti yang belum tersedia.

## 4. Requirement fungsional

### FR-01 — Registrasi sumber log

- Administrator dapat mendaftarkan, mengaktifkan, menonaktifkan, dan memeriksa kesehatan sumber log.
- Setiap sumber memiliki ID stabil, tipe adapter, project, environment, konfigurasi koneksi, filter workload/service, dan referensi credential.
- Adapter mendukung koneksi ulang dan penyimpanan posisi pembacaan jika protokol sumber memungkinkan.
- Stream terputus tidak boleh menghentikan adapter lain. Gap yang diketahui harus dicatat dan ditampilkan.
- Satu sumber dapat mengawasi beberapa workload tanpa mengharuskan konfigurasi nama pod secara manual untuk setiap instance.

### FR-02 — Adapter log versi awal

| Adapter | Perilaku wajib |
|---|---|
| Docker | Membaca stdout/stderr container terpilih, menyertakan identitas container dan label, serta mengikuti restart dan pergantian container yang sesuai filter. |
| Kubernetes | Menemukan workload melalui cluster, namespace, dan label; mengikuti log tiap container serta pergantian pod; membawa identitas workload dan container. |
| Loki | Mengambil log berdasarkan label dan rentang waktu dengan checkpoint serta overlap yang dapat dideduplikasi. |
| HTTP ingestion | Menerima event tunggal atau batch dari agent/aplikasi lain, dengan autentikasi, validasi skema, batas payload, dan hasil penerimaan yang jelas. |

Istilah "listen" mencakup streaming, polling bertahap, dan penerimaan push. Core pipeline tidak boleh bergantung pada Loki atau konsep pod Kubernetes.

Log aplikasi dan event platform adalah jenis data berbeda. Membaca Kubernetes Events, metrics, atau traces dapat ditambahkan kemudian; versi awal tidak boleh mengklaim bahwa semua kegagalan platform akan muncul dalam stdout/stderr aplikasi.

### FR-03 — Normalisasi dan konteks log

- Format internal minimum: event ID, waktu kejadian dan penerimaan, source ID/type, project, service, environment, level, message, serta attributes.
- Metadata opsional mencakup cluster, namespace, workload, pod, container, host, trace/request ID, logger, release, commit, dan image digest.
- Mendukung log JSON dan plain text. Baris stack trace yang terpecah harus dapat digabung menjadi satu event dengan batas ukuran dan waktu.
- Level terstruktur diprioritaskan; parser/rule dapat mengenali level dan error dari teks bila field level tidak tersedia.
- Simpan cuplikan log sebelum/sesudah error dengan batas jumlah, ukuran, dan waktu. Konteks setelah error tidak boleh menahan analisis tanpa batas.
- Log mentah dalam jumlah besar tidak wajib disimpan di pgvector. PostgreSQL menyimpan event/konteks terpilih dan insiden sesuai retention; pgvector terutama digunakan untuk pencarian codebase.

### FR-04 — Deteksi dan pengelompokan error

- Rule deteksi dapat dikonfigurasi per service/sumber: level, exception, pola teks, serta pola pengecualian untuk noise.
- Gunakan fingerprint stabil dari project, service, environment, jenis error, dan stack frame/pesan yang dinormalisasi. Timestamp dan request ID tidak boleh membuat error identik menjadi insiden baru.
- Pisahkan deduplikasi event dari pengelompokan insiden: pembacaan ulang event yang sama tidak menaikkan occurrence count; kejadian baru dari error yang sama menaikkannya.
- Error berbeda pada service atau pod yang sama tetap dapat menghasilkan insiden berbeda.
- Simpan occurrence count, first seen, last seen, sampel terbaru, dan versi deployment terkait.
- Window pengelompokan, cooldown notifikasi, dan pemicu analisis ulang dapat dikonfigurasi. Perubahan versi, bukti baru, atau peningkatan dampak dapat memicu analisis ulang.
- Gunakan episode otomatis: kejadian dengan fingerprint yang sama dalam window aktif digabung; setelah inactivity window, kejadian baru menjadi episode baru yang tertaut. Penutupan window hanya berarti tidak ada event dalam window, bukan masalah telah diselesaikan manusia.

### FR-05 — Pemetaan service ke codebase

- Konfigurasi memetakan project + service + environment ke satu atau lebih repository dan subdirektori yang relevan, termasuk monorepo.
- Pemetaan versi menghubungkan release/image digest ke commit atau snapshot kode. Branch saja tidak dianggap sebagai identitas versi immutable.
- Setiap indeks memiliki identitas commit atau snapshot, waktu pengindeksan, dan status kesiapan.
- Bila versi deployment tidak diketahui, fallback ke indeks aktif harus diberi label `version_unverified` pada hasil dan notifikasi.
- Bila pemetaan service tidak ditemukan, hasil berstatus bukti tidak mencukupi. Pencarian lintas repository lain tidak dilakukan secara diam-diam.
- Precedence sumber versi: deployment record dari principal yang berizin, metadata collector terkonfigurasi, kemudian metadata aplikasi yang belum terverifikasi. Pesan log tidak dapat menentukan scope repository atau izin.
- Simpan config revision/build ID/dependency version nonrahasia bila tersedia; jangan mengambil nilai secret untuk membandingkan konfigurasi. Konflik versi diberi `version_conflict`; kesesuaian commit bukan bukti root cause.
- Log terlambat dan rolling deployment memakai release asal event. Revision historis yang valid, masih tersedia, dan diizinkan dapat dipilih eksplisit meskipun sudah tidak menjadi default.

### FR-06 — Pengindeksan codebase

- Ingestion berjalan sebagai job asynchronous yang status dan progresnya persisten serta dapat ditelusuri setelah restart.
- Simpan teks chunk, repository, identitas versi, path relatif, rentang baris, bahasa, jenis chunk, nama simbol bila tersedia, content hash, dan embedding.
- Pertahankan parsing berbasis AST untuk Go. Bahasa lain minimal menggunakan chunk berdasarkan blok baris; parser tambahan dapat diperluas.
- Chunking memiliki batas ukuran dan menyertakan konteks yang berguna, seperti signature, import, komentar, dan konfigurasi terkait bila memungkinkan.
- Hormati konfigurasi include/exclude; abaikan binary, dependency hasil unduhan, build artifact, dan file rahasia secara default.
- Ingestion ulang menggunakan hash untuk menghindari embedding ulang konten yang tidak berubah dan menangani file yang dihapus.
- Bangun snapshot source/text baru terpisah dan publikasikan secara atomik setelah semua file eligible dan chunk tervalidasi. Kegagalan tidak boleh menghapus snapshot valid sebelumnya.
- Kesiapan source/text terpisah dari kesiapan indeks semantik. Kode yang sudah lengkap dan valid tetap dapat dicari melalui path/simbol/teks ketika embedding belum siap atau gagal, dengan status `semantic_unavailable`.
- Job/request membedakan sukses, sukses sebagian, gagal, dan dibatalkan. Source/text parsial tidak dipublikasikan; kegagalan semantik hanya menonaktifkan jalur vector untuk profile tersebut, tidak membatalkan source/text yang sudah valid.
- Simpan provider/model/version dan dimensi embedding. Vektor yang tidak kompatibel tidak boleh dibandingkan; pergantian model dapat memerlukan reindex.

### FR-07 — Menemukan kode yang terkait error

- Retrieval wajib dibatasi ke project, service, repository, dan versi yang sesuai sebelum menentukan kandidat kode.
- Gabungkan pencarian path/nomor baris dari stack trace, simbol/fungsi, kecocokan pesan error, dan similarity embedding di pgvector.
- Referensi stack trace diprioritaskan bila dapat dipetakan ke source yang tersedia. Path container/build dapat dipetakan ke path repository melalui konfigurasi.
- Untuk source hasil kompilasi/minifikasi yang tidak dapat dipetakan, tampilkan keterbatasan; jangan menyajikan nomor baris tebakan sebagai bukti.
- Ambil konteks tambahan yang relevan di sekitar kandidat, misalnya pemanggil, konfigurasi, atau dependency, dalam batas ukuran prompt.
- Simpan alasan pemilihan kandidat, metode pencarian, skor bila tersedia, dan referensi kode yang benar-benar dipakai untuk analisis.
- Sistem boleh menghasilkan `no_code_match`. Similarity tinggi menunjukkan relevansi kandidat, bukan kepastian akar masalah.
- Setiap analisis mempin source/text snapshot dan semantic index/profile bila tersedia. Penyelesaian embedding setelah retrieval tidak mengubah evidence lama; reanalysis membuat generation baru.

### FR-08 — Diagnosis dan solusi dengan LLM

- Input mencakup error yang telah dinormalisasi, konteks runtime, versi kode, dan potongan source yang ditemukan. Riwayat diagnosis disimpan untuk audit, tetapi tidak digunakan sebagai confirmed fix atau ground truth. Retrieval otomatis solusi historis ditunda sampai ada sumber verifikasi di luar workflow produk yang sekarang.
- Output terstruktur minimal: ringkasan, kategori masalah, dugaan akar penyebab, bukti, lokasi kode terkait, dampak yang diketahui/diperkirakan, langkah investigasi/perbaikan, cara verifikasi, tingkat keyakinan beserta alasan, dan informasi yang masih dibutuhkan.
- Referensi kode harus menunjuk chunk/file/baris dalam input analisis. Referensi yang tidak dapat diverifikasi ditolak atau ditandai, bukan ditampilkan sebagai lokasi pasti.
- Bedakan fakta log, dugaan LLM, dan saran tindakan. Jika informasi tidak cukup, berikan langkah investigasi yang spesifik.
- Solusi dapat berupa perubahan kode, konfigurasi, dependency, atau tindakan operasional. Command yang disarankan tetap berupa teks untuk ditinjau manusia.
- Skema output divalidasi. Respons tidak valid menggunakan retry terbatas; kegagalan akhir tercatat sebagai `analysis_failed`.
- Provider, model, timeout, batas token/konteks, concurrency, dan retry dapat dikonfigurasi.
- Provider LLM dan embedding dapat diganti secara independen. Catat identitas model dan versi prompt untuk setiap analisis.
- Jika LLM gagal, insiden tetap tersimpan dan notifikasi error dapat dikirim dengan status "analisis belum tersedia"; hasil diagnosis yang datang kemudian dikirim sebagai pembaruan.

### FR-09 — Episode error dan riwayat diagnosis

- Simpan identitas sumber/service, fingerprint, severity, occurrence count, first/last seen, batas window episode, status analisis, log evidence, referensi snapshot kode, dan riwayat diagnosis.
- Status episode (`active/quiet` berdasarkan observasi), job analisis, dan delivery dipisahkan. `quiet` tidak berarti resolved atau sehat.
- API menyediakan daftar/filter, detail, dan permintaan analisis ulang. API v1 tidak menyediakan acknowledge, assignment, resolve, atau feedback pengguna. Endpoint resolve lama mengikuti kontrak deprecation migrasi, bukan menjadi fitur target baru.
- Asal pemicu harus tepat: otomatis, manual, atau replay. Analisis dari watcher tidak boleh disimpan sebagai pemicu manual.
- Analisis ulang menambah versi hasil sehingga riwayat sebelumnya tetap dapat diperiksa.
- Kebijakan severity menggunakan rule dan bukti dampak; confidence LLM tidak langsung menentukan severity.

### FR-10 — Notifikasi multi-kanal

- Versi awal mendukung Discord, Telegram, dan Slack melalui adapter terpisah.
- Routing berdasarkan project, service, environment, severity, dan jenis error; satu insiden dapat dikirim ke beberapa tujuan.
- Pesan berisi ID insiden, service/environment, ringkasan error, frekuensi, waktu, diagnosis, referensi kode bila ada, solusi, status bukti, dan status analisis.
- Jika dashboard belum tersedia, ID insiden dan referensi detail API tetap cukup; tautan source repository dapat disertakan bila dikonfigurasi.
- Formatter menyesuaikan batas panjang dan escaping setiap kanal, serta menonaktifkan mention massal dari log atau output LLM.
- Cooldown menekan pesan berulang; eskalasi severity dan diagnosis yang baru tersedia dapat menghasilkan pembaruan.
- Kegagalan satu kanal tidak membatalkan pengiriman ke kanal lain. Setiap tujuan memiliki status, jumlah percobaan, jadwal retry, dan error terakhir.
- Hormati rate limit provider, gunakan retry dengan backoff, dan sediakan pengiriman ulang untuk kegagalan akhir.
- Gunakan kunci delivery internal berdasarkan insiden, versi notifikasi, dan tujuan. Bila provider tidak mendukung idempotency, dokumentasikan kemungkinan duplikasi akibat timeout setelah pesan diterima provider.
- Penambahan kanal baru tidak boleh memerlukan perubahan pada logika deteksi atau diagnosis.
- Provider menerima pesan berarti delivery berhasil secara teknis, bukan bukti manusia sudah membaca atau menangani error. Tidak ada pelacakan penanganan manusia dalam scope ini.
- Alert urgent berdasarkan rule dikirim setelah deteksi tersimpan tanpa menunggu indeks/LLM. Analisis tersedia kemudian menghasilkan pembaruan; kelas nonurgent dapat menunggu diagnosis sampai deadline fallback.

### FR-11 — Antrean dan pemulihan kegagalan

- Event yang dinyatakan diterima harus sudah tersimpan secara durable. Untuk pull/stream, checkpoint hanya maju setelah event tersimpan.
- Penjadwalan analisis dan notifikasi menggunakan job/outbox persisten. Event/insiden dan pekerjaan lanjutannya harus tersimpan secara atomik atau melalui mekanisme rekonsiliasi yang teruji.
- Worker menggunakan lease/claim agar pekerjaan dapat dipulihkan setelah crash. Pemrosesan ulang harus idempotent pada perubahan state internal.
- Log ingestion, analisis LLM, dan pengiriman notifikasi memiliki antrean/concurrency terpisah agar LLM lambat tidak langsung menghentikan penerimaan log.
- Antrean dan buffer memiliki batas. Saat penuh, terapkan backpressure atau penolakan eksplisit; kehilangan event tidak boleh disembunyikan.
- Retry dibatasi; pekerjaan gagal permanen tetap dapat diperiksa dan diulang melalui operasi yang terkontrol.

### FR-12 — Onboarding, preflight, dan support matrix

- Konfigurasi service mengikat project, environment, sumber log otoritatif, repository/subdir, metadata deployment, provider, serta kanal/routing. Kontak tim hanya metadata routing.
- Preflight memeriksa konektivitas/izin, parsing contoh, pemetaan release, source/text readiness, semantic readiness, kemampuan provider, serta validitas destination. Kegagalan menjelaskan langkah perbaikan yang spesifik.
- Status preflight meliputi `ready`, `degraded`, dan `blocked` per kemampuan; kegagalan semantik tidak otomatis memblokir alert dan pencarian exact/text.
- Uji notifikasi dan synthetic error hanya dikirim ketika operator memicunya secara eksplisit ke tujuan pengujian, tidak otomatis saat startup/preflight read-only.
- Support matrix membedakan collect, parse, semantic search, dan source-line mapping. Go AST menjadi kemampuan awal yang diuji; file bahasa lain boleh diindeks tetapi kualitas diagnosisnya harus dilaporkan sesuai coverage pengujian.
- API/CLI dengan output terbaca cukup; dashboard tidak menjadi syarat rilis.

### FR-13 — Kebijakan error dan alert

- Keputusan terpisah: catat event, bentuk/update episode, dan kirim/suppress/rangkum alert. Level ERROR tidak otomatis berarti urgent.
- Rule deterministik menggunakan error class, environment, laju kejadian, service criticality, dan bukti dampak. Severity tidak ditentukan oleh confidence LLM.
- Dukung maintenance window serta suppression sementara dengan expiry dan alasan. Ini adalah kebijakan notifikasi, bukan acknowledge atau resolve.
- Cooldown, digest, maksimum pesan per destination/window, dan eskalasi diatur eksplisit. Occurrence tetap tercatat ketika pesan disuppress.
- Sediakan route fallback yang diizinkan untuk kegagalan delivery; jika tidak tersedia, status gagal terlihat. Arsys tidak memilih kanal baru tanpa konfigurasi.
- Pengakhiran episode hanya berbasis inactivity. Rekap kejadian dapat dikirim sesuai policy tanpa menyatakan masalah telah diperbaiki.

### FR-14 — Budget, fairness, dan deadline

- Pisahkan kapasitas indexing, retrieval, LLM, dan notifikasi. Terapkan batas project/service, fairness antarservice, serta prioritas urgent dengan aging agar pekerjaan lain tidak kelaparan selamanya.
- Batas mencakup token/konteks atau durasi provider, concurrency, reanalysis per episode, antrean, ukuran inbox, request, dan repository. Repair/retry mengonsumsi budget yang sama dengan generation asal.
- Saat budget habis, insiden tetap tercatat dan dapat dinotifikasi dengan `analysis_deferred` atau `budget_exhausted`; jangan menerima event secara sukses sebelum durable commit.
- Deadline end-to-end memiliki hasil eksplisit: siap, terbatas, ditunda, atau gagal. Provider lambat tidak menahan worker notifikasi.
- Mode overload menghentikan indexing nonurgent terlebih dahulu, menekan analisis duplikat, kemudian menunda analisis berprioritas rendah. Event loss/gap sumber yang diketahui tidak disembunyikan.

### FR-15 — Coverage, event-time, dan replay

- Tampilkan last successful source contact, last event, backlog age, parser failure, coverage workload, cursor, dan gap yang diketahui. Sumber sunyi tidak otomatis dianggap gagal.
- Pisahkan occurred/observed/received time; timestamp yang terlalu menyimpang diberi flag dan menggunakan fallback yang terdokumentasi. Deadline job memakai clock penerima.
- Replay/backfill diberi trigger eksplisit, tetap dideduplikasi, dan secara default tidak mengirim alert live untuk event historis. Live delivery saat replay membutuhkan parameter/policy operator yang eksplisit.
- Pertahankan trace/span/request IDs dan resource attributes bila tersedia, tanpa mewajibkan diagnosis lintas service atau receiver OTLP penuh pada rilis ini.
- Sediakan health probe yang dapat dipantau dari luar Arsys. Kegagalan total database/proses tidak hanya mengandalkan notification queue milik Arsys.

### FR-16 — Kebijakan data, revocation, dan retention

- Otorisasi setiap tahap memakai scope project/repository serta policy egress saat ini. Config snapshot untuk audit tidak mengalahkan pencabutan izin yang lebih baru.
- Provider dan destination harus terdaftar; konten notifikasi default berupa ringkasan tersamarkan dan referensi. Cuplikan kode hanya jika policy project/destination mengizinkan.
- Revocation/quarantine memblokir retrieval/provider call/delivery tertunda sebelum cleanup data. Source, vector/cache, evidence, payload, cache Git, dan backup tercakup kebijakan data yang terdokumentasi.
- Immutability melindungi histori normal; pencabutan akses/purge tetap dapat dilakukan dengan audit tombstone tanpa isi sensitif. Pesan yang telah diterima provider eksternal tidak dijamin dapat ditarik kembali.
- Retention membedakan inbox, episode, diagnosis/evidence, snapshot, job attempts, dan delivery. GC tidak menghapus pin aktif; pin memiliki lifecycle/expiry untuk mencegah penumpukan tanpa batas.
- Restore memiliki recovery mode agar outbox lama tidak otomatis membanjiri kanal. Kompatibilitas job payload/schema diuji saat upgrade.

### FR-17 — Kontrak diagnosis dan solusi

- Jawaban menyatakan root-cause hypothesis dengan evidence, bukan kepastian tanpa bukti; `insufficient_evidence` adalah hasil yang valid.
- Pisahkan langkah investigasi, mitigasi sementara, dan proposed fix. Sertakan target, prasyarat, risiko perubahan state, hasil yang diharapkan, dan langkah verifikasi; tindakan berisiko menyertakan catatan rollback bila relevan.
- Jangan mengklaim command sudah dijalankan, patch sudah diuji, atau masalah sudah terselesaikan oleh Arsys. Semua tindakan disampaikan sebagai rekomendasi untuk manusia.
- Bedakan lokasi error diamati, kemungkinan penyebab, dan lokasi perubahan yang disarankan. Ketiganya tidak harus sama.
- Bahasa notifikasi default Bahasa Indonesia, dapat diatur per route; identifier kode dan pesan error asli tidak diterjemahkan. Terminologi/bentuk output tetap terstruktur untuk validasi.

## 5. Requirement nonfungsional

| ID | Requirement |
|---|---|
| NFR-01 | Core domain tidak bergantung pada Docker, Kubernetes, Loki, Ollama, atau kanal notifikasi tertentu. Integrasi berada di adapter. |
| NFR-02 | Konfigurasi divalidasi saat startup: nilai interval/concurrency/batch harus valid; credential dirujuk melalui secret/env, tidak dikembalikan oleh API. |
| NFR-03 | Endpoint ingestion dan operasi administrasi menggunakan autentikasi serta otorisasi yang sesuai. Scope project/repository diterapkan pada pencarian dan operasi data. |
| NFR-04 | Akses sumber log dan repository memakai izin minimum yang diperlukan. Direktori ingestion dibatasi ke root yang diizinkan, termasuk pemeriksaan symlink/path traversal. |
| NFR-05 | Secret dan data sensitif disamarkan sebelum penyimpanan bukti, pengiriman ke model, dan notifikasi. Isi log/kode diperlakukan sebagai data tidak tepercaya, bukan instruksi bagi LLM. |
| NFR-06 | Panggilan provider eksternal hanya memakai tujuan dan credential yang dikonfigurasi administrator. Kebijakan pengiriman kode ke provider eksternal dapat dinonaktifkan. |
| NFR-07 | Sediakan structured log, correlation ID, metrik ingestion lag, queue depth, error rate, durasi retrieval/LLM, retry, dan keberhasilan delivery. Jangan mencatat credential atau seluruh prompt sensitif pada log operasional. |
| NFR-08 | Health/readiness membedakan dependency inti gagal dan adapter/channel tertentu terganggu. Satu kanal notifikasi gagal tidak menjadikan semua fungsi tidak tersedia. |
| NFR-09 | Retention terpisah untuk cuplikan log, insiden, versi kode, job, dan riwayat delivery. Penghapusan snapshot yang masih direferensikan harus menjaga bukti tersimpan atau menandainya sebagai tidak tersedia. |
| NFR-10 | Pengujian otomatis mencakup parser, fingerprint, pemetaan versi, retrieval, lifecycle job, output LLM, routing, dan retry; integrasi database/adapter diuji pada lingkungan terkontrol. |
| NFR-11 | Tiap fitur melalui implementasi, QA terhadap requirement, perbaikan bug dan retest, lalu code review independen. Temuan review kembali ke perbaikan/retest/review. Fase berikutnya hanya dimulai setelah gate fase sebelumnya PASS dengan bukti. |
| NFR-12 | Uji kualitas memisahkan detection, retrieval, citation, diagnosis, dan actionability. Model/profile/config/hardware/corpus dicatat; mocked provider tidak membuktikan kualitas model nyata. |
| NFR-13 | Recovery/restore diuji dengan RPO/RTO deployment yang dideklarasikan. Jobs, delivery intent, state source, dan evidence dipulihkan konsisten; status ambiguous eksternal tidak disamarkan sebagai sukses. |

Target kinerja harus diukur pada fixture dan hardware yang dicatat. Sebagai target awal untuk divalidasi, deteksi hingga enqueue memiliki p95 maksimal 5 detik setelah event diterima pada beban 100 event/detik dengan 1% error. Latensi provider log, LLM, dan kanal diukur terpisah. Target end-to-end ditetapkan setelah benchmark model; tidak diasumsikan sama untuk setiap provider.

## 6. Batas arsitektur target

Mulai dengan aplikasi Go modular dan worker yang dapat berjalan dalam proses yang sama. PostgreSQL dapat menyimpan state, job, dan outbox awal sehingga message broker tambahan belum wajib. Pemisahan deployment worker dapat dilakukan ketika beban memerlukannya.

Kontrak utama yang diperlukan:

- `LogSource`: menghasilkan event dan metadata checkpoint/acknowledgement sesuai kemampuan sumber.
- `LogNormalizer` dan `ErrorDetector`: membentuk event internal dan kandidat insiden.
- `ServiceCodeMapper`: menentukan repository serta snapshot kode dari identitas runtime.
- `CodeIndexer` dan `CodeRetriever`: mengelola snapshot dan mengambil bukti kode.
- `EmbeddingProvider` dan `LLMProvider`: memisahkan akses model dari use case.
- `IncidentRepository`, `JobStore`, dan `DeliveryStore`: menyimpan state dengan batas transaksi yang jelas.
- `Notifier`: merender dan mengirim pesan serta melaporkan hasil/error delivery per kanal.

Kontrak tersebut adalah tanggung jawab logis; signature Go dan struktur folder final ditentukan saat desain implementasi. Kontrak transaksi harus memungkinkan insiden dan outbox disimpan bersama.

Entitas minimum: `LogSource`, `ServiceMapping`, `Repository`, `CodeSnapshot`, `CodeChunk`, `SourceCheckpoint`, `ErrorEvent`, `Incident`, `Analysis`, `Job`, `NotificationRoute`, dan `NotificationDelivery`.

## 7. Acceptance criteria

| ID | Skenario | Hasil yang harus terbukti |
|---|---|---|
| AC-01 | Error dengan stack trace dari container Docker yang terdaftar | Insiden dibuat, repository/versi yang benar dipilih, referensi file/baris sesuai fixture, dan notifikasi berisi diagnosis serta solusi. |
| AC-02 | Pod Kubernetes berganti atau container restart | Adapter mengikuti instance baru; metadata tetap benar; gap yang tidak dapat dipulihkan dilaporkan. |
| AC-03 | Error dikirim lewat Loki dan HTTP pada fixture masing-masing | Keduanya menghasilkan format insiden yang sama tanpa asumsi wajib memiliki pod. |
| AC-04 | Satu event dibaca ulang 100 kali, lalu error yang sama benar-benar terjadi 100 kali | Replay dihitung satu event; occurrence baru menaikkan count; notifikasi mematuhi cooldown. |
| AC-05 | Dua jenis error berbeda muncul pada pod yang sama | Tidak tersatukan hanya karena identitas pod sama. |
| AC-06 | Dua service memiliki kode mirip pada repository/versi berbeda | Retrieval tidak mengambil bukti di luar scope yang dipetakan; versi deployment diprioritaskan. |
| AC-07 | Versi deployment tidak diketahui atau repository belum diindeks | Hasil menjelaskan keterbatasan dan tidak mengklaim file/baris sebagai akar penyebab terverifikasi. |
| AC-08 | Capture/text index baru gagal, atau embedding gagal sesudah text ready | Capture/text parsial tidak dipublikasikan; snapshot lama tetap valid. Text snapshot yang sudah lengkap tetap dapat dicari tanpa semantic index, dengan label degraded. |
| AC-09 | LLM timeout, output invalid, atau mengarang referensi file | Retry terbatas; referensi tidak sah tidak lolos validasi; insiden tetap tersimpan dengan status analisis yang tepat. |
| AC-10 | Satu kanal gagal/rate limited sementara dua lainnya sehat | Kanal sehat tetap menerima pesan; kanal gagal memiliki retry dan riwayat delivery tersendiri. |
| AC-11 | Proses mati setelah event diterima atau saat worker memproses job | Event durable diproses kembali; state internal tidak ganda; job tidak hilang. Ambiguitas delivery provider dicatat. |
| AC-12 | Log mengandung token, mention massal, atau instruksi untuk LLM | Token tersamarkan; mention tidak aktif; instruksi dalam log tidak mengubah aturan diagnosis atau memicu tindakan. |
| AC-13 | Error hanya berasal dari konfigurasi/infrastruktur tanpa bukti kode | Diagnosis menyebut keterbatasan, memberi langkah investigasi, dan tidak memaksakan kecocokan kode. |
| AC-14 | Episode otomatis, trigger manual/replay, inactivity, dan reanalysis | Asal pemicu benar; quiet tidak berarti resolved; riwayat tersimpan; API baru tidak menyediakan assignment/acknowledge/resolve. |
| AC-15 | Preflight service dengan mapping salah, model gagal, atau channel belum valid | Capability readiness dan alasan/action perbaikan akurat; preflight read-only tidak mengirim pesan. |
| AC-16 | Error urgent saat LLM/indexing tidak tersedia | Delivery intent dibuat atomik dengan episode/policy; alert berjalan tanpa LLM, diagnosis berikutnya menjadi update. |
| AC-17 | Maintenance/suppression expiry dan banjir fingerprint baru | Occurrence tidak hilang; cooldown/digest/batas route bekerja; expiry dan bypass urgent mengikuti policy. |
| AC-18 | Service A memenuhi budget analisis, service B mendapat error urgent | Fairness dan reserved capacity berjalan; backlog/loss/deferred status tercatat; alert B tidak menunggu LLM A. |
| AC-19 | Collector putus, aplikasi sunyi, clock skew, dan replay log lama | Keadaan dibedakan; sumber waktu/fallback jelas; replay tidak memicu live alert default. |
| AC-20 | Event dari revision retired tetapi valid dan available | Explicit historical selection berhasil dalam scope; purged/revoked menghasilkan alasan yang tepat. |
| AC-21 | Egress/repository policy dicabut saat job/payload sudah antre | Pemakaian dan pengiriman berikutnya ditolak; audit tidak mengandung secret. |
| AC-22 | Restore database dengan jobs/delivery lama dan pergantian versi worker | Recovery mode mencegah alert storm; unknown payload version ditolak; ambiguity eksternal tersimpan. |
| AC-23 | Bukti kurang, konfigurasi berbeda pada commit sama, atau solusi berisiko | Ketidakpastian/konteks diketahui terlihat; saran memiliki prasyarat dan verifikasi; tidak ada klaim eksekusi/resolution. |
| AC-24 | Feature/fase memiliki test gagal, requirement mismatch, atau review belum selesai | Status gate bukan PASS dan implementasi fase berikutnya tidak dimulai. |

Pengujian deterministik memakai fixture dan provider palsu untuk memeriksa alur. Evaluasi kualitas diagnosis memakai model yang benar-benar dikonfigurasi serta corpus error dengan lokasi kode dan penyebab yang diketahui. Ukur retrieval recall@k, ketepatan referensi, solusi yang dinilai dapat diterapkan, false positive, latensi, dan jumlah notifikasi; jangan mengganti evaluasi model dengan mock saja.

Baseline gate kualitas rilis untuk profile/model yang diklaim didukung:

- Minimal 60 kasus evaluasi held-out, terpisah dari corpus tuning: 20 stack trace dengan lokasi kode acuan, 10 error tanpa stack trace dengan lokasi acuan, 10 dependency/konfigurasi, 10 bukti tidak cukup/versi mismatch, dan 10 failure/replay/overload pipeline. Kategori dan label disimpan sebelum evaluasi; sekurangnya dua service dan beberapa revision.
- Localization hit@5 minimal 90% pada subset supported known-code yang eligible. Denominator, jumlah absolut, dan hasil per kategori wajib dilaporkan; kasus no-code tidak dibuang dari metrik abstention.
- Minimal 80% kasus answerable memiliki diagnosis/tindakan yang dinilai berguna menurut rubrik QA. Ini penilaian bukti dan kegunaan saran, bukan klaim solusi telah dijalankan atau berhasil di produksi.
- Pada corpus gate: nol pelanggaran scope, citation yang tidak ada di evidence, atau klaim eksekusi otomatis; version mismatch selalu ditandai. Kegagalan safety/correctness tidak dapat ditutupi rata-rata kualitas.
- Nilai ini adalah target penerimaan desain, bukan hasil saat ini. Setiap rilis/profile diuji dengan provider/model nyata, konfigurasi/hardware tercatat, dan baseline log-only/retrieval-only; konfigurasi yang belum diuji diberi status belum terverifikasi. Perubahan ambang harus memiliki alasan teknis terdokumentasi sebelum evaluasi ulang, tidak diturunkan diam-diam untuk meluluskan hasil gagal.

## 8. Tahapan development dan gerbang kualitas

Urutan authoritative F0–F7, rincian fitur, dependency, dan bukti gate berada di [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md). Prosedur bug → engineering fix → QA retest → code review → rework/retest/re-review berada di [QA_STRATEGY.md](QA_STRATEGY.md). Subagent dapat bekerja paralel hanya pada pekerjaan independen dalam fase aktif; penulis perubahan bukan satu-satunya pihak yang meluluskan hasil.

Dokumen selesai tidak berarti F0 atau fase implementasi lain telah PASS. Test yang tidak dijalankan atau terhalang lingkungan diberi NOT_RUN/BLOCKED, bukan dianggap berhasil. Temuan mismatch requirement yang aktif harus diselesaikan sebelum gate lulus; pekerjaan lanjutan yang benar-benar di luar scope dapat masuk backlog tanpa menyamarkan bug.

## 9. Perubahan terhadap implementasi sekarang

- Pisahkan `AnalyzerService` dari pengambilan log Loki: use case analisis menerima event/konteks yang sudah dinormalisasi.
- Pecah tanggung jawab `WatcherService` menjadi penerimaan log, deteksi, grouping, dan penjadwalan. Deduplikasi tidak lagi hanya berdasarkan namespace/pod.
- Ganti ingestion yang menghapus seluruh chunk repository di awal dengan snapshot terversi dan aktivasi setelah validasi.
- Persistensikan job ingestion dan analisis; jangan bergantung pada map di memori untuk pekerjaan yang harus pulih setelah restart.
- Tambahkan filter service/repository/versi pada retrieval dan validasi referensi output LLM.
- Tangani error repository secara eksplisit; respons sukses tidak boleh menutupi kegagalan menyimpan insiden.
- Perluas notifikasi menjadi delivery per kanal yang persisten dan tambahkan Discord.
- Perbarui README serta kontrak API. Endpoint yang dipertahankan harus memiliki perilaku kompatibel atau perubahan versi/deprecation yang jelas.
- Migrasi data lama mempertahankan insiden dan chunk yang ada; versi kode yang tidak diketahui diberi status legacy/unverified. Backup, validasi migrasi, dan prosedur rollback harus tersedia sebelum diterapkan ke data operasional.

## 10. Baseline teknis dan batas rilis

Principal engineer menetapkan baseline teknis pada [ARCHITECTURE.md](ARCHITECTURE.md), termasuk default resource, alert policy, retention, capability readiness, dan operasi runtime. Nilai tersebut divalidasi pada fase terkait; perubahan tercatat beserta regression test.

- Data deployment nyata yang masih harus diisi saat instalasi: daftar service/repository/environment, metadata release, endpoint/credential, kapasitas inference, serta destination yang diizinkan. Fixture development memakai data sintetis dan provider test tanpa mengirim ke pengguna nyata.
- Target rilis tetap mencakup Docker, Kubernetes, Loki, HTTP ingestion, Git/local source, pgvector, Ollama awal, Discord, Telegram, dan Slack. Fase awal boleh memakai subset untuk membuktikan alur; rilis penuh membutuhkan seluruh integrasi tersebut lulus gate.
- Ditunda ke backlog setelah rilis: receiver OTLP penuh, Kubernetes Events/metrics/traces collector, source maps khusus bahasa yang belum didukung, runbook retrieval, bounded evidence expansion tambahan, serta diagnosis lintas service. Metadata korelasi tetap dipertahankan.
- Assignment/acknowledge/resolve, feedback produk, serta auto-remediation bukan backlog implisit; penambahan fitur itu memerlukan perubahan scope pengguna.

Definition of done refactor: alur dari sumber log hingga notifikasi berjalan untuk seluruh integrasi versi awal, acceptance criteria lulus, kualitas diagnosis dievaluasi dengan bukti, migrasi dan pemulihan diuji, serta dokumentasi sesuai perilaku aktual.

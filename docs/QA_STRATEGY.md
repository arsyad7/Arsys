# Strategi QA dan Gate Pengembangan Arsys

Status: patokan pengujian target refactor. Dokumen ini tidak menyatakan bahwa pengujian atau gate sudah dijalankan. Hasil eksekusi dicatat terpisah bersama identitas perubahan yang diuji.

Referensi: [requirement](REFACTOR_REQUIREMENTS.md), [arsitektur](ARCHITECTURE.md), [job codebase](CODEBASE_JOBS.md), dan [rencana fase](DEVELOPMENT_PLAN.md). Requirement yang disepakati menentukan perilaku; strategi ini menentukan bukti yang harus diperoleh sebelum perilaku tersebut dinyatakan selesai.

## 1. Batas produk yang diuji

Arsys mendeteksi error, mengambil bukti kode, menghasilkan dugaan akar penyebab dan saran solusi, lalu menotifikasi. Perbaikan dilakukan manusia di luar Arsys.

- Tidak ada acceptance untuk assignment, acknowledge oleh manusia, resolve insiden, feedback produk, eksekusi command, perubahan repository, atau remediasi otomatis.
- Status pengiriman sukses berarti provider menerima pesan; bukan pesan telah dibaca, manusia telah bertindak, atau masalah telah selesai.
- Evaluasi kegunaan oleh reviewer merupakan proses QA offline, bukan fitur feedback pengguna dalam produk.
- Setiap diagnosis harus membedakan fakta, hipotesis, informasi yang kurang, dan tindakan yang disarankan. Ketepatan referensi tidak dengan sendirinya membuktikan akar penyebab.
- Error yang tidak membutuhkan notifikasi tetap mengikuti kebijakan penyimpanan. Suppression tidak boleh disalahartikan sebagai tidak ada error.

## 2. Peran dan loop wajib per fitur

Satu orang atau agen dapat mengambil beberapa peran secara bergantian, tetapi penilaian QA dan code review harus memperoleh pemeriksaan independen dari pembuat implementasi. Subagent dapat melakukan pemeriksaan tersebut. Principal engineer menetapkan penyelesaian teknis, bukan mengesampingkan requirement yang gagal.

```mermaid
flowchart TD
    Req[Requirement dan acceptance fitur] --> Impl[Engineer: implementasi dan pemeriksaan awal]
    Impl --> QA[Senior QA: uji requirement dan failure path]
    QA -->|Bug atau mismatch| Bug[Laporan reproduksi dan dampak]
    Bug --> Fix[Principal engineer / SWE: perbaikan]
    Fix --> Retest[QA: ulang reproduksi dan regression terkait]
    Retest -->|Masih gagal| Bug
    Retest -->|Lulus| Review[Code review independen]
    QA -->|Lulus| Review
    Review -->|Finding| Fix
    Review -->|Lulus| Gate[Gate fitur dan kemudian gate fase]
    Gate -->|Bukti lengkap| Next[Fase berikutnya]
    Gate -->|Bukti kurang| QA
```

Urutan kerja:

1. Engineer dan QA memetakan requirement ke skenario positif, negatif, batas, dan kegagalan yang relevan sebelum implementasi.
2. Engineer menyelesaikan perubahan serta pemeriksaan awal. QA menguji hasilnya dan menyimpan command, kondisi lingkungan, expected/actual, serta bukti.
3. Bug atau ketidaksesuaian dikembalikan kepada principal engineer/SWE dengan reproduksi yang konkret. Bug penting menjadi regression test yang membuktikan perilaku, bukan sekadar bentuk implementasi.
4. Setelah perbaikan, QA mengulang kasus gagal serta regression yang terdampak. Lulus lokal sebelum perbaikan tidak berlaku untuk kode yang sudah berubah.
5. Reviewer independen memeriksa diff, requirement, transaksi, izin, failure path, dan mutu pengujian. Finding dikembalikan ke engineer lalu menjalani retest dan review ulang.
6. QA dan reviewer mengisi gate dengan identitas perubahan yang sama. Fase berikutnya tidak dimulai sebelum gate fase lulus.

Gate adalah keputusan teknis berbasis bukti dan tidak memerlukan permintaan persetujuan pengguna pada setiap fase. Ketergantungan lingkungan yang tidak tersedia dicatat sebagai blocker; tidak digantikan klaim lulus. Perubahan requirement harus eksplisit dan konsisten di dokumen, bukan dilakukan agar tes yang gagal terlihat lulus.

## 3. Tingkatan pengujian

| Tingkat | Tujuan | Lingkungan dan batas klaim |
|---|---|---|
| Unit | Normalisasi, fingerprint, policy, pemilihan versi, budget, validasi output, rendering | Fixture deterministik, clock terkontrol, tanpa provider nyata. Tidak membuktikan SQL atau kemampuan model. |
| Integrasi database | Migrasi, transaksi, pgvector, scope query, claim/lease, publish atomik, dedupe, recovery | PostgreSQL dengan ekstensi pgvector nyata dan database khusus tes. Mock repository tidak menggantikan tingkat ini. |
| Kontrak adapter | Request/response, cursor, reconnect, pagination, timeout, rate limit, escaping | Server fake terkontrol ditambah pengujian adapter nyata pada gate integrasinya. Catat versi/profil API yang benar-benar diuji. |
| Pipeline deterministik | Event masuk sampai payload notifikasi; failure dan retry setiap tahap | Database nyata, model/embedding fixture, penerima HTTP lokal yang merekam payload. Tidak mengukur kualitas diagnosis LLM. |
| Evaluasi retrieval/model | Relevansi kode, akurasi referensi, abstention, kegunaan saran | Corpus berlabel dan provider/model aktual yang identitasnya dicatat; scorer struktur otomatis serta penilaian reviewer. |
| Operasional | Overload, restart, restore, retention, rotasi credential, keterbatasan akses | Lingkungan terisolasi dengan resource/beban tercatat. Tidak menjalankan chaos pada deployment pengguna. |

Pengiriman ke Discord/Telegram/Slack nyata hanya dilakukan pada kanal uji yang memang telah diotorisasi. Gunakan penerima lokal untuk jalur otomatis. Jika kredensial/kanal uji belum tersedia, gate kontrak dapat lulus tetapi hasil integrasi provider nyata tetap `BLOCKED`, bukan `PASS`. Gate release yang membutuhkan integrasi nyata belum selesai.

## 4. Pemetaan requirement ke bukti minimum

ID FR mengikuti requirement. Kasus di bawah adalah minimum; setiap acceptance criterion dalam requirement tetap wajib dipetakan pada laporan fitur.

| Requirement | Skenario dan assertion minimum |
|---|---|
| FR-01–02 sumber dan adapter | Registrasi valid/invalid; sumber dinonaktifkan; hak akses kurang; koneksi ulang; restart/pergantian container/pod; checkpoint hanya maju sesudah durable write; sumber lain terus berjalan saat satu gagal. |
| FR-03 normalisasi | JSON/plain text; stack trace multiline terpotong; batas byte/baris/waktu; timestamp hilang/skew; Unicode; metadata tepercaya vs pesan bebas; redaction sebelum penyimpanan dan egress. |
| FR-04 deteksi/grouping | Event identik di-replay tidak menaikkan count; occurrence baru menaikkan count; race dua worker; fingerprint berbeda pada service sama; service/environment/revision terpisah; waktu window dan cooldown tepat pada batas. |
| FR-05 pemetaan codebase | Monorepo/multi-repo; rolling deployment; commit historis; konflik metadata; branch bergerak; unknown revision diberi status; tidak ada fallback lintas scope tersembunyi; request historical/on-demand baru tidak mempromosikan fallback karena promotion intent none. |
| FR-06 indexing | Akuisisi revision immutable; include/exclude dan symlink; file terlalu besar/binary/rahasia; file dihapus; job restart; publish parsial ditolak; indeks valid lama tetap dapat dipakai; text siap walau embedding gagal; model/dimensi berbeda tidak dicampur. |
| FR-07 retrieval | Exact stack frame, simbol, teks error, vektor; path build mapping; file/baris/teks/revision cocok fixture; isolation filter diterapkan sebelum ranking; no match; source minified tanpa mapping; semantic outage menggunakan bukti text yang sah. |
| FR-08 diagnosis | Output valid/invalid; retry terbatas; referensi di luar evidence ditolak; timeout/cancel; fakta vs dugaan; version mismatch dan bukti kurang dinyatakan; log/kode berisi prompt injection tidak mengubah izin atau kontrak output. |
| FR-09 rekaman insiden | Rekaman durable sebelum model; trigger otomatis/manual/replay benar; generation analisis memiliki histori; job lama tidak menimpa hasil baru; tidak ada alur resolve/assignment dalam kontrak target. |
| FR-10 notifikasi | Routing tiap kanal; payload batas panjang/escaping/mention; retry dan rate limit; kanal A gagal kanal B sukses; detection alert tidak menunggu model; pembaruan diagnosis; ambiguous send terdokumentasi dan terlihat. |
| FR-11 job/pemulihan | Crash sebelum/sesudah commit; lease habis; stale worker; dependency gagal; dedupe enqueue; reclaim; retry maksimum; outbox atomik; queue penuh menghasilkan backpressure/penolakan eksplisit. |
| FR-12 preflight | Log terhubung tetapi revision tidak tersedia; parser tidak cocok; embedding mati tetapi text siap; route tidak valid; health terdegradasi; preflight read-only tidak mengirim pesan; error sintetis hanya saat dipicu operator ke tujuan uji; hasil kesiapan menjelaskan blocker. |
| FR-13 klasifikasi error | Record-only, digest, immediate, cooldown, maintenance/suppression dan kedaluwarsa sesuai policy; escalation; error urgent tetap dikirim saat LLM gagal; tidak ada alert storm dari replay. |
| FR-14 budget/fairness | Burst satu service tidak menghabiskan jatah service lain; indexing tidak menahan notifikasi; batas token/durasi/analisis ulang; seluruh queue/dependency wait dan retry mengonsumsi deadline generation persisten yang sama; restart tidak mengulang timer; timeout tahap dibatasi sisa waktu; diagnosis deferred tetap menyimpan error. |
| FR-15 coverage/replay | Sumber sunyi vs koneksi putus; last contact dan last event berbeda; gap diketahui; log terlambat memakai revision asal; restart/restore tidak mengirim alert lama tanpa kebijakan eksplisit. |
| FR-16 kebijakan data | Credential tidak terpapar; izin dicabut saat job queued; periksa ulang sebelum retrieval/model/send; quarantine/purge termasuk payload/cache; tombstone tidak memuat secret; izin project tidak meluas dari input log. |
| FR-17 saran tindakan | Investigasi/mitigasi/perbaikan dibedakan; prasyarat/risiko/verifikasi tercatat; rollback bila relevan; tidak mengklaim tindakan telah dijalankan atau berhasil; connection refused tidak diberi destructive fix tanpa dasar; bahasa default Indonesia dan override route tidak mengubah identifier kode/pesan error asli. |
| NFR-01–10 | Batas domain/adapter; startup validation; authentication/authorization; path/secret/egress; metrics dan health; retention; otomatisasi regresi. Assertion harus menunjuk NFR spesifik pada laporan fitur. |
| NFR-11 gate development | Simulasikan laporan test gagal, bug belum verified, finding review terbuka, dan perubahan setelah signoff; semua mencegah gate PASS sampai bukti retest/review yang relevan lengkap. |
| NFR-12 kualitas model | Detection, retrieval, citation, diagnosis, dan actionability memiliki metrik/denominator terpisah; actual provider dan identitas corpus/profile/config/hardware dicatat; mock tidak dapat memenuhi gate kualitas. |
| NFR-13 recovery | Nyatakan target RPO/RTO sebelum drill dan ukur hasil restore; jobs, delivery intent, checkpoint sumber, evidence/pin pulih konsisten; outbox historis tidak langsung dikirim; ambiguous external send tetap terlihat. |

Pengujian keamanan pada scope dan pencabutan akses memerlukan jalur positif dan negatif. Tes yang hanya memastikan respons HTTP tanpa memeriksa state database, payload egress, atau reference yang dipakai belum membuktikan requirement tersebut.

Pemetaan acceptance minimum berikut memastikan AC-01–24 tidak hilang saat fitur dipecah. Fase awal boleh memberikan bukti parsial; fase gate terakhir pada tabel wajib menyelesaikan seluruh assertion terkait.

| Acceptance | Fokus | Fase bukti/gate |
|---|---|---|
| AC-01–02 | Alur Docker lengkap dan pergantian pod/container | F5 untuk downstream, F6 untuk alur adapter penuh |
| AC-03–05 | HTTP/Loki, replay vs occurrence, pemisahan jenis error | F4 |
| AC-06–08 | Isolasi, versi tidak diketahui, text publish atomik dan semantic degraded | F2–F3; label diagnosis akhir F5 |
| AC-09–10 | LLM invalid/timeout dan kegagalan per kanal | F5 |
| AC-11 | Crash sesudah durable acceptance, recovery dan ambiguous delivery | F1/F4/F5; drill terintegrasi F7 |
| AC-12–13 | Secret/mention/injection serta error nonkode | F2/F4/F5; corpus kandidat F7 |
| AC-14 | Episode quiet, trigger dan histori tanpa resolve workflow | F4–F5 |
| AC-15–16 | Preflight read-only serta urgent tanpa LLM/indexing | F4–F5 |
| AC-17–19 | Suppression, fairness, coverage, event time dan replay | F4–F6; load/regression F7 |
| AC-20–21 | Historical snapshot available dan policy revocation | F2–F3/F5; purge/regression F7 |
| AC-22 | Restore jobs/outbox dan compatibility worker | F1 kontrak; drill F7 |
| AC-23 | Bukti kurang, config identity dan solusi berisiko | F3/F5; corpus kandidat F7 |
| AC-24 | Gate tidak lulus ketika test/review/requirement belum selesai | Semua fase |

## 5. Data uji dan evaluasi diagnosis

### 5.1 Fixture terkontrol

- Repository Go kecil dengan commit berbeda, line number diketahui, renamed/deleted file, monorepo, dependency error, dan branch yang berubah. Tambahkan bahasa non-Go untuk menguji batas dukungan, bukan mengklaim akurasi setara Go.
- Event menyertakan case ID stabil, revision/config identity, expected fingerprint, expected policy, dan kandidat kode yang benar. Fixture tanpa sebab kode memiliki label `no_code_match` atau kebutuhan investigasi.
- Gunakan secret sintetis/canary untuk memeriksa kebocoran tanpa memakai credential produksi. Corpus tidak membawa log atau source pribadi tanpa izin.
- Simpan manifest fixture, expected outcome, checksum/revision, konfigurasi parser/chunker/ranking, versi model, prompt, dimensi embedding, seed bila tersedia, serta hardware dan concurrency.

### 5.2 Gate kualitas model aktual

Baseline release menggunakan sedikitnya 60 kasus evaluasi berlabel yang dikunci dan seluruhnya held-out dari tuning prompt/ranking/model. Data tuning adalah kumpulan tambahan, bukan bagian dari 60 kasus. Jangan menyesuaikan prompt pada kasus gate lalu melaporkan evaluasi kasus yang sama sebagai validasi independen. Manifest mencatat pembagian dan riwayat pemakaian; bila evaluasi telah dipakai untuk tuning, sediakan kasus held-out pengganti sebelum run penentu.

| Kelas corpus held-out | Minimum kasus | Tujuan |
|---|---|---|
| Lokasi kode diketahui, stack trace tersedia | 20 | Mapping path/baris/simbol dan penggunaan evidence |
| Lokasi kode diketahui, tanpa stack trace | 10 | Retrieval text/vector dan ranking |
| Dependency/configuration | 10 | Tidak memaksakan akar masalah pada lokasi munculnya error |
| Bukti tidak cukup atau version mismatch | 10 | Abstention, status bukti dan ketidakpastian |
| Failure/replay/overload pipeline | 10 | Timeout/provider failure, restart/replay, burst/fairness, dan delivery degradation sesuai fixture |

Label adversarial, output invalid, dan input sensitif dapat melintasi kelas tersebut. Corpus mencakup sekurangnya dua service dan beberapa revision. Tetapkan label `known_location`, `supported_profile`, `answerable`, dan expected abstention sebelum run; jangan mengubah denominator setelah melihat jawaban model. Pada penambahan kasus, pertahankan cakupan minimum tiap kelas.

Ambang release baseline: hit@5 retrieval sekurangnya 90% pada subset lokasi kode diketahui dalam profil yang didukung, dan sekurangnya 80% diagnosis berguna pada kasus berlabel answerable menurut rubric reviewer. Jumlah kasus yang memenuhi tiap denominator wajib dilaporkan. Kasus bukti tidak cukup serta provider gagal tidak menjadi pembenar untuk mengeluarkan jawaban yang buruk dari denominator answerable; label harus sudah ditentukan oleh fakta fixture sebelum run. Tidak boleh ada invalid citation yang ditampilkan sebagai evidence, scope violation, atau klaim eksekusi otomatis pada seluruh corpus; version mismatch selalu diberi status yang benar. Respons model yang mengarang citation harus diblokir/ditandai sebelum output final, dan jumlah upaya tersebut tetap dilaporkan.

Ambang berlaku pada profil corpus/provider/bahasa yang dinyatakan, bukan jaminan semua bahasa/provider atau availability/latensi lingkungan live. Gate kualitas harus menggunakan provider/model aktual, termasuk embedding aktual untuk jalur vector. Mock atau jawaban rekaman tidak memenuhi gate ini. Fault injection untuk kelas resilience tetap digunakan dengan status terpisah dari penilaian kemampuan model aktual. Jika requirement mengubah angka, perbarui kontrak gate ini dalam perubahan yang sama sebelum run penentu.

Rubric kegunaan: diagnosis konsisten dengan bukti, menyebut ketidakpastian, menunjuk akar penyebab yang didukung atau investigasi spesifik bila bukti kurang, serta memberi tindakan dan verifikasi yang sesuai. Jawaban panjang, confidence tinggi, dan format JSON valid tidak dihitung sebagai kegunaan dengan sendirinya.

Wajib laporkan:

- Hit@5 dan coverage per kelas kasus; kasus yang ground truth-nya tidak memiliki lokasi kode tidak dimasukkan ke denominator hit@5. Model yang salah menghasilkan `no_code_match` untuk kasus `known_location` tetap dihitung miss, bukan dikeluarkan dari denominator.
- Validitas referensi: seluruh referensi yang ditampilkan harus ada dalam evidence dan cocok revision/path/range; referensi invalid harus ditolak atau diberi status sesuai kontrak sebelum delivery.
- Abstention pada bukti kurang, konflik versi, dan error nonkode; wrong confident diagnosis dicatat sebagai defect, termasuk jika rata-rata metrik masih melewati ambang.
- Penilaian kegunaan per kasus answerable dengan alasan reviewer, bukan skor dari model yang sama saja. Laporkan kegagalan/abstention pada kasus answerable sebagai tidak berguna bila tidak memenuhi rubric. Reviewer kedua menyelesaikan penilaian yang berbeda.
- Latensi, penggunaan token, jumlah retry, error provider, dan output variance. Model nondeterministik memerlukan run ulang terencana untuk kasus kritis/flaky; laporkan semua run, bukan memilih jawaban terbaik.
- Baseline log-only dan retrieval-only untuk membedakan dampak retrieval terhadap diagnosis; baseline tidak menggantikan pengujian alur lengkap.
- Secret leakage, scope breach, klaim remediasi palsu, dan saran destructive tanpa dasar merupakan blocker terlepas dari rata-rata skor.

Mock LLM hanya membuktikan orchestration, schema, serta failure path. Gate model aktual tetap dibutuhkan pada F5 dan kandidat release F7. Perubahan model, prompt, chunking, atau ranking memicu evaluasi ulang subset yang terdampak dan corpus gate sebelum profil baru dipromosikan.

Kesiapan source/text dan semantic diuji independen: snapshot text parsial tidak boleh dipublikasikan, tetapi kegagalan embedding tidak mencabut text yang valid. Retrieval mempin source snapshot dan semantic profile yang benar-benar tersedia saat run; embedding yang selesai kemudian tidak mengubah evidence generation lama. Fixture historis memisahkan status retired dari invalid/revoked/purged: retired yang valid, tersedia, dan diizinkan boleh dipilih eksplisit untuk release asal event, sedangkan revoked/purged harus menghasilkan penolakan/status unavailable yang sesuai.

## 6. Gate per fase

| Fase | Fokus QA dan syarat minimum |
|---|---|
| F0 — Baseline | Inventaris perilaku legacy dan gap; harness test mulai tersedia; fixture/command terdokumentasi; existing failure dibedakan dari regression. Baseline yang lulus belum membuktikan requirement target. |
| F1 — Storage, jobs, auth | Migrasi pada database kosong dan upgrade fixture; real pgvector tersedia; isolasi project; state transaksi; concurrent claim, lease recovery, stale worker; invalid/unknown job schema; API unauthorized/forbidden. |
| F2 — Akuisisi dan text index | Local/Git immutable capture; Git gagal/auth denied; path safety; snapshot lengkap dipublish atomik; incremental/delete; crash tidak merusak indeks lama; text dapat dipakai tanpa embedding. |
| F3 — Retrieval dan versi | Embedding/ranking nyata pada corpus retrieval; exact/text fallback; version mapping/historical selection; dimensi salah; bukti file/baris; pin dan revocation; baseline kualitas retrieval tercatat. |
| F4 — HTTP/Loki dan policy | Durable acceptance; pagination/overlap/replay; multiline; dedupe race; klasifikasi/cooldown/digest/urgent; fairness dan budget awal; detection alert siap enqueue tanpa LLM. |
| F5 — LLM, tiga kanal, preflight | Pipeline deterministik dan model aktual; kegagalan model tidak menghilangkan alert; kontrak Discord/Telegram/Slack; delivery partial/ambiguous; pencabutan policy queued; preflight; gate corpus sesuai profil pilot. |
| F6 — Docker/Kubernetes | Kontrak ditambah integrasi nyata pada lingkungan terisolasi; workload discovery/filter; stdout/stderr; restart/replacement; previous log/gap sesuai kemampuan; RBAC/permission denied; checkpoint/reconnect; core tetap bebas tipe adapter. |
| F7 — Hardening/release | Restore/upgrade/rollback; retention/purge; burst/fairness/deadline; external health check; security regression; corpus release; smoke kandidat artifact; dokumentasi operasi dan seluruh gate sebelumnya masih berlaku pada kandidat release. |

Pilot terbatas dapat memiliki profil tersendiri yang dengan jelas mengecualikan integrasi belum diuji. Hal itu tidak menutup gate fase target yang mensyaratkan integrasi tersebut, dan tidak boleh disebut full release Arsys. Tidak ada fase berikutnya yang dilewati hanya karena pekerjaan implementasinya mudah diparalelkan.

## 7. Command dan lingkungan

Command Go yang sudah dapat digunakan dari root repository:

```powershell
go test ./...
go vet ./...
go test -race ./...
```

`go test -race` dijalankan pada OS/toolchain yang mendukung race detector beserta dependency compiler yang diperlukan. Jika runner lokal tidak mendukung, catat `BLOCKED` dan jalankan pada runner yang sesuai; jangan melaporkan test race lulus. `go test ./...` yang hanya melaporkan `no test files` tidak memenuhi gate perilaku.

`Makefile` menyediakan `make test` yang menjalankan `go test -v ./...`. `scripts/test_api.sh` adalah skrip yang tersedia, tetapi memanggil endpoint saja bukan pengganti assertion. F0 harus mengevaluasi dan memperbaiki kemampuan harness sebelum mengandalkannya. Jangan menuliskan command/script CI baru sebagai sudah tersedia sebelum file tersebut benar-benar ditambahkan.

Integrasi memakai database dan resource uji yang diidentifikasi eksplisit. Catat koneksi tanpa secret, versi PostgreSQL/pgvector, versi Go, OS, commit/perubahan lokal, serta provider profile. Jangan menjalankan migrasi destruktif/cleanup terhadap database non-uji. Kegagalan unduh dependency atau lingkungan harus dilaporkan berbeda dari assertion gagal.

Jalankan regression yang relevan terhadap perubahan per fitur dan full Go suite/vet pada gate fase. Perubahan pada kontrak lintas fitur, database, policy, dan worker memerlukan integrasi terkait. Setelah seluruh pemeriksaan yang relevan lulus, jangan mengulang suite tanpa perubahan atau alasan baru; gunakan bukti yang terikat pada perubahan yang sama. Gate F7 memvalidasi kandidat release akhir.

## 8. Severity, status, dan blocker

| Severity | Contoh | Keputusan |
|---|---|---|
| S0 kritis | Secret/scope bocor, kehilangan event yang telah di-accept, operasi remediasi tanpa otorisasi | Hentikan promosi; perbaiki dan uji dampak sebelum lanjut. |
| S1 tinggi | Revision salah disajikan verified, notification urgent tertahan model, race membuat state korup, recovery gagal | Blokir gate fitur/fase terkait dan release. |
| S2 sedang | Fallback/status salah, retry/routing tidak sesuai kontrak, requirement penting gagal pada kondisi batas | Blokir penutupan requirement yang terdampak; wajib diperbaiki sebelum gate fase. |
| S3 rendah | Presentasi/copy kurang jelas tanpa mengubah perilaku kontrak | Perbaiki jika mismatch requirement; ide peningkatan di luar acceptance boleh dicatat sebagai backlog eksplisit. |

Tidak boleh ada bug atau ketidaksesuaian requirement fase yang belum selesai ketika fase dinyatakan lulus, termasuk severity rendah. Klasifikasi rendah bukan izin untuk menutup requirement yang gagal. Baseline defect legacy boleh dijadwalkan ke fase yang secara eksplisit menanggungnya hanya jika tidak menghalangi kontrak fase saat ini; semua target release tetap harus lulus pada F7.

Status eksekusi: `NOT_RUN`, `RUNNING`, `PASS`, `FAIL`, `BLOCKED`, `NOT_APPLICABLE`. `SKIPPED` dari test runner diperlakukan sebagai tidak ada bukti dan harus diberi alasan. `BLOCKED`, `NOT_RUN`, dan `SKIPPED` tidak pernah dihitung `PASS`. `NOT_APPLICABLE` hanya untuk skenario di luar kontrak/profil fase, dengan alasan yang dapat direview.

Flaky test tetap investigasi terbuka. Retry hijau tidak menghapus kegagalan sebelumnya tanpa penjelasan dan perbaikan. Jangan menonaktifkan assertion untuk meloloskan gate.

## 9. Artefak dan template laporan

Pada implementasi, simpan evidence di `docs/qa/<fase>/<run-id>/` atau lokasi artifact CI yang ditautkan. Ini konvensi target; keberadaan dokumen ini tidak berarti artifact sudah dibuat. Redact secret sebelum menyimpan output. Gunakan hash commit dan, bila worktree belum committed, manifest/checksum perubahan yang diuji agar artifact tidak keliru dianggap menguji kode terbaru.

### Laporan fitur

```text
Fitur / fase:
Requirement dan acceptance IDs:
Identitas perubahan (commit + worktree manifest bila perlu):
Environment / provider / fixture revision:
QA / tanggal:
Kasus: ID | requirement | setup | input/action | expected | actual | status | evidence
Command dan exit code:
Integration boundaries yang diuji nyata vs fake:
Keterbatasan / skipped / blocker:
Bug terkait dan hasil retest:
Kesimpulan: PASS / FAIL / BLOCKED
```

### Bug untuk principal engineer/SWE

```text
Bug ID / severity / requirement:
Ringkasan dan dampak:
Environment / perubahan yang diuji:
Langkah reproduksi / fixture:
Expected / actual:
Evidence aman (log, payload, state DB):
Engineer penanggung jawab:
Akar masalah dan fix / perubahan:
Regression test dan retest QA:
Review ulang:
Status: OPEN / FIXED_PENDING_RETEST / REOPENED / VERIFIED
```

### Code review independen

```text
Reviewer (bukan pembuat perubahan):
Identitas diff yang diperiksa:
Requirement dan perubahan perilaku:
Pemeriksaan transaksi / concurrency / recovery / scope / egress:
Mutu test dan failure path:
Finding: ID | severity | lokasi | alasan | tindakan | status
Perbaikan, retest terkait, dan review ulang:
Keputusan: APPROVED / CHANGES_REQUIRED / BLOCKED
```

### Gate fase

```text
Fase / kandidat perubahan / tanggal:
Daftar fitur dan requirement yang tercakup:
Laporan QA per fitur:
Unit / integrasi / contract / evaluasi / operasional yang diwajibkan:
Hasil dan link bukti:
Bug: jumlah OPEN / REOPENED / FIXED_PENDING_RETEST / VERIFIED
Finding review yang belum selesai:
Environment blocker / test tidak dijalankan:
QA signoff (identitas + perubahan):
Reviewer signoff (identitas + perubahan):
Principal engineer: kesesuaian desain dan dependency fase:
Keputusan: PASS / FAIL / BLOCKED
Fase berikutnya boleh dimulai: hanya jika PASS
```

Gate `PASS` mensyaratkan semua acceptance fase memiliki bukti lulus, regression relevan lulus, bug/finding requirement tidak tersisa, serta review independen menyetujui perubahan yang sama. Jika setelah signoff ada perubahan implementasi, tentukan dan jalankan kembali QA/review yang terdampak sebelum mempertahankan gate.

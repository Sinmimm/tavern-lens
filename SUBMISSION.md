# TavernLens — Paket Submission DoraHacks (SIAP SUBMIT minus deploy + konfirmasi user)

> Status paket: **SIAP SUBMIT — video final ada, repo terverifikasi.** Satu-satunya
> yang tertunda: deploy Onyx (faucet captcha, langkah user) + konfirmasi submit final
> user. Video final dibuat dari audit + diff LIVE (bukan dari deploy) dan dilabel jujur.
> Submit final butuh konfirmasi user.

## Proyek

- **Nama:** TavernLens
- **Tagline:** Deterministic on-chain realm auditor for Gno.land
- **Repo publik:** https://github.com/Sinmimm/tavern-lens
- **Commit:** `f333621` ("Run 2: CLI audit mode + version-diff (RuleSet v0.1.0)") — 5 file, 817 insertions
- **Branch:** main · 13 file + test CLI baru · Lisensi MIT
- **Hackathon:** Gnome Tavern (DoraHacks) — terdaftar sebagai `@eunolaaa`
- **Deadline submit:** 18 Des 2026 08:00 WIB (01:00 UTC)
- **Hadiah:** $40.000 GNOT (upfront $10.000 + retensi s.d. $30.000; pemenang wajib KYC)

## Deskripsi (untuk form DoraHacks)

TavernLens reads a realm's source **on-chain** — on Gno.land every realm is
stored as readable source, not bytecode — and runs a fixed set of audit
rules over it: dangerous fund-flow patterns, caller-identity mistakes,
realm/package import violations, and version diffs. Same input, same
report, every time. No LLM, no heuristics that change between runs.

Yang sudah dibangun (commit f333621, terverifikasi 2 Des 2026):
- `p/tavernlens` — pure checker package, RuleSet v0.1.0: TL-001 (OriginSend,
  High −40), TL-002 (IsUser() auth, Medium −20), TL-003 (pure package
  imports realm, Medium −20); Score 0–100. `gno test` 4/4 PASS.
- `r/demo` — demo target realm: counter dengan flaw disengaja (Reset() tanpa
  caller check, target rule TL-004 yang direncanakan). `gno test` 2/2 PASS.
- `cmd/tavernlens` — CLI `check <path>` (mirror aturan Gno, lokal).
  `check ./r/demo` → No findings, Score 100/100, exit 0.
- **`cmd/tavernlens` — CLI `audit <source>` (BARU, commit f333621):**
  laporan lengkap — findings, functions at risk, exported API, dependencies,
  summary + skor. Menerima direktori lokal ATAU path on-chain
  `gno.land/r/...` / `gno.land/p/...` yang di-fetch via ABCI `vm/qfile`
  ke RPC Onyx (default `https://rpc.onyx.testnets.gno.land:443`, 3 retry
  per query — RPC Onyx sering memutus koneksi). Terverifikasi live pada
  realm `gnometavern` di Onyx: 2 file, 25 fungsi, 1 temuan (TL-003),
  skor 80/100.
- **`cmd/tavernlens` — CLI `diff <old> <new>` (BARU, commit f333621):**
  version-diff dua versi realm (direktori lokal atau path on-chain):
  fungsi added/removed/changed, import added/removed, findings
  fixed/new/persistent (persistent = kandidat regresi TL-008), delta skor.
  Go test: `TestAuditLocalClean`, `TestAuditLocalDirty`, `TestDiffLocal`
  PASS; `TestAuditRemoteLive` PASS dengan `TL_AUDIT_LIVE=1`.
- `docs/rules.md` — katalog rule (implemented vs planned) + catatan
  keterbatasan TL-003 (substring check ikut menembak konstanta string
  seperti `RealmPath = "gno.land/r/..."` — temuan pada `gnometavern` di
  atas adalah contohnya; detector sama di checker Gno dan CLI, jadi
  laporan konsisten; perbaikan TL-003 kandidat v0.2.0).

## Deploy Onyx — STATUS: MENUNGGU PENDANAAN FAUCET

- **Chain:** Onyx testnet, chain-id `onyx-1`, RPC `https://rpc.onyx.testnets.gno.land:443`
  (live, height 1.548.433 saat cek 1 Des 2026 ~19:24 WIB).
- **Key testnet (fresh, dibuat run 2):** `tavernlens-onyx-deploy`
- **Alamat:** `g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8` — saldo 0 ugnot (terverifikasi
  ulang 3 Des 2026 via `gnokey query bank/balances`, `data: ""`).
- **Jalur deploy (sudah tervalidasi dry-run, exit 0):**
  - `gno.land/p/g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8/tavernlens` (4.142 byte, deposit ±414.200 ugnot)
  - `gno.land/r/g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8/demo` (1.059 byte, deposit ±105.900 ugnot)
- **Kebutuhan dana:** ±0,53 GNOT + gas (skrip deploy menolak jalan bila saldo < 600.000 ugnot).
- **Skrip deploy (siap, sudah diuji guard-nya):** `deploy-onyx.sh` di workdir run 2.
  Menjalankan: addpkg p/ → addpkg r/ → tunggu GPAS → qrender → call Increment
  → qrender → call Reset → qrender. Mencatat tx hash + blok ke `deploy-onyx.log`.
- **Langkah user yang dibutuhkan (SATU-SATUNYA yang tertunda):**
  1. Buka https://faucet.gno.land di browser
  2. Tempel alamat `g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8`
  3. Pilih testnet Onyx (onyx-1), selesaikan captcha (hCaptcha + reCAPTCHA), submit
  4. Beri tahu agen — deploy + verifikasi + footage Onyx dikerjakan setelahnya.

## Video demo

- **FINAL (3 Des 2026):** `docs/demo-video.mp4` di repo (72 dtk, 1920×1080, 30 fps,
  H.264, 848 KB, sha256 `2179fa70…a68d`). 7 slide: judul → 3 rule → audit LIVE
  realm `gnometavern` di Onyx (80/100, capture nyata 3 Des) → diff (capture nyata
  3 Des) → test lokal (go + gno PASS, 3 Des) → status deploy (dry-run OK, dana 0,
  langkah faucet) → repo/commit. Senyap (teks layar). QA: 3 frame dibaca visual,
  0 teks terpotong, 0 tofu.
- **DRAFT lama (1 Des):** `tavernlens-demo-draft-20261201.mp4` (50 dtk, 1280×720) di
  workdir run 2 — digantikan video final di atas.
- **Jujur di-label:** semua footage lokal ditandai "LOKAL", audit Onyx ditandai
  "ON-CHAIN via RPC Onyx", status deploy ditandai "belum ada realm TavernLens di
  Onyx". TIDAK ada footage AI, TIDAK ada klaim deploy sebelum terjadi.
- **Bila deploy berhasil sebelum 18 Des:** segmen Onyx (qrender + call) bisa
  ditambahkan sebagai video v2 — bukan syarat submit.

## Cara menjalankan (untuk reviewer)

Lokal (tanpa chain):
```sh
git clone https://github.com/Sinmimm/tavern-lens && cd tavern-lens
cd p/tavernlens && gno test ./...        # 4/4 PASS
cd ../../r/demo && gno test ./...         # 2/2 PASS
gnodev .                                  # http://localhost:8888, Render "Count: 0"
go run ./cmd/tavernlens check ./r/demo   # No findings. Score: 100/100
go run ./cmd/tavernlens audit ./r/demo   # full report: findings + functions + API + deps
go run ./cmd/tavernlens audit gno.land/r/<addr>/demo  # on-chain via Onyx RPC
go run ./cmd/tavernlens diff ./r/demo ./r/demo-v2     # version-diff
```

On-chain (setelah deploy):
```sh
# Lihat realm + paket di gnoweb Onyx:
#   https://onyx.testnets.gno.land/r/g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8/demo
#   https://onyx.testnets.gno.land/p/g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8/tavernlens
gnokey query vm/qrender -data "gno.land/r/g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8/demo:" \
  -remote https://rpc.onyx.testnets.gno.land:443
```

## Yang BELUM dibangun (jujur — jangan diklaim di submission)

- Deploy Onyx + footage deploy/call Onyx (menunggu faucet, di atas).
- Rule tambahan TL-004 s.d. TL-007 (lihat `docs/rules.md` — planned run 3).

Keputusan scope `audit` mode (opsi b, 2 Des 2026): **SUDAH DIBANGUN**
(commit f333621 — `audit` + `diff`, terverifikasi live di atas). Submission
kini boleh mengklaim kemampuan on-chain audit dengan jujur; yang tersisa
hanya deploy Onyx + video final.

## Checklist submit DoraHacks (koordinator)

- [x] Video FINAL dibuat + QA lolos (3 Des 2026, 72 dtk, 1920×1080) — di repo `docs/demo-video.mp4`
- [x] Test di-verifikasi ulang 3 Des 2026: `go test ./...` ok, `gno test` p/tavernlens + r/demo ok
- [x] 2 file untracked (`r/demo/cap-*.txt`) dipindah ke workdir — pkgdir bersih untuk addpkg
- [ ] Dana faucet masuk ke `g1dj3fd3z7eqwpdgdwd3n95uscf7h9l4snfuq8r8` (langkah user, di atas)
- [ ] Jalankan `./deploy-onyx.sh` → catat tx hash + blok + URL gnoweb Onyx (opsional sebelum submit)
- [ ] Verifikasi on-chain independen (qrender + call Increment/Reset) (opsional sebelum submit)
- [ ] Isi form DoraHacks (login @eunolaaa) → repo URL + commit + video + deskripsi
- [ ] Konfirmasi user → SUBMIT (deadline 18 Des 2026 08:00 WIB)
- [ ] Simpan bukti submit (screenshot + URL submission)

## Artefak run 2 (workdir)

`~/workspace/.jarvis/workflow-runs/gnome-tavern-run2-onyx/work/`
- `deploy-onyx.sh` + `deploy-onyx.log` (guard teruji: STOP saldo 0)
- `dryrun-addpkg-tavernlens.json` + `dryrun-addpkg-demo.json` (tx JSON valid, exit 0)
- `demo-video-plan.json` + `render-slides.py` + `slides/` + `tavernlens-demo-draft-20261201.mp4` + `qc-frames/`
- `cap-gno-test.txt`, `cap-cli-check.txt`, `cap-gnodev.txt` (capture nyata)
- `run-2-evidence.md` (log bukti lengkap per langkah)
- `SUBMISSION.md` (file ini)

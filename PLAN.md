# TavernLens — Plan

## Run 1 (done) — toolchain + scaffold

- [x] Go 1.27.4 + gno toolchain v1.8.0 installed under home (`~/go`, `~/.gno/bin`)
- [x] Hello counter realm: `gno test` PASS, renders under `gnodev` (localhost:8888)
- [x] Public repo `Sinmimm/tavern-lens` with this scaffold
- [x] Pure checker package v0 (TL-001/002/003) with tests
- [x] Demo target realm (intentionally flawed counter)
- [x] Thin Go CLI mirroring the Gno rules (`check` subcommand)

## Run 2 — Onyx deploy + on-chain fetch

- [ ] `gnokey add` dev key (local test key only, never a mainnet key)
- [ ] Faucet test GNOT for the Onyx testnet
- [ ] `gnokey maketx addpkg` for `p/tavernlens` (pure package)
- [ ] `gnokey maketx addpkg` for `r/demo` (demo realm)
- [ ] Wait for GPAS auto-approval (new packages start inert on Onyx)
- [ ] CLI `audit <realm-path>` mode: fetch source via Onyx RPC
      (`https://rpc.onyx.testnets.gno.land:443`, chain-id `onyx-1`)
      — **DONE 2 Des 2026** (local dir + on-chain path via ABCI `vm/qfile`,
      report: findings + functions at risk + API + dependencies + summary;
      verified live on the `gnometavern` realm, score 80/100)
- [ ] Version-diff report (audit v1 vs v2 of the same realm)
      — **DONE 2 Des 2026** (`diff <old> <new>`, local or on-chain;
      functions/imports/findings fixed-new-persistent + score delta)
- [ ] Demo video (walkthrough of a live on-chain audit)
- [ ] DoraHacks submission (public repo link + demo video)

## Run 3 — hardening + retention

- [ ] More rules: storage/gas patterns, `Render` safety, cross-realm call audit
- [ ] `gno lint` clean on all packages; `gno test` on every commit
- [ ] Rule registry: new rules ship as new checker versions, old reports
      stay reproducible (rule version pinned in every report)

## File map

```text
p/tavernlens/          pure checker package (Gno, stateless)
  gnomod.toml
  tavernlens.gno       rule predicates + Score()
  tavernlens_test.gno  tests, one per rule
r/demo/     demo target realm (Gno, stateful)
  gnomod.toml
  demo.gno             counter with a deliberate flaw
  demo_test.gno
cmd/tavernlens/        thin Go CLI (local check; Onyx audit in run 2)
  main.go
docs/rules.md          rule catalogue (implemented vs planned)
PLAN.md                this file
README.md              project overview + local quick start
```

## Decisions (recorded)

- Project name **TavernLens** — no `Gno` prefix (hackathon rule), and
  distinct from the live competitor `malsy862/gnome-tavern` (tavern game).
- Checker is a **pure package** (`gno.land/p/...`), not a realm: audit
  rules are stateless and deterministic by construction.
- No prize figures are quoted anywhere in this repo until verified
  against the live DoraHacks page.

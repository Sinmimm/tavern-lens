# TavernLens

A deterministic on-chain realm auditor for Gno.land.

TavernLens reads a realm's source **on-chain** — on Gno.land every realm is
stored as readable source, not bytecode — and runs a fixed set of audit
rules over it: dangerous fund-flow patterns, caller-identity mistakes,
realm/package import violations, and version diffs. Same input, same
report, every time. No LLM, no heuristics that change between runs.

Built for the **Gnome Tavern Hackathon** (Gno.land) on DoraHacks.

## What it is

| Piece | Path | Status |
|---|---|---|
| Pure checker package | `p/tavernlens/` | v0 rules implemented, `gno test` green |
| Demo target realm | `r/demo/` | Intentionally flawed counter, audit target |
| Thin CLI | `cmd/tavernlens/` | `check` a local realm path, mirror of the Gno rules |
| Rule catalogue | `docs/rules.md` | Implemented vs planned rules |
| Roadmap | `PLAN.md` | Run 2: Onyx deploy + demo video |

## Quick start (local)

Requirements: Go 1.25+ and the `gno` toolchain (`gno`, `gnokey`,
`gnodev`) — see [docs.gno.land](https://docs.gno.land) for installation.

```sh
# 1. Run the checker tests (pure package, no chain needed)
cd p/tavernlens
gno test ./...

# 2. Run the demo realm tests
cd ../../r/demo
gno test ./...

# 3. Boot the demo realm locally with hot reload
cd ../../r/demo
gnodev .
# open http://localhost:8888

# 4. Audit a realm source tree with the CLI
go run ./cmd/tavernlens check ./r/demo
```

## How it works

1. **Fetch source** — realm source is pulled on-chain (`gno_render` /
   `gno_read` against the testnet RPC). Nothing to decompile.
2. **Check rules** — each rule is a pure, deterministic predicate over the
   source text. A rule either fires or it does not.
3. **Score + report** — findings are listed with rule id, severity and
   location; a 0–100 score is derived from severity weights.
4. **Diff** — re-audit a later version of the same realm and report which
   findings were fixed, which are new, and which regressed (run 2).

## Rules (v0)

- `TL-001` — `OriginSend` moves funds to the transaction origin (high).
- `TL-002` — `IsUser()` used for authorization; caller identity must come
  from the realm handle (`IsUserCall` / `cur` checks) (medium).
- `TL-003` — a pure package imports a realm path (`gno.land/r/...`);
  packages must stay stateless (medium).

Full catalogue and planned rules: [`docs/rules.md`](docs/rules.md).

## Run 2 plan (Onyx testnet)

- Deploy `p/tavernlens` and `r/demo` to Onyx (`onyx-1`).
- CLI gains an `audit <realm-path>` mode that fetches source from the
  Onyx RPC instead of a local directory.
- Version-diff report between two on-chain versions of a realm.
- Demo video walkthrough of a live audit.

## Why this, why now

Every other hackathon entry ships a game or a DeFi template. An auditor
is the one tool that only makes sense on Gno.land: the chain itself
publishes the source. TavernLens turns that property into a repeatable
security workflow — and it keeps paying off after the hackathon, as new
audit rules ship as new checker versions.

## License

MIT — see [LICENSE](LICENSE).

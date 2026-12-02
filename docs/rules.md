# TavernLens — Rule catalogue

Rules are pure, deterministic predicates over realm source text.
A rule fires or it does not; the same source always yields the same report.
Each report pins the rule-set version it was produced with.

## Implemented (v0)

| ID | Severity | What it catches | Detector |
|----|----------|-----------------|----------|
| TL-001 | High | `OriginSend` moves funds to the transaction origin — funds can be redirected by whoever originates the call chain | source contains `OriginSend(` |
| TL-002 | Medium | `IsUser()` used for authorization — caller identity must be derived from the realm handle (`cur` / `IsUserCall`), not from a bare user check | source contains `IsUser()` |
| TL-003 | Medium | A pure package imports a realm path (`gno.land/r/...`) — packages must stay stateless; realm state belongs in realms | source contains `gno.land/r/` in an import |

Severity weights for the 0–100 score: High −40, Medium −20, Low −5,
floored at 0. A clean source scores 100.

## Planned (run 2–3)

| ID | Severity | What it will catch |
|----|----------|--------------------|
| TL-004 | High | Public mutator with no caller check at all (unauthenticated state write) |
| TL-005 | Medium | `Render` panics or returns unescaped user-controlled content |
| TL-006 | Low | Cross-realm call without an explicit allow-list of callee paths |
| TL-007 | Low | Storage growth without a bound (unbounded maps/slices in realm state) |
| TL-008 | Medium | Version diff: a finding fixed in v(n) that reappears in v(n+1) (regression) — partially covered: `tavernlens diff` flags findings present in both versions as persistent (regression candidates) |

## Known limitations (v0)

- TL-003 is a plain substring check (`"gno.land/r/` anywhere in the
  source). It also fires on a string constant that merely mentions a
  realm path — e.g. the live `gnometavern` realm on Onyx defines
  `RealmPath = "gno.land/r/..."` and scores 80/100 on this alone.
  The Gno checker (`RuleTL003`) and the CLI share the detector, so
  reports stay consistent; refining TL-003 to import statements only is
  a v0.2.0 candidate (requires a rule-set version bump).
- Function-body attribution in `audit` uses brace matching, so braces
  inside string literals can misattribute a finding to a neighbouring
  function. Findings themselves are computed on the whole file and are
  unaffected.

## Non-goals

- TavernLens does not execute the realm and does not prove the absence
  of bugs. It flags known-dangerous patterns deterministically.
- No LLM judgement: if a rule cannot be stated as a predicate, it does
  not ship as a rule.

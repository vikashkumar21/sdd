# Code Review — T-066 Stack-aware agent contract

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Approved
Reviewer: Independent Review Triad (`spec-auditor`, `appsec-specialist`, `pattern-auditor`) — Loop 2
Commit / Diff Ref: branch `feature/T-066-stack-aware-agent-contract`

## 1. Requirements Traceability Ledger

| Req ID | Requirement Statement | Code Symbol & File | Positive Test Evidence | Negative / Boundary Test Evidence | Status |
|---|---|---|---|---|---|
| R-001 | Embedded stack profiles (`go`, `gradle`, `maven`, `npm`, `other`) | `internal/templates/templates.go`, `data/stacks/*/stack.json` | `TestStack`, `TestContractTemplateStackRender` | unknown stack ID, malformed override JSON, missing/mismatched required fields | Verified |
| R-002 | Stack detection & `sdd init --stack` | `internal/detect/detect.go`, `internal/cli/init.go`, `internal/scaffold/answers.go` | `TestDetectSuggestedStack`, `TestInitStack`, `TestInteractiveInit`, `TestUpgradeStackFallback` | invalid `--stack`, empty `--stack`, `Answers.Normalize()` rejection | Verified |
| R-003 | Stack-aware `contract.md.tmpl` rendering (Go parity + Gradle `--rerun-tasks`) | `data/base/contract.md.tmpl`, `internal/scaffold/plan.go`, `internal/upgrade/upgrade.go` | `TestContractTemplateStackRender`, `TestStackContract`, `TestCheckContractsMatch` | Gradle exclusion of `-race`/`-count=2`/`os.Root`/`standard library purity`; Go parity | Verified |
| R-004 | `contract-stack-mismatch` check | `internal/check/check.go` (`checkContractStack`) | `TestCheckStackMismatch` (gradle, polyglot `go`+`npm`, polyglot `go`+`java`) | `TestCheckStackMismatch` (gradle with `-race`, go with `--rerun-tasks`) | Verified |
| R-005 | `Version = "2.13.0"`, fresh-kit check, `make verify`, `make lint` | `internal/templates/templates.go`, `.sdd/manifest.json`, `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` | `TestVersion`, `TestFreshKitHasNoErrors`, `make verify`, `make lint`, `sdd check --strict` | `git diff -- go.mod` (empty; `D-007`) | Verified |

## 2. Multi-Lens Ensemble Review
### 🔎 Spec Auditor Lens
- [x] All R-001..R-005 implemented & tested (`Approved`, Loop 2: 0 Blockers, 0 Warnings, 0 Minors)
- [x] Only Section 5 files modified
### 🛡️ AppSec Specialist Lens
- [x] Confinement & path hygiene (`F-002`) (`Approved`, Loop 2: 0 Blockers, 0 Warnings, 0 Minors)
### 📐 Pattern & Quality Auditor Lens
- [x] Determinism, `D-007`, `F-001`..`F-003` (`Approved`, Loop 2: 0 Blockers, 0 Warnings, 0 Minors)

## 3. Risk & Findings Register
| ID | Category | Severity | Finding | Suggested Action | Status |
|---|---|---|---|---|---|
| SPEC-001 / PAT-001 | Spec / Pattern | 🔴 Blocker | `checkContractStack` omitted `Answers.Languages` polyglot exemption and Go-only/polyglot tests | Added `hasLang` exemption and 3 new `TestCheckStackMismatch` subtests | Resolved (Loop 2) |
| SPEC-002 | Spec | 🔴 Blocker | Missing Go-only `--rerun-tasks` and polyglot tests in `TestCheckStackMismatch` | Added `go kit with --rerun-tasks fails` and polyglot tests | Resolved (Loop 2) |
| SPEC-003 / SPEC-004 | Spec | 🟡 Warning | Missing Go parity, `maven`/`npm` fallback, and CLI negative `--stack` tests | Added tests in `templates_test.go`, `scaffold_test.go`, `cli_test.go` | Resolved (Loop 2) |
| SPEC-005 / PAT-002 | Living Docs | 🟡 Warning | `TECH_STACK.md` §7 verified-fact entry and §3 Mermaid node update | Updated `TECH_STACK.md` §3 and §7 | Resolved (Loop 2) |
| SPEC-006 | Living Docs | 🟡 Warning | `README.md` `--stack` usage example | Added `--stack gradle` example in `README.md` | Resolved (Loop 2) |
| SPEC-007 / PAT-003 / AppSec-M1 | Security / Pattern | 🟢 Minor | `Set.Stack` did not check `st.ID == id` | Enforced `st.ID != id` check and added test in `TestStack` | Resolved (Loop 2) |
| PAT-004 / AppSec-M2 | Security / Pattern | 🟢 Minor | Duplicate stack validation and explicit empty `--stack ""` bypass | Consolidated into `scaffold.ParseStack` and validated unconditionally in `collectAnswers` | Resolved (Loop 2) |

## 4. Reusable Knowledge & Feedback Synthesis
- [x] No new general feedback rule required; existing `F-001`, `F-002`, `F-003` satisfied.

## 5. Review Sign-off
Outcome: Approved (Loop 2 — 0 Blockers, 0 Warnings, 0 Minors across Spec Auditor, AppSec Specialist, and Pattern Auditor)
Notes: Loop 1 findings resolved in unified remediation batch and verified by fresh ephemeral Loop 2 reviewers.

---
status: active
---
# Requirements — T-066 Stack-aware agent contract (no Go-only rules in non-Go repos)

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Approved (2026-12-03)
Roadmap ref: `ROADMAP.md` T-066 (backlogged from `SDD-01`)

## 1. Goal
Make `sdd init`, `sdd upgrade`, and `sdd check` stack-aware (`go`, `gradle`, `maven`, `npm`, `other`) so generated agent contracts never inject Go-only rules (`-race`, `-count=2`, `os.Root`) into non-Go repositories, while keeping Go contracts byte-identical.

## 2. Context and references
- Mission / principles touched: §1 Determinism, §2 Fail safe, §4 Standard library only.
- Decisions this relies on: `D-007` (stdlib only), `D-013` (embedded templates + override dir).
- Depends on tasks: `T-065` (Done).
- Source report: `pos` Java 25 / Gradle discovery run (`SDD-01`, 2026-11-27 to 2026-12-02) observed `CLAUDE.md` Phase C.1 requiring `-race` and `-count=2` and §4 mentioning `os.Root`.

## 3. Scope
**In scope**
- Add `internal/templates/data/stacks/<stack>/stack.json` (for `go`, `gradle`, `maven`, `npm`, `other`) and `templates.Stack` + `Set.Stack(id string)` / `templates.StackIDs()`.
- Extend `detect.Result` with `SuggestedStack` in `detect.Detect` (detecting `go` from `go.mod`, `gradle` from `build.gradle`/`build.gradle.kts`/`gradlew`, `maven` from `pom.xml`/`mvnw`, `npm` from `package.json`, else `other`).
- Extend `scaffold.Answers` with `Stack string` (`json:"stack,omitempty"`), validate it in `Answers.Normalize()`, add `--stack` flag on `sdd init` (interactive prompt asks/defaults to `SuggestedStack`; `printDetected` prints suggested stack; `--yes` uses `SuggestedStack`), and provide `ResolveStack` fallback for legacy manifests without `stack`.
- Parameterize `internal/templates/data/base/contract.md.tmpl` Phase C.1 and Phase C.2 clauses using `{{.Stack.VerifyClause}}`, `{{.Stack.PurityClause}}`, and `{{.Stack.ConfinementClause}}` (rendering byte-identical output for `go`).
- Update `internal/scaffold/plan.go`, `internal/upgrade/upgrade.go`, and `internal/check/check_test.go` (`TestCheckContractsMatch`) to pass `Stack`.
- Add `contract-stack-mismatch` check in `internal/check/check.go` (guarded by `hasManifest && mErr == nil`) failing with `Error` when a contract managed block names a tool from another stack (e.g. `-race`, `-count=2`, `os.Root` in a non-Go project, or `--rerun-tasks`/`./gradlew` in a Go-only project).
- Bump `templates.Version` to `2.13.0` per Hard Rule 16 (`internal/templates/templates.go`, `templates_test.go`, root contracts, `.sdd/manifest.json`), and update living docs (`TECH_STACK.md`, `README.md`, `ROADMAP.md`).

**Out of scope**
- `SDD-02` (`sdd-audit` fenced blocks & `.sdd/audit.json` — `T-067`), `SDD-03` (spike-first discovery — `T-068`), and `SDD-05` (`sdd upgrade` section merge — `T-070`).
- Changing language pack `standards.md` / `review_standards.md` beyond what `contract.md.tmpl` renders.

## 4. Functional requirements

| ID | Requirement (SHALL …) | Priority | Verification |
|---|---|---|---|
| R-001 | The system SHALL define embedded stack profiles under `internal/templates/data/stacks/` for `go`, `gradle`, `maven`, `npm`, and `other`, exposed via `templates.Stack` and `Set.Stack(id string)` (rejecting unknown stack IDs or malformed `stack.json`). | MUST | `go test -v ./internal/templates -run TestStack` |
| R-002 | The system SHALL detect `SuggestedStack` in `detect.Detect` (`go`, `gradle`, `maven`, `npm`, `other`), expose `--stack` on `sdd init` (and interactive prompt selection), validate `Answers.Stack` in `Answers.Normalize()`, and record `stack` in `.sdd/manifest.json` while deterministically inferring the stack via `ResolveStack` for legacy manifests without `stack`. | MUST | `go test -v ./internal/detect` and `go test -v ./internal/cli -run TestInitStack` |
| R-003 | The system SHALL render `base/contract.md.tmpl` using the selected `Stack` so: (a) `gradle` projects generate contracts with no `-race`, `-count=2`, or `os.Root`, and with determinism check `"run tests twice with --rerun-tasks and compare"`; (b) `go` projects generate byte-identical contract bodies to `2.12.0` (apart from the `templates=2.13.0` block header). | MUST | `go test -v ./internal/scaffold -run TestStackContract` |
| R-004 | The system SHALL add a `contract-stack-mismatch` rule in `internal/check` (when `hasManifest && mErr == nil`) that emits an `Error` if a managed contract block names a foreign-stack tool (e.g. `-race`, `-count=2`, `os.Root` in a non-Go stack; `--rerun-tasks` in a Go-only stack). | MUST | `go test -v ./internal/check -run TestCheckStackMismatch` |
| R-005 | The system SHALL bump `templates.Version` to `2.13.0`, update `TestVersion`, `.sdd/manifest.json`, and root contracts (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`), verify fresh-kit generation (`TestFreshKitHasNoErrors`, `TestInitYesGreenfieldThenCheckPasses`), and pass `make verify`, `make lint`, and `./bin/sdd check --strict` with zero new dependencies (`D-007`). | MUST | `make verify && make lint && make build && ./bin/sdd check --strict && git diff -- go.mod` |

## 5. Non-functional requirements
- **Determinism:** `detect.Detect`, `Set.Stack`, `scaffold.BuildPlan`, `upgrade.BuildPlan`, and `check.Run` produce identical output across repeated runs (`-count=2`).
- **Fail safe:** Unknown `--stack` values or malformed `stack.json` return an explicit error, never silently falling back.
- **Backward compatibility:** Existing `.sdd/manifest.json` files without `"stack"` continue to pass `sdd check` and `sdd upgrade` via deterministic inference from `answers.languages` and `answers.build`/`test`.

## 6. Constraints and assumptions
- Multi-language repos (e.g. Go + npm) must not falsely fail `contract-stack-mismatch` when `stack` is explicitly chosen or when `"go"` is in `answers.languages`.

## 7. Open questions
None.

## 8. Acceptance criteria
- Given a Gradle project (`build.gradle`, `gradlew`), `sdd init --yes` detects `gradle` and generates `CLAUDE.md`/`AGENTS.md`/`GEMINI.md` with `"run tests twice with --rerun-tasks and compare"` and zero occurrences of `-race`, `-count=2`, or `os.Root`.
- Given a Go project, `sdd init --yes` generates a contract body byte-identical to `2.12.0`.
- Given a Gradle project whose contract manually includes `-race` or `os.Root` in its managed block, `sdd check` fails with `Error` (`contract-stack-mismatch`).

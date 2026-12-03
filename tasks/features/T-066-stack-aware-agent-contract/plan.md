---
status: active
---
# Plan — T-066 Stack-aware agent contract (no Go-only rules in non-Go repos)

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Approved
Roadmap ref: `ROADMAP.md` T-066

## 1. Approach summary
Introduce a `stacks/` template layer (`go`, `gradle`, `maven`, `npm`, `other`) alongside `packs/`. `detect.Detect` suggests a stack (`SuggestedStack`), `sdd init` accepts/prompts for `--stack` and stores `stack` in `.sdd/manifest.json` (with deterministic fallback for legacy manifests), `base/contract.md.tmpl` substitutes the stack's Phase C.1 verification clause, Spec Auditor purity clause, and AppSec confinement clause (keeping Go contracts byte-identical), and `internal/check` validates that managed contract blocks do not contain foreign-stack tools. Bump `templates.Version` to `2.13.0` per Hard Rule 16.

## 2. Decisions (new or affected)
None. Relies on `D-007` (stdlib only) and `D-013` (embedded templates + override dir).

## 3. Design

### `internal/templates`
```go
type Stack struct {
    ID                string `json:"id"`
    Title             string `json:"title"`
    VerifyClause      string `json:"verify_clause"`
    PurityClause      string `json:"purity_clause"`
    ConfinementClause string `json:"confinement_clause"`
}
func StackIDs() []string // ["go", "gradle", "maven", "npm", "other"]
func (s *Set) Stack(id string) (Stack, error)
```
Embedded files `internal/templates/data/stacks/<id>/stack.json` (`go`, `gradle`, `maven`, `npm`, `other`):
- `go`: `VerifyClause = "race detection (`-race`), and determinism verification (`-count=2`)"`, `PurityClause = ", standard library purity"`, `ConfinementClause = " (`os.Root`)"`.
- `gradle`: `VerifyClause = "determinism verification (run tests twice with --rerun-tasks and compare)"`, `PurityClause = ""`, `ConfinementClause = ""`.
- `maven`: `VerifyClause = "determinism verification (run tests twice with mvn test and compare)"`, `PurityClause = ""`, `ConfinementClause = ""`.
- `npm`: `VerifyClause = "determinism verification (run npm test twice and compare)"`, `PurityClause = ""`, `ConfinementClause = ""`.
- `other`: `VerifyClause = "determinism verification (run the test suite twice and compare)"`, `PurityClause = ""`, `ConfinementClause = ""`.

### `internal/detect` & `internal/scaffold` & `internal/cli`
- `detect.Result.SuggestedStack string`: deterministic precedence `"go"` if `go.mod` found, else `"gradle"` if `build.gradle`/`build.gradle.kts`/root `gradlew` found, else `"maven"` if `pom.xml`/root `mvnw` found, else `"npm"` if `package.json` found, else `"other"`.
- `scaffold.Answers.Stack string` (`json:"stack,omitempty"`): `Answers.Normalize()` validates non-empty `Stack` against `templates.StackIDs()` (returning an explicit error on unknown values). `ResolveStack(a Answers) string`: returns `a.Stack` if non-empty, else infers `"gradle"`/`"maven"`/`"npm"`/`"go"`/`"other"` from `a.Build`/`a.Test` and `a.Languages`.
- `sdd init`: adds `--stack` flag (`go|gradle|maven|npm|other`), `printDetected` prints `suggested stack: <stack>`, interactive `collectAnswers` prompts with `SuggestedStack` default, and `.sdd/manifest.json` records `answers.stack`.
- `scaffold.Data` and `upgrade.go` populate `Data.Stack` (`templates.Stack`).

### `internal/check`
- `checkContracts` (guarded by `hasManifest && mErr == nil` so manifest-less hand-made kits like `testdata/dbguard-kit` are never misclassified) inspects each agent file's managed block against `scaffold.ResolveStack(manifest.Answers)`:
  - If resolved stack != `"go"` and `"go"` is not in `manifest.Answers.Languages`: flag `Error` (`contract-stack-mismatch`) if managed block contains `-race`, `-count=2`, or `os.Root`.
  - If resolved stack == `"go"` and `"java"`/`"typescript"` not in `manifest.Answers.Languages`: flag `Error` (`contract-stack-mismatch`) if managed block contains `--rerun-tasks` or `./gradlew`.

## 4. Implementation steps

| # | Step | Files | Proving test / check |
|---|---|---|---|
| 1 | Add `stacks/` JSON data files, `templates.Stack`, `StackIDs()`, `Set.Stack()`, bump `Version = "2.13.0"`, update `TestVersion` and add `TestStack` | `internal/templates/data/stacks/go/stack.json`, `internal/templates/data/stacks/gradle/stack.json`, `internal/templates/data/stacks/maven/stack.json`, `internal/templates/data/stacks/npm/stack.json`, `internal/templates/data/stacks/other/stack.json`, `internal/templates/templates.go`, `internal/templates/templates_test.go` | `go test -v ./internal/templates` |
| 2 | Update `base/contract.md.tmpl` to render `.Stack` clauses and add render test in `templates_test.go` | `internal/templates/data/base/contract.md.tmpl`, `internal/templates/templates_test.go` | `go test -v ./internal/templates -run TestContractTemplate` |
| 3 | Add `SuggestedStack` to `detect.Detect` and tests | `internal/detect/detect.go`, `internal/detect/detect_test.go` | `go test -v ./internal/detect` |
| 4 | Add `Answers.Stack`, `ResolveStack`, `Data.Stack` in `scaffold` and `upgrade` + tests | `internal/scaffold/answers.go`, `internal/scaffold/plan.go`, `internal/scaffold/scaffold_test.go`, `internal/upgrade/upgrade.go`, `internal/upgrade/upgrade_test.go` | `go test -v ./internal/scaffold ./internal/upgrade` |
| 5 | Wire `--stack` flag & prompt in `sdd init`, update `TestInteractiveInit`, and add `TestInitStack` | `internal/cli/init.go`, `internal/cli/cli_test.go` | `` `go test -v ./internal/cli -run "TestInitStack|TestInitYes|TestInteractiveInit"` `` |
| 6 | Add `contract-stack-mismatch` check and update `TestCheckContractsMatch` + add `TestCheckStackMismatch` | `internal/check/check.go`, `internal/check/check_test.go` | `` `go test -v ./internal/check -run "TestCheckContractsMatch|TestCheckStackMismatch|TestFreshKitHasNoErrors"` `` |
| 7 | Update root contract headers (`2.13.0`), `.sdd/manifest.json`, `TECH_STACK.md`, `README.md`, `ROADMAP.md`; run full verification | `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.sdd/manifest.json`, `TECH_STACK.md`, `README.md`, `ROADMAP.md`, `tasks/features/T-066-stack-aware-agent-contract/validation.md` | `make verify && make lint && make build && ./bin/sdd check --strict` |

## 5. Files to create or modify

| Path | Action | Reason |
|---|---|---|
| `internal/templates/data/stacks/go/stack.json` | create | Go stack contract clauses |
| `internal/templates/data/stacks/gradle/stack.json` | create | Gradle stack contract clauses |
| `internal/templates/data/stacks/maven/stack.json` | create | Maven stack contract clauses |
| `internal/templates/data/stacks/npm/stack.json` | create | npm stack contract clauses |
| `internal/templates/data/stacks/other/stack.json` | create | Generic stack contract clauses |
| `internal/templates/templates.go` | modify | `Stack`, `StackIDs`, `Set.Stack`, `Version = "2.13.0"` |
| `internal/templates/templates_test.go` | modify | `TestVersion` (`2.13.0`), `TestStack`, contract render test |
| `internal/templates/data/base/contract.md.tmpl` | modify | parameterize stack-specific clauses |
| `internal/detect/detect.go` | modify | `SuggestedStack` |
| `internal/detect/detect_test.go` | modify | stack detection tests |
| `internal/scaffold/answers.go` | modify | `Answers.Stack`, `Normalize` validation, `ResolveStack` |
| `internal/scaffold/plan.go` | modify | `Data.Stack` |
| `internal/scaffold/scaffold_test.go` | modify | `TestStackContract` (Go parity & Gradle clauses) |
| `internal/upgrade/upgrade.go` | modify | pass `Data.Stack` when rendering contract |
| `internal/upgrade/upgrade_test.go` | modify | test `upgrade.BuildPlan` with explicit & legacy `Stack` |
| `internal/cli/init.go` | modify | `--stack` flag, `printDetected`, interactive prompt |
| `internal/cli/cli_test.go` | modify | `TestInitStack` & `TestInteractiveInit` stdin alignment |
| `internal/check/check.go` | modify | `contract-stack-mismatch` check |
| `internal/check/check_test.go` | modify | pass `Stack` in `TestCheckContractsMatch`, add `TestCheckStackMismatch` |
| `AGENTS.md` | modify | `templates=2.13.0` header |
| `CLAUDE.md` | modify | `templates=2.13.0` header |
| `GEMINI.md` | modify | `templates=2.13.0` header |
| `.sdd/manifest.json` | modify | `templates.version = "2.13.0"`, `answers.stack = "go"` |
| `TECH_STACK.md` | modify | verified fact for `2.13.0` & stack packs |
| `README.md` | modify | document `--stack` flag on `sdd init` |
| `ROADMAP.md` | modify | T-066 status & changelog |
| `tasks/features/T-066-stack-aware-agent-contract/requirements.md` | modify | task requirements |
| `tasks/features/T-066-stack-aware-agent-contract/plan.md` | modify | task plan |
| `tasks/features/T-066-stack-aware-agent-contract/validation.md` | modify | validation evidence |
| `tasks/features/T-066-stack-aware-agent-contract/review.md` | modify | review ledger and sign-off |
| `.sdd/state/T-066/state.json` | create | task token telemetry |
| `.sdd/state/T-066/events.jsonl` | create | task event journal |

## 6. Dependencies
None (`D-007` stdlib only).

## 7. Living docs to update
`TECH_STACK.md` (verified fact for `2.13.0` & stack packs), `README.md` (`--stack` flag on `sdd init`), `ROADMAP.md` (T-066 status & changelog), `AGENTS.md`/`CLAUDE.md`/`GEMINI.md` (`2.13.0` header).

## 8. Risks, mitigations, rollback
- Risk: `sdd check` false-positives on polyglot projects (e.g. Go + Gradle) → Mitigation: only flag foreign-stack tokens when that language/stack is not part of `answers.languages` / `answers.stack`, and guard on `hasManifest && mErr == nil`.
- Risk: legacy `.sdd/manifest.json` without `"stack"` breaks `sdd upgrade` or `sdd check` → Mitigation: `ResolveStack` deterministically infers stack from `answers.build`/`test` and `answers.languages`.
- Risk: malformed override `stack.json` → Mitigation: fail-safe JSON unmarshal error rather than silent fallback.
- Rollback: revert the merge commit on `main`.

## 9. Applicable human-feedback rules
- `F-001`, `F-002`, `F-003`.

## 10. Approval record
Approved by: Vikash   Date: 2026-12-03   Phrase received: `APPROVED T-066`

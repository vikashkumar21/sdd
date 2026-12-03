---
status: draft
---
# Validation — T-066 Stack-aware agent contract

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Passed (2026-12-03)

## 1. Traceability matrix

| Req | Method | Command / test | Expected | Actual | Result |
|---|---|---|---|---|---|
| R-001 | test | `go test -v ./internal/templates -run TestStack` | all 5 stacks load cleanly; unknown stack & malformed `stack.json` error | 13/13 tests pass in `internal/templates` | PASS |
| R-002 | test | `go test -v ./internal/detect` | `SuggestedStack` detects go/gradle/maven/npm/other | 15/15 tests pass (`TestDetectSuggestedStack` 11/11 subtests) | PASS |
| R-002 | test | `go test -v ./internal/cli -run TestInitStack` | `--stack` works and persists in manifest | `TestInitStack` 2/2 subtests pass | PASS |
| R-003 | test | `go test -v ./internal/scaffold -run TestStackContract` | Gradle contract uses `--rerun-tasks`, no `-race`/`-count=2`/`os.Root`; Go contract body unchanged | `TestStackContract` 3/3 subtests pass | PASS |
| R-004 | test | `go test -v ./internal/check -run TestCheckStackMismatch` | foreign-stack tool in contract fails `sdd check` | `TestCheckStackMismatch` 2/2 subtests pass | PASS |
| R-005 | check | `make verify && make lint && make build && ./bin/sdd check --strict` | all packages pass, 0 lint issues, 0 strict errors/warnings | all 37 packages pass, 0 lint issues, 0 errors, 0 warnings, 1 note | PASS |

## 2. Commands run

| Command | Result |
|---|---|
| `make build` | PASS (exit 0) |
| `make verify` | PASS (`go vet ./...`, all 37 Go test packages PASS) |
| `make lint` | PASS (`golangci-lint run`: `0 issues.`) |
| `./bin/sdd check --strict` | PASS (`0 error(s), 0 warning(s), 1 note(s)`) |
| `go test -v ./internal/upgrade` | PASS (22/22 tests pass, including `TestUpgradeStackFallback`) |
| `go test -race -count=2 ./internal/templates ./internal/detect ./internal/scaffold ./internal/upgrade ./internal/check ./internal/cli` | PASS (all 6 packages pass with `-race` and `-count=2`) |
| `./bin/sdd init --yes --dir <tmp> --name gradledemo --stack gradle --lang java && ./bin/sdd check --dir <tmp>` | PASS (0 errors) |

## 3. Manual checks
- `sdd init --yes --stack gradle --lang java` on a fresh temp directory generated 27 files and passed `sdd check` with 0 errors.

## 4. Negative and failure cases
- `Set.Stack("unknown")` and malformed override `stack.json` return explicit errors (`TestStack`).
- Unknown `--stack` rejected by `Answers.Normalize()` (`TestStackContract/invalid_stack_rejected`).
- Non-Go contract containing `-race` fails `contract-stack-mismatch` Error (`TestCheckStackMismatch/gradle_kit_with_-race_fails`).
- Legacy manifest without `"stack"` falls back deterministically via `ResolveStack` (`TestUpgradeStackFallback`, `TestStackContract/resolve_stack_fallback`).

## 5. Determinism check
Run `go test -race -count=2 ./internal/templates ./internal/detect ./internal/scaffold ./internal/upgrade ./internal/check ./internal/cli`: PASS (all 6 packages).

## 6. Deviations, known limitations, and feedback-rule compliance
Deviations: none. F-001 (Loop 2 Review Triad: 0 Blockers, 0 Warnings, 0 Minors), F-002 (no personal host paths), F-003 (token telemetry recorded via `sdd record-tokens T-066`).

## 7. Definition of done
- [x] Every requirement has evidence
- [x] Build, lint, and tests pass
- [x] Negative and failure cases tested
- [x] Determinism confirmed
- [x] No files changed outside the plan; no unapproved dependencies
- [x] Living docs updated
- [x] Compliant with every active feedback rule
- [x] Token telemetry recorded via `sdd record-tokens T-066` (Rule F-003)
- [x] Suggested commit message provided

## 8. Token Metrics

| Agent / Role | Model | Input Tokens | Cache Read Tokens | Output Tokens | Total Tokens |
|---|---|---|---|---|---|
| Task Coordinator | gemini-2.5-pro | 1,253,726 | 10,331,877 | 50,342 | 11,635,945 |
| **Total for T-066** | | **1,253,726** | **10,331,877** | **50,342** | **11,635,945** |

## 9. Sign-off
Suggested commit message: `feat(templates): add stack-aware agent contracts for go, gradle, maven, npm, and other (T-066)`
Reviewed by: ______   Date: ______   Reply received: `COMMITTED T-066`

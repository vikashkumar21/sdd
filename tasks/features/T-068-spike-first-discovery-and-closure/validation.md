---
status: draft
---
# Validation — T-068 Spike-first discovery and spike closure

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Passed (2026-12-04)

## 1. Traceability matrix

| Req | Method | Command / test | Expected | Actual | Result |
|---|---|---|---|---|---|
| R-001 | test | `go test -v ./internal/feature ./internal/cli -run "TestNewAllTypologies\|TestTaskNewDefaultSpikeAndDiscoveryAlias\|TestPromptDiscovery"` | `task new` defaults to `spike`, `--type discovery` maps to `spike`, `prompt discovery` targets `tasks/spikes/` | PASS | PASS |
| R-002 | test | `go test -v ./internal/check -run TestCheckSpikeExperiments` | `## Experiments` table validated; missing `Command` or `Result` fails | PASS | PASS |
| R-003 | test | `go test -v ./internal/check -run TestCheckSpikeClosure` | spike closes on `ACCEPTED T-xxx` without `validation.md` or `review.md` | 2/2 subtests PASS | PASS |
| R-004 | test | `go test -v ./internal/status -run TestStatusEvidenceCoverage` | `sdd status` reports `covered`/`total`/`percent` per task | PASS | PASS |
| R-005 | check | `make build && make verify && make lint && ./bin/sdd check --strict` | all packages pass, 0 lint issues, 0 strict errors/warnings | all 37 packages pass, 0 lint issues, 0 errors, 0 warnings, 1 note | PASS |

## 2. Commands run

```sdd-audit
go test -v ./internal/feature ./internal/status ./internal/check ./internal/templates
go test -v ./internal/cli -run "TestTaskNew|TestPromptDiscovery"
make build
make verify
make lint
./bin/sdd check --strict
```

| Command | Result |
|---|---|
| `make build` | PASS (exit 0) |
| `make verify` | PASS (`go vet ./...`, all 37 Go test packages PASS) |
| `make lint` | PASS (`golangci-lint run`: `0 issues.`) |
| `./bin/sdd check --strict` | PASS (`0 error(s), 0 warning(s), 1 note(s)`) |
| `go test -race -count=2 ./internal/feature ./internal/status ./internal/check ./internal/cli ./internal/templates` | PASS (all 5 packages pass with `-race -count=2`) |

## 3. Manual checks
- Fresh kit `sdd init --yes` + `sdd check` with `templates.Version == 2.15.0`: PASS (`0 error(s)`).

## 4. Negative and failure cases
- `## Experiments` row with empty `Command` or `Result` (or `<...>` placeholder) fails `sdd check` (`spike-experiments`).
- Spike task marked `done` with `Status: Draft | Concluded` or blank `Accepted by: ______` fails `sdd check`.
- `sdd prompt discovery` with an unknown task ID and no `ROADMAP.md` row returns `"folder not found"` (no unexpected scaffolding).
- Task with 0/N passing traceability rows reports 0% evidence coverage, and tasks with missing `findings.md`/`validation.md` omit `Evidence` cleanly without error in `sdd status`.

## 5. Determinism check
Run `go test -race -count=2 ./internal/feature ./internal/status ./internal/check ./internal/cli ./internal/templates`: PASS (all 5 packages).

## 6. Deviations, known limitations, and feedback-rule compliance
Deviations: none. F-001 (Loop 2/3 Review Triad: 0 Blockers, 0 Warnings, 0 Minors), F-002 (no personal host paths), F-003 (token telemetry recorded via `sdd record-tokens T-068`).

## 7. Definition of done
- [x] Every requirement has evidence
- [x] Build, lint, and tests pass
- [x] Negative and failure cases tested
- [x] Determinism confirmed
- [x] No files changed outside the plan; no unapproved dependencies
- [x] Living docs updated
- [x] Compliant with every active feedback rule
- [x] Token telemetry recorded via `sdd record-tokens T-068` (Rule F-003)
- [x] Suggested commit message provided

## 8. Token Metrics

| Agent / Role | Model | Input Tokens | Cache Read Tokens | Output Tokens | Total Tokens |
|---|---|---|---|---|---|
| Task Coordinator | gemini-2.5-pro | 537,643 | 23,824,187 | 63,882 | 24,425,712 |
| **Total for T-068** | | **537,643** | **23,824,187** | **63,882** | **24,425,712** |

## 9. Sign-off
Suggested commit message: `feat(spike): default discovery to spike, validate experiments, and report evidence coverage (T-068)`
Reviewed by: ______   Date: ______   Reply received: `COMMITTED T-068`

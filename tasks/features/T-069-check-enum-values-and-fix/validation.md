---
status: completed
---
# Validation — T-069 sdd check: allowed values in enum errors and mechanical --fix

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Passed (2026-12-06)

## 1. Traceability matrix

| Req | Method | Command / test | Expected | Actual | Result |
|---|---|---|---|---|---|
| R-001 | test | `go test -v ./internal/roadmap -run TestAllowedStatuses && go test -v ./internal/check -run TestCheckEnumErrorMessages` | every unrecognised enum error lists allowed values | PASS (`roadmap` & `check` 4/4 rules verified) | PASS |
| R-002 | test | `go test -v ./internal/repair -run TestRepairMissingRoadmapRow` | `PlanRepairs` / `Apply` adds missing `ROADMAP.md` stub row without editing prose | 3/3 subtests PASS | PASS |
| R-003 | test | `go test -v ./internal/repair -run TestRepair` | second `PlanRepairs` pass yields 0 patches (idempotent) | 6/6 tests PASS | PASS |
| R-004 | check | `make build && make verify && make lint && ./bin/sdd check --strict` | all packages pass, 0 lint issues, 0 strict errors/warnings | all 37 packages pass, 0 lint issues, 0 errors, 0 warnings, 1 note | PASS |

## 2. Commands run

```sdd-audit
go test -v ./internal/roadmap ./internal/check ./internal/repair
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
| `go test -race -count=2 ./internal/roadmap ./internal/check ./internal/repair` | PASS (all 3 packages pass with `-race -count=2`) |

## 3. Manual checks
- None required.

## 4. Negative and failure cases
- Unrecognised `ROADMAP.md` status, `TECH_STACK.md §8` direction/status, and lifecycle status include their allowed lists.
- `PlanRepairs` on `ROADMAP.md` with no task table skips safely without corrupting prose, and ignores `_templates` / non-matching folders.
- `PlanRepairs` with `--file` filter excluding `ROADMAP.md` emits no `ROADMAP.md` row stub patch.
- `PlanRepairs` re-run after `Apply` produces zero patches (note: `TODO(human)` in the inserted stub's `Outcome` cell intentionally emits a `todo-placeholder` warning under `--strict` until the human fills it in).

## 5. Determinism check
Run `go test -race -count=2 ./internal/roadmap ./internal/check ./internal/repair`: PASS (all 3 packages).

## 6. Deviations, known limitations, and feedback-rule compliance
Deviations: none. F-001 (Review Triad Approved: 0 Blockers, 0 Warnings, 0 Minors), F-002 (no personal host paths), F-003 (token telemetry recorded via `sdd record-tokens T-069`).

## 7. Definition of done
- [x] Every requirement has evidence
- [x] Build, lint, and tests pass
- [x] Negative and failure cases tested
- [x] Determinism confirmed
- [x] No files changed outside the plan; no unapproved dependencies
- [x] Living docs updated
- [x] Compliant with every active feedback rule
- [x] Token telemetry recorded via `sdd record-tokens T-069` (Rule F-003)
- [x] Suggested commit message provided

## 8. Token Metrics

| Agent / Role | Model | Input Tokens | Cache Read Tokens | Output Tokens | Total Tokens |
|---|---|---|---|---|---|
| Task Coordinator | gemini-3.1-pro-preview | 611,623 | 17,083,716 | 31,808 | 17,727,147 |
| **Total for T-069** | | **611,623** | **17,083,716** | **31,808** | **17,727,147** |

## 9. Sign-off
Suggested commit message: `feat(check): list allowed enum values and add missing ROADMAP row stub repair (T-069)`
Reviewed by: ______   Date: ______   Reply received: `COMMITTED T-069`

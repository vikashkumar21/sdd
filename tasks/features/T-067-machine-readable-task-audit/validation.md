---
status: draft
---
# Validation — T-067 Machine-readable, configurable task audit

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Passed (2026-12-03)

## 1. Traceability matrix

| Req | Method | Command / test | Expected | Actual | Result |
|---|---|---|---|---|---|
| R-001 | test | `go test -v ./internal/audit -run TestExtractValidationCommands` | `sdd-audit` fenced blocks extracted; prose table cells ignored | PASS | PASS |
| R-002 | test | `go test -v ./internal/audit -run "TestLoadAuditConfig\|TestIsCommandSafe"` | `.sdd/audit.json` + stack defaults loaded safely; shell chars/dangerous flags rejected | 7/7 subtests in `TestLoadAuditConfig` + `TestIsCommandSafe` PASS | PASS |
| R-003 | test | `go test -v ./internal/audit -run TestRunAudit` | `passed`, `failed`, `not-executable`, `skipped` statuses and `--timeout` honoured | PASS | PASS |
| R-004 | test | `go test -v ./internal/cli -run TestTaskAudit` | console & `--json` output include `status`, `exit_code`, `duration_ms`, `reason` | PASS | PASS |
| R-005 | check | `make build && make verify && make lint && ./bin/sdd check --strict` | all packages pass, 0 lint issues, 0 strict errors/warnings | all 37 packages pass, 0 lint issues, 0 errors, 0 warnings, 1 note | PASS |

## 2. Commands run

```sdd-audit
go test -v ./internal/audit
go test -v ./internal/cli -run TestTaskAudit
go test -v ./internal/templates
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
| `go test -race -count=2 ./internal/audit ./internal/cli ./internal/templates` | PASS (all 3 packages pass with `-race -count=2`) |

## 3. Manual checks
- Fresh kit `sdd init --yes` + `sdd check` with `templates.Version == 2.14.0`: PASS (`0 error(s)`).

## 4. Negative and failure cases
- Prose table cells and non-`sdd-audit` / unclosed code fences are never extracted as commands (`TestExtractValidationCommands`).
- Missing `sdd-audit` block in `validation.md` returns a clear error (`TestRunAudit`).
- Missing `.sdd/audit.json` succeeds using built-in + stack defaults; malformed `.sdd/audit.json`, empty/invalid `allow` entries, and symlink escapes via `os.OpenRoot` return clear errors (`TestLoadAuditConfig`).
- Shell metacharacters and dangerous flags are still rejected even when a command prefix is listed in `.sdd/audit.json` (`TestIsCommandSafe`).
- Disallowed command reports `not-executable` with the refusing rule, not `failed`, and marks subsequent commands `skipped` (`TestRunAudit`, `TestTaskAudit_SafetyRejection`).
- Command exceeding `--timeout` fails cleanly on timeout (`TestRunAudit`).

## 5. Determinism check
Run `go test -race -count=2 ./internal/audit ./internal/cli ./internal/templates`: PASS (all 3 packages).

## 6. Deviations, known limitations, and feedback-rule compliance
Deviations: none. F-001 (Loop 2 Review Triad: 0 Blockers, 0 Warnings, 0 Minors), F-002 (no personal host paths), F-003 (token telemetry recorded via `sdd record-tokens T-067`).

## 7. Definition of done
- [x] Every requirement has evidence
- [x] Build, lint, and tests pass
- [x] Negative and failure cases tested
- [x] Determinism confirmed
- [x] No files changed outside the plan; no unapproved dependencies
- [x] Living docs updated
- [x] Compliant with every active feedback rule
- [x] Token telemetry recorded via `sdd record-tokens T-067` (Rule F-003)
- [x] Suggested commit message provided

## 8. Token Metrics

| Agent / Role | Model | Input Tokens | Cache Read Tokens | Output Tokens | Total Tokens |
|---|---|---|---|---|---|
| Task Coordinator | gemini-2.5-pro | 612,401 | 9,826,483 | 48,200 | 10,487,084 |
| **Total for T-067** | | **612,401** | **9,826,483** | **48,200** | **10,487,084** |

## 9. Sign-off
Suggested commit message: `feat(audit): parse sdd-audit fenced blocks and .sdd/audit.json config (T-067)`
Reviewed by: ______   Date: ______   Reply received: `COMMITTED T-067`

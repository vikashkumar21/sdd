---
status: draft
---
# Plan — T-067 Machine-readable, configurable task audit

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Approved
Roadmap ref: `ROADMAP.md` T-067

## 1. Approach summary
Replace prose table-cell scraping in `internal/audit/runner.go` with explicit ```` ```sdd-audit ```` fenced-block parsing, add confined `.sdd/audit.json` whitelist loading merged with stack defaults from `.sdd/manifest.json`, and enrich `CommandAudit` + `internal/cli/audit.go` to report `passed`, `failed`, `not-executable`, and `skipped` with `duration_ms` and refusal `reason`. Update embedded and repository `validation.md` templates and bump `templates.Version` to `2.14.0`.

## 2. Decisions (new or affected)
None. Relies on `D-007` (stdlib only) and `D-013` (embedded templates).

## 3. Detailed design

### Step 1: Fenced `sdd-audit` extraction & `.sdd/audit.json` config (`internal/audit/runner.go`)
- Add `AuditConfig` (`Allow []string `json:"allow"``) and `LoadAuditConfig(root string) (AuditConfig, error)` using `os.OpenRoot(root)` to read optional `.sdd/audit.json` (rejecting symlink escapes). Missing `.sdd/audit.json` returns an empty config without error. Malformed JSON, empty/whitespace-only `allow` entries, entries containing newlines, or entries containing forbidden shell metacharacters (`>`, `<`, `|`, `;`, `$`, `(`, `)`, `&`, `` ` ``) return an explicit error (fail-safe per Hard Rule 4).
- Add `StackDefaultPrefixes(stackID string) []string`:
  - `gradle`: `./gradlew`, `gradle`
  - `maven`: `./mvnw`, `mvn`
  - `npm`: `npm test`, `npm run`
  - `go` / `other`: (covered by built-in `permittedPrefixes`)
- Add `IsCommandSafeWithPrefixes(cmdStr string, extraPrefixes []string) (bool, string)` enforcing all shell-character and dangerous-flag checks first, then matching `permittedPrefixes` + `extraPrefixes`. Keep `IsCommandSafe(cmdStr string)` delegating to `IsCommandSafeWithPrefixes(cmdStr, nil)`.
- Rewrite `ExtractValidationCommands(validationContent string) []string` to scan only properly closed ```` ```sdd-audit ```` fenced blocks (ignoring unclosed fences and non-`sdd-audit` code blocks such as ```` ```bash ````), ignoring empty lines and `#` comments, splitting `&&` sub-commands, and deduplicating in order. Prose table cells are never parsed as commands.

### Step 2: 4-state `CommandAudit` & `RunAudit` (`internal/audit/runner.go`)
- Add constants `StatusPassed = "passed"`, `StatusFailed = "failed"`, `StatusNotExecutable = "not-executable"`, `StatusSkipped = "skipped"`.
- Add `Status string `json:"status"``, `DurationMs int64 `json:"duration_ms"``, and `Reason string `json:"reason,omitempty"`` to `CommandAudit`.
- In `RunAudit`: load `.sdd/audit.json` via `LoadAuditConfig(root)` (returning error if invalid) and read `.sdd/manifest.json` via `scaffold.ReadManifest(root)` — if present and malformed, return an error (fail-safe); if present and valid, merge `StackDefaultPrefixes(scaffold.ResolveStack(m.Answers))`.
- Iterate over `commands`: if a previous command failed or was `not-executable`, append `CommandAudit{Command: cmdStr, Status: StatusSkipped}` for each remaining command; otherwise check `IsCommandSafeWithPrefixes`. If unsafe, set `Status: StatusNotExecutable`, `ExitCode: 126`, `Reason: reason`, `Error: fmt.Sprintf("safety violation: %s", reason)`, `report.Passed = false`. On execution, set `Duration` and `DurationMs = cmdAudit.Duration.Milliseconds()`, and `StatusPassed` or `StatusFailed`.

### Step 3: CLI output & tests (`internal/cli/audit.go`, `internal/audit/audit_test.go`, `internal/cli/audit_test.go`)
- Update `printAuditConsoleReport` to count and render `[PASS]`, `[FAIL]`, `[NOT-EXECUTABLE]`, and `[SKIPPED]` clearly, showing `cmdAudit.Reason` for `not-executable`.
- Update existing `audit_test.go` and `cli/audit_test.go` fixtures to use ```` ```sdd-audit ```` blocks, and add tests for:
  - prose table cells and non-`sdd-audit` / unclosed fences ignored; missing `sdd-audit` block error
  - `.sdd/audit.json` missing (defaults work), malformed/invalid entries rejected, symlink escape rejected, `.sdd/audit.json` allowing `./gradlew test` (and shell metacharacters still rejected even when prefix allowed), and `--timeout` honoured
  - disallowed command reporting `not-executable` with refusing rule (not `failed`) and subsequent commands `skipped`
  - `--json` fields (`command`, `status`, `exit_code`, `duration`, `duration_ms`, `reason`).

### Step 4: Templates, version bump & living docs
- Add an `sdd-audit` fenced block section to `internal/templates/data/tasks/{features,bugfixes,hotfixes}/validation.md` and `tasks/{features,bugfixes,hotfixes}/_templates/validation.md`.
- Bump `templates.Version` to `"2.14.0"` in `internal/templates/templates.go` and `internal/templates/templates_test.go`.
- Update `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` (`templates=2.14.0`), `.sdd/manifest.json`, `TECH_STACK.md`, `README.md`, and `ROADMAP.md`.

## 4. Implementation steps

| # | Step | Files | Proving test |
|---|---|---|---|
| 1 | Fenced `sdd-audit` extraction, `.sdd/audit.json` loader, stack prefixes, and 4-state `CommandAudit` | `internal/audit/runner.go`, `internal/audit/audit_test.go` | `go test -v ./internal/audit` |
| 2 | Update CLI console/JSON audit output and CLI audit tests | `internal/cli/audit.go`, `internal/cli/audit_test.go` | `go test -v ./internal/cli -run TestTaskAudit` |
| 3 | Update embedded & repo `validation.md` templates and bump `templates.Version` to `2.14.0` | `internal/templates/data/tasks/{features,bugfixes,hotfixes}/validation.md`, `tasks/{features,bugfixes,hotfixes}/_templates/validation.md`, `internal/templates/templates.go`, `internal/templates/templates_test.go` | `go test -v ./internal/templates` |
| 4 | Update root contracts, `.sdd/manifest.json`, and living docs; run full verification | `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.sdd/manifest.json`, `TECH_STACK.md`, `README.md`, `ROADMAP.md` | `make build && make verify && make lint && ./bin/sdd check --strict` |

## 5. Files to create or modify

| Path | Action | Reason |
|---|---|---|
| `internal/audit/runner.go` | modify | Fenced `sdd-audit` parser, `.sdd/audit.json`, stack prefixes, 4-state `CommandAudit` |
| `internal/audit/audit_test.go` | modify | Unit tests for fenced extraction, prose ignore, `.sdd/audit.json`, `not-executable`, `skipped`, timeout |
| `internal/cli/audit.go` | modify | Render `not-executable` and `skipped` in console output |
| `internal/cli/audit_test.go` | modify | Update fixture to `sdd-audit` block and test JSON/console statuses |
| `internal/templates/data/tasks/features/validation.md` | modify | Add `sdd-audit` fenced block section |
| `internal/templates/data/tasks/bugfixes/validation.md` | modify | Add `sdd-audit` fenced block section |
| `internal/templates/data/tasks/hotfixes/validation.md` | modify | Add `sdd-audit` fenced block section |
| `tasks/features/_templates/validation.md` | modify | Keep repo feature template aligned with `2.14.0` |
| `tasks/bugfixes/_templates/validation.md` | modify | Keep repo bugfix template aligned with `2.14.0` |
| `tasks/hotfixes/_templates/validation.md` | modify | Keep repo hotfix template aligned with `2.14.0` |
| `internal/templates/templates.go` | modify | Bump `Version` to `2.14.0` (Rule 16) |
| `internal/templates/templates_test.go` | modify | Update `TestVersion` to `2.14.0` |
| `AGENTS.md` | modify | Bump `templates=2.14.0` header |
| `CLAUDE.md` | modify | Bump `templates=2.14.0` header |
| `GEMINI.md` | modify | Bump `templates=2.14.0` header |
| `.sdd/manifest.json` | modify | Bump `templates.version` to `2.14.0` |
| `TECH_STACK.md` | modify | Document `.sdd/audit.json` and `2.14.0` verified fact |
| `README.md` | modify | Document `sdd-audit` blocks and `.sdd/audit.json` |
| `ROADMAP.md` | modify | Update `T-067` status |
| `.sdd/state/T-067/state.json` | create | Task token & lifecycle telemetry (`F-003`) |
| `.sdd/state/T-067/events.jsonl` | create | Task token & lifecycle event log (`F-003`) |
| `tasks/features/T-067-machine-readable-task-audit/*` | create | Task specification, plan, validation, review docs |

## 6. Risks & mitigations & rollback
- **Existing task `validation.md` files without `sdd-audit` blocks:** `RunAudit` returns a clear error stating no `sdd-audit` block was found instead of scraping prose cells. We update all test fixtures and task templates in the same change set.
- **Over-permissive `.sdd/audit.json`:** Shell metacharacters and dangerous flags (`-exec`, `--output`, etc.) are still checked before prefix matching so `.sdd/audit.json` cannot re-enable shell injection.
- **Rollback:** Revert the feature branch / merge commit (or delete the isolated worktree before merge) to restore `2.13.0` templates and table-based audit extraction cleanly with zero data-migration side effects.

## 7. Living docs & active feedback rules
- `TECH_STACK.md`: add `.sdd/audit.json` and `2.14.0` verified fact in §7.
- `README.md`: mention `sdd-audit` fenced blocks and `.sdd/audit.json` under `sdd task audit`.
- `ROADMAP.md`: update `T-067` status.
- **Rule F-001:** Resolve all Review Triad findings (Blockers, Warnings, Minors) before Gate 2.
- **Rule F-002:** Use repository-relative paths only in docs, templates, and tests (no `/Users/...` or `/home/...`).
- **Rule F-003:** Record session token telemetry via `sdd record-tokens T-067` and document in `validation.md`.

## 8. Approval
Approved by: Vikash   Date: 2026-12-03   Phrase received: `APPROVED T-067`

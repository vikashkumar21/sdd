---
status: draft
---
# Requirements — T-067 Machine-readable, configurable task audit

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Draft
Roadmap ref: `ROADMAP.md` T-067

## 1. Goal
Make `sdd task audit` deterministic and stack-configurable by reading commands exclusively from explicit fenced `sdd-audit` blocks in `validation.md` (never prose table cells), loading project-specific command whitelists from `.sdd/audit.json` (plus stack defaults), and distinguishing `passed`, `failed`, `not-executable`, and `skipped` outcomes in both console and `--json` output.

## 2. Scope & Non-Goals
**In scope:**
- Explicit ```` ```sdd-audit ```` fenced block extraction in `internal/audit/runner.go` (`ExtractValidationCommands`).
- Configurable whitelist in `.sdd/audit.json` (`allow` command prefixes) merged with built-in safe defaults and stack-aware defaults derived from `.sdd/manifest.json` (`gradle` -> `./gradlew`, `gradle`; `maven` -> `./mvnw`, `mvn`; `npm` -> `npm test`, `npm run`).
- Mandatory safety guards (rejecting shell metacharacters `>`, `<`, `|`, `;`, `$`, `(`, `)`, `&`, `` ` `` and dangerous flags `-exec`, `--output`, `--ext-diff`, `--eval`, `make -f/-C/--file/--directory`) applied to all commands regardless of `.sdd/audit.json`.
- Four explicit per-command statuses: `passed`, `failed`, `not-executable`, `skipped`.
- `--json` output including `command`, `status`, `exit_code`, `duration`, `duration_ms`, and `reason`/`error` per entry; `--timeout` flag honoured per command.
- Console output distinguishing `[PASS]`, `[FAIL]`, `[NOT-EXECUTABLE]`, and `[SKIPPED]`.
- Adding an `sdd-audit` fenced block placeholder to `tasks/{features,bugfixes,hotfixes}/_templates/validation.md` and `internal/templates/data/tasks/{features,bugfixes,hotfixes}/validation.md`, and bumping `templates.Version` to `2.14.0` per Hard Rule 16.

**Non-goals:**
- Changing spike closure or experiments tables (`T-068`).
- Executing arbitrary shell scripts or pipelines.

## 3. Functional Requirements

| ID | Requirement | Priority | Verification |
|---|---|---|---|
| R-001 | The system SHALL extract verification commands exclusively from properly closed ```` ```sdd-audit ```` fenced blocks in `validation.md`, ignoring blank lines and `#` comment lines, splitting `&&`-chained commands, and never treating prose Markdown table cells or other code blocks as commands. | P0 | `test` (`TestExtractValidationCommands`) |
| R-002 | The system SHALL load optional `.sdd/audit.json` (`{"allow": [...]}`) via confined `os.OpenRoot` reads, merge it with built-in safe prefixes and stack defaults resolved from `.sdd/manifest.json`, fail safe on malformed `.sdd/audit.json` or `.sdd/manifest.json`, and unconditionally reject shell metacharacters and dangerous flags. | P0 | `test` (`TestLoadAuditConfig`, `TestIsCommandSafe`) |
| R-003 | The system SHALL report per-command `status` (`passed`, `failed`, `not-executable`, `skipped`), `exit_code`, `duration`, `duration_ms`, and `reason`, reporting disallowed commands as `not-executable` with the refusing rule, marking subsequent commands `skipped` after any `failed` or `not-executable` entry, and honouring `--timeout` per command. | P0 | `test` (`TestRunAudit`) |
| R-004 | The system SHALL render `[PASS]`, `[FAIL]`, `[NOT-EXECUTABLE]`, and `[SKIPPED]` in `sdd task audit` console output and emit `command`, `status`, `exit_code`, `duration`, `duration_ms`, and `reason` in `--json` mode. | P0 | `test` (`TestTaskAudit`) |
| R-005 | The system SHALL include an `sdd-audit` fenced block in `tasks/{features,bugfixes,hotfixes}/_templates/validation.md` and embedded `validation.md` templates, bump `templates.Version` to `2.14.0` (Rule 16), and pass `make verify`, `make lint`, `make build`, `./bin/sdd check --strict`, and fresh-kit checks with zero third-party dependencies (`D-007`). | P0 | `test` + `inspection` |

## 4. Constraints & Assumptions
- Standard library only (`D-007`).
- Deterministic ordering and output (`Rule 8`).
- Filesystem reads for `.sdd/audit.json` confined via `os.OpenRoot`.
- Active human feedback rules: `F-001`, `F-002`, `F-003`.

## 5. Acceptance Criteria
1. Prose cells in `validation.md` never become executable commands.
2. `.sdd/audit.json` can allow `./gradlew test` and `sdd task audit` runs it with `--timeout` honoured.
3. A disallowed command reports `not-executable` with the rule that refused it, not `failed`.
4. `--json` includes `command`, `status`, `exit_code`, `duration`, and `duration_ms` per entry.

## 6. Dependencies
- `D-007` (standard library only), `D-013` (embedded templates), `T-066` (`scaffold.ResolveStack`).

## 7. Open questions
(none)

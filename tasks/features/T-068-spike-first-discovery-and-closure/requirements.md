---
status: draft
---
# Requirements — T-068 Spike-first discovery and spike closure

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Draft
Roadmap ref: `ROADMAP.md` T-068

## 1. Goal
Make brownfield/exploratory discovery default to the `spike` typology (`tasks/spikes/T-xxx-*`), add an audited `## Experiments` table (`Command`, `Result`, `Grade`) to spike `findings.md`, allow spikes to close cleanly with `ACCEPTED T-xxx` without implementation or Review Triad phases, and surface per-task evidence coverage in `sdd status`.

## 2. Scope & Non-Goals
**In scope:**
- `internal/feature/feature.go`: accept `"discovery"` as a typology alias mapping to `TypologySpike`.
- `internal/cli/task.go` & `internal/cli/cli.go`: default `sdd task new` `--type` flag to `"spike"` (explicit `--type feature|bugfix|hotfix|spike|discovery` supported).
- `internal/cli/prompt_discovery.go`: when `sdd prompt discovery` runs for a discovery task in `ROADMAP.md` without an existing folder (or with `--scaffold`), scaffold `tasks/spikes/T-xxx-*` using a deterministic slug from the `ROADMAP.md` title, and instruct the analyst to record experiments and conclude via `ACCEPTED T-xxx`.
- `internal/templates/data/tasks/spikes/findings.md` & `tasks/spikes/_templates/findings.md`: add `## Experiments` table (`| ID | Command | Result | Grade |`) and `Accepted by: ______   Date: ______   Phrase received: ACCEPTED T-xxx` closure sign-off line.
- `internal/templates/data/base/contract.md.tmpl` (and root contracts `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` + `.sdd/manifest.json`): document lighter spike closure (`ACCEPTED T-xxx`) without Phase B/C implementation or Review Triad, bumping `templates.Version` to `2.15.0` (Rule 16) without introducing stack-specific tokens.
- `internal/check/check.go`: validate `## Experiments` table rows on spike tasks (every non-placeholder row must have non-empty `Command` and `Result` cells), and allow spike tasks in `awaiting review` / `done` to close with `Status: Concluded` and non-blank `Accepted by:` without requiring `validation.md` or `review.md`.
- `internal/status/status.go`: compute `Evidence *EvidenceCoverage` (`Covered`, `Total`, `Percent`) per active task from `validation.md` traceability rows or spike `findings.md` `## Experiments` rows, reporting it in `RenderText` and `RenderJSON`, and update `GateInfo` for `awaiting review` spikes to reference `findings.md` and `ACCEPTED T-xxx`.

**Non-goals:**
- Single source of truth for verified facts (`T-071`) or machine-checkable Coverage Ledger rerun probes and grade enums (`T-073`).

## 3. Functional Requirements

| ID | Requirement | Priority | Verification |
|---|---|---|---|
| R-001 | The system SHALL default `sdd task new` to `spike`, accept `--type discovery` as an alias for `spike`, and have `sdd prompt discovery` default to/scaffold `tasks/spikes/T-xxx-*` for discovery tasks present in `ROADMAP.md` (or when `--scaffold` is passed), preserving `"<ID> folder not found"` when no `ROADMAP.md` discovery row exists. | P0 | `test` (`TestParseTypology`, `TestTaskNewDefaultSpike`, `TestPromptDiscovery`) |
| R-002 | The system SHALL include an `## Experiments` table (`ID`, `Command`, `Result`, `Grade`) and an unfilled `Accepted by:` sign-off line in `tasks/spikes/_templates/findings.md` and embedded `spikes/findings.md`, and `sdd check` SHALL reject any experiment row missing `Command` or `Result` (while keeping `Grade` informational until `T-073`). | P0 | `test` (`TestCheckSpikeExperiments`) |
| R-003 | The system SHALL allow `spike` tasks to close on `Status: Concluded` with non-blank `Accepted by:` (`ACCEPTED T-xxx`) without Phase B implementation, `validation.md`, or Phase C.2 Review Triad in both `contract.md.tmpl` and `sdd check`, while still requiring `hypotheses.md`, `findings.md`, and `plan.md`. | P0 | `test` (`TestCheckSpikeClosure`) |
| R-004 | The system SHALL compute per-task evidence coverage (`covered`, `total`, `percent`) in `internal/status` from `validation.md` traceability rows or spike `findings.md` `## Experiments` rows, render it in `RenderText` and `RenderJSON` on `ActiveTasks`, and show `ACCEPTED T-xxx` in spike `GateInfo`. | P0 | `test` (`TestStatusEvidenceCoverage`) |
| R-005 | The system SHALL bump `templates.Version` to `2.15.0` (Rule 16), align root contracts (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`) and `.sdd/manifest.json`, and pass `make build`, `make verify`, `make lint`, `./bin/sdd check --strict`, and fresh-kit checks with zero third-party dependencies (`D-007`). | P0 | `test` + `inspection` |

## 4. Constraints & Assumptions
- Standard library only (`D-007`).
- Deterministic ordering and output (`Rule 8`).
- Active human feedback rules: `F-001`, `F-002`, `F-003`.

## 5. Acceptance Criteria
1. Discovery creates/targets `tasks/spikes/T-xxx-*`, and `sdd task new` defaults to `spike`.
2. A spike can be closed with `ACCEPTED T-xxx` without implementation phases.
3. `sdd status` reports evidence coverage per active task.
4. The `## Experiments` table is validated (every row has a non-empty `Command` and `Result`).

## 6. Dependencies
- `D-007` (standard library only), `D-013` (embedded templates).

## 7. Open questions
(none)

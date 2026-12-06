---
status: draft
---
# Requirements — T-069 sdd check: allowed values in enum errors and mechanical --fix

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Draft
Roadmap ref: `ROADMAP.md` T-069

## 1. Goal
Ensure every unrecognised enum error or warning emitted by `sdd check` explicitly lists its allowed values, and extend `sdd check --fix` (`internal/repair`) to add missing `ROADMAP.md` task row stubs for orphaned task folders (alongside contract parity and table delimiters) idempotently and without editing prose.

## 2. Scope & Non-Goals
**In scope:**
- `internal/roadmap/roadmap.go`: export `AllowedStatuses() []string` returning the canonical list of valid task statuses (`Not started`, `Specifying`, `Awaiting plan approval`, `Implementing`, `Awaiting review`, `Done`, `Blocked (<reason>)`).
- `internal/check/check.go`: ensure every unrecognised enum message (`roadmap-drift` unrecognised status, `techstack-dep-direction`, `techstack-dep-status`, `lifecycle-status`, and `review-status`) explicitly includes the allowed values list (noting `internal/doc/lifecycle.go` and `internal/check/review.go` already include allowed lists).
- `internal/repair/repair.go`: add `planRoadmapRowRepairs` to `PlanRepairs` so `sdd check --fix` adds a deterministic stub row (`| T-xxx | <Title> | S | none | TODO(human) | none | Not started |`) in `ROADMAP.md` for any existing `tasks/<typology>/T-xxx-<slug>/` (or legacy `<typology>/T-xxx-<slug>/`) folder missing a `ROADMAP.md` row, without modifying surrounding prose, and remaining 100% idempotent on repeated runs.
- Unit tests in `internal/roadmap/roadmap_test.go`, `internal/check/check_test.go`, and `internal/repair/repair_test.go`.

**Non-goals:**
- Changing `templates.Version` (no template or agent contract files modified).
- Auto-repairing prose or non-mechanical semantic errors.

## 3. Functional Requirements

| ID | Requirement | Priority | Verification |
|---|---|---|---|
| R-001 | The system SHALL include the allowed values list in every unrecognised enum finding emitted by `sdd check` (specifically `roadmap-drift` unrecognised status, `techstack-dep-direction`, `techstack-dep-status`, and `lifecycle-status`). | P0 | `test` (`TestCheckEnumErrorMessages`) |
| R-002 | The system SHALL extend `repair.PlanRepairs` so `sdd check --fix` appends a deterministic `ROADMAP.md` task row stub for any existing task folder (`tasks/<typology>/T-xxx-<slug>/` or legacy `<typology>/T-xxx-<slug>/`) that has no `ROADMAP.md` row, without editing any prose. | P0 | `test` (`TestRepairMissingRoadmapRow`) |
| R-003 | The system SHALL keep `sdd check --fix` idempotent: running `PlanRepairs` / `Apply` a second time after applying repairs SHALL produce zero patches and leave prose untouched. | P0 | `test` (`TestRepairMissingRoadmapRow`, `TestRepairContractParity`) |
| R-004 | The system SHALL pass `make build`, `make verify`, `make lint`, and `./bin/sdd check --strict` with zero third-party dependencies (`D-007`). | P0 | `test` + `inspection` |

## 4. Constraints & Assumptions
- Standard library only (`D-007`).
- Deterministic ordering and output (`Rule 8`).
- Active human feedback rules: `F-001`, `F-002`, `F-003`.

## 5. Acceptance Criteria
1. Each "unrecognised" enum message in `sdd check` includes the allowed list.
2. `sdd check --fix` is idempotent across contract parity and missing `ROADMAP.md` row stubs.
3. `sdd check --fix` never edits prose.

## 6. Dependencies
- `D-007` (standard library only).

## 7. Open questions
(none)

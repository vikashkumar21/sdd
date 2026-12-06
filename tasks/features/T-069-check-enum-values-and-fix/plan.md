---
status: draft
---
# Plan — T-069 sdd check: allowed values in enum errors and mechanical --fix

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Approved
Roadmap ref: `ROADMAP.md` T-069

## 1. Approach summary
Export `roadmap.AllowedStatuses()`, include the allowed values list in `roadmap-drift` (and verify all other enum checks in `internal/check` include allowed lists), and add deterministic, idempotent `planRoadmapRowRepairs` to `internal/repair/repair.go` to insert missing `ROADMAP.md` row stubs for unlinked task folders without touching prose.

## 2. Decisions (new or affected)
None. Relies on `D-007` (stdlib only).

## 3. Detailed design

### Step 1: Allowed values in enum errors (`internal/roadmap/roadmap.go`, `internal/check/check.go`)
- In `internal/roadmap/roadmap.go`: add `AllowedStatuses() []string` returning `[]string{"Not started", "Specifying", "Awaiting plan approval", "Implementing", "Awaiting review", "Done", "Blocked (<reason>)"}`.
- In `internal/check/check.go`: update `roadmap-drift` unrecognised status message to `"%s has an unrecognised status %q (allowed: %s)"` using `strings.Join(roadmap.AllowedStatuses(), ", ")`. Audited `internal/doc/lifecycle.go` (`lifecycle-status`), `internal/check/review.go` (`review-status`), and `internal/check/check.go` (`techstack-dep-direction`, `techstack-dep-status`) — all already include their allowed lists.
- Add `TestCheckEnumErrorMessages` in `internal/check/check_test.go` and `TestAllowedStatuses` in `internal/roadmap/roadmap_test.go`.

### Step 2: Mechanical missing `ROADMAP.md` row stub repair (`internal/repair/repair.go`, `internal/repair/repair_test.go`)
- Add `planRoadmapRowRepairs(root string, shouldInclude func(string) bool, existingPatches []Patch) (Patch, bool, error)` (or update any existing `ROADMAP.md` patch in `plan.Patches` in place so `planTableRepairs` and `planRoadmapRowRepairs` compose cleanly without colliding in `Apply` or `approved` maps):
  - If `!shouldInclude("ROADMAP.md")`, do nothing.
  - Use existing `ROADMAP.md` patch's `Modified` content if `planTableRepairs` already produced one; otherwise read `ROADMAP.md` from disk (return if missing).
  - Parse existing tasks via `roadmap.Parse`; collect `existing[strings.ToUpper(t.ID)] = true`.
  - Scan `tasks/{features,bugfixes,hotfixes,spikes}` and legacy `{features,bugfixes,hotfixes,spikes}` in deterministic sorted order, skipping `_templates` and directories not matching `^T-\d{3}(?:\.\d+)?-[a-z0-9-]+$`, for task IDs not in `existing` (deduplicated by `T-xxx`).
  - If none missing, return no patch.
  - Inspect the target `| ID | ... |` task table header columns (supporting both the 7-column standard schema and narrower schemas like 4-column `| ID | Title | Size | Status |`) and format each stub row to match the table's exact column count (e.g., `| T-xxx | <TitleFromSlug> | S | none | TODO(human) | none | Not started |` for 7 columns). Insert right after the last `| T-... |` row (or after the header separator if no `| T-... |` rows exist yet; skip safely if no task table exists), preserving all prose verbatim.
  - Merge into the existing `ROADMAP.md` patch (preserving `Original`) or append a new `Patch` with rule `"feature-folder"`.
- Add `TestRepairMissingRoadmapRow` in `internal/repair/repair_test.go` verifying stub insertion, prose preservation, composition with `planTableRepairs`, `--file` filter exclusion, and idempotency (`PlanRepairs` after `Apply` yields 0 patches).

## 4. Implementation steps

| # | Step | Files | Proving test |
|---|---|---|---|
| 1 | Add `roadmap.AllowedStatuses()` and include allowed lists in `internal/check` enum errors | `internal/roadmap/roadmap.go`, `internal/roadmap/roadmap_test.go`, `internal/check/check.go`, `internal/check/check_test.go` | `go test -v ./internal/roadmap -run TestAllowedStatuses && go test -v ./internal/check -run TestCheckEnumErrorMessages` |
| 2 | Add idempotent `planRoadmapRowRepairs` to `internal/repair` | `internal/repair/repair.go`, `internal/repair/repair_test.go` | `go test -v ./internal/repair -run TestRepair` |
| 3 | Update living docs and run full verification | `TECH_STACK.md`, `README.md`, `ROADMAP.md` | `make build && make verify && make lint && ./bin/sdd check --strict` |

## 5. Files to create or modify

| Path | Action | Reason |
|---|---|---|
| `internal/roadmap/roadmap.go` | modify | Export `AllowedStatuses()` |
| `internal/roadmap/roadmap_test.go` | modify | Test `AllowedStatuses()` |
| `internal/check/check.go` | modify | Include allowed values list in `roadmap-drift` enum error |
| `internal/check/check_test.go` | modify | Add `TestCheckEnumErrorMessages` |
| `internal/repair/repair.go` | modify | Add `planRoadmapRowRepairs` for missing `ROADMAP.md` task row stubs |
| `internal/repair/repair_test.go` | modify | Add `TestRepairMissingRoadmapRow` (prose preservation + idempotency) |
| `TECH_STACK.md` | modify | Add verified fact in §7 |
| `README.md` | modify | Document mechanical `--fix` missing-row stub repair |
| `ROADMAP.md` | modify | Update `T-069` status |
| `.sdd/state/T-069/state.json` | create | Task token telemetry (`F-003`) |
| `.sdd/state/T-069/events.jsonl` | create | Task token event log (`F-003`) |
| `tasks/features/T-069-check-enum-values-and-fix/*` | create | Task specification, plan, validation, review docs |

## 6. Risks, mitigations & rollback
- **`ROADMAP.md` with no existing task rows:** If `ROADMAP.md` has a header separator `|---|---|---|---|---|---|---|` under `## Tasks` / `### M...` but no `| T-... |` rows yet, insert after the separator line; if no task table exists at all, skip safely rather than corrupting prose.
- **Rollback:** Revert the feature branch / merge commit cleanly.

## 7. Living docs & active feedback rules
- `TECH_STACK.md`: add verified fact in §7.
- `README.md`: note `sdd check --fix` missing `ROADMAP.md` row stub repair.
- `ROADMAP.md`: update `T-069` status.
- **Rule F-001:** Resolve all Review Triad findings before Gate 2.
- **Rule F-002:** Repository-relative paths only.
- **Rule F-003:** Record session token telemetry via `sdd record-tokens T-069`.

## 8. Approval
Approved by: Vikash   Date: 2026-12-06   Phrase received: `APPROVED T-069`

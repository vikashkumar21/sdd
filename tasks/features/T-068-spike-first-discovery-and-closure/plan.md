---
status: draft
---
# Plan — T-068 Spike-first discovery and spike closure

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Approved
Roadmap ref: `ROADMAP.md` T-068

## 1. Approach summary
Make `spike` the default typology for `sdd task new` and `sdd prompt discovery`, add an audited `## Experiments` table and unfilled `Accepted by:` (`ACCEPTED T-xxx`) closure sign-off to spike `findings.md` templates and `contract.md.tmpl`, validate spike experiments and lighter spike closure in `internal/check`, and compute per-task evidence coverage in `internal/status`. Bump `templates.Version` to `2.15.0`.

## 2. Decisions (new or affected)
None. Relies on `D-007` (stdlib only) and `D-013` (embedded templates).

## 3. Detailed design

### Step 1a: `ParseTypology` & `sdd task new` default (`internal/feature/feature.go`, `internal/cli/task.go`, `internal/cli/cli.go`)
- In `internal/feature/feature.go`: in `ParseTypology`, accept `"discovery"` as an alias for `TypologySpike`.
- In `internal/cli/task.go` and `internal/cli/cli.go`: change `runTaskNewWithFlag` default `--type` from `"feature"` to `"spike"`, and update usage strings to document `feature|bugfix|hotfix|spike|discovery`.

### Step 1b: Spike-first `sdd prompt discovery` (`internal/cli/prompt_discovery.go`)
- Add `--scaffold` flag to `sdd prompt discovery`.
- When `rawTaskID` is resolved (explicitly or from `ROADMAP.md`) and has no task directory yet: ONLY auto-scaffold `tasks/spikes/T-xxx-<slug>/` via `feature.NewWithOptions` if `--scaffold` is set OR `T-xxx` exists in `ROADMAP.md` as an open task (preserving `"T-xxx folder not found"` when no `ROADMAP.md` row exists, e.g. `TestPromptDiscovery_NegativeCases`). Derive `<slug>` deterministically from the `ROADMAP.md` task title (lowercase ASCII alphanumeric segments joined by `-`, fallback `discovery`).
- Update discovery prompt instructions to reference `tasks/spikes/T-xxx-*`, `## Experiments`, and `ACCEPTED T-xxx` closure.

### Step 2: Spike templates, contract & version bump (`internal/templates/`, `tasks/spikes/_templates/`, root contracts)
- Update `internal/templates/data/tasks/spikes/findings.md` and `tasks/spikes/_templates/findings.md` to include `## Experiments` (`| ID | Command | Result | Grade |`) and `Accepted by: ______   Date: ______   Phrase received: ACCEPTED T-xxx`.
- Update `internal/templates/data/base/contract.md.tmpl` (Workflow section) to state that `spike` tasks conclude on `findings.md` + `ACCEPTED T-xxx` without Phase B/C implementation or Review Triad (using stack-neutral prose so `checkContractStack` and `TestCheckContractsMatch` remain clean).
- Bump `templates.Version` to `"2.15.0"` in `internal/templates/templates.go` and `internal/templates/templates_test.go`, and align `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.sdd/manifest.json`.

### Step 3: Spike experiments & closure validation (`internal/check/check.go`, `internal/check/check_test.go`)
- Add `checkSpikeFindings(rel, content, id, taskStatus string)` in `internal/check/check.go`:
  - Parse `## Experiments` table in `findings.md` (when present, or required when spike task is `awaiting review` / `done`): every non-placeholder row (`ID != "E1"` with `<...>` template values) must have non-empty `Command` and `Result` cells (rejecting empty cells or `<...>` placeholders with `spike-experiments` Error; `Grade` remains informational until `T-073`).
  - When a spike task is `awaiting review` or `done`, require `findings.md` to have `Status: Concluded` (not `Draft | Concluded`) and a non-blank `Accepted by:` line (not `______` or `<human>`), without requiring `validation.md` or `review.md`.

### Step 4: Evidence coverage & spike `GateInfo` in `sdd status` (`internal/status/status.go`, `internal/status/status_test.go`)
- Add `EvidenceCoverage` (`Covered int `json:"covered"``, `Total int `json:"total"``, `Percent int `json:"percent"``) and `Evidence *EvidenceCoverage `json:"evidence,omitempty"`` on `TaskInfo`.
- Compute `Evidence` per task in `Scan` for `ActiveTasks`:
  - For `spike` tasks with `findings.md`: count rows in `## Experiments` (or `## 1. Summary of Discoveries` if no `## Experiments`) with non-empty `Result`/`Outcome` (excluding `<...>` placeholders) vs total rows.
  - For non-spike tasks with `validation.md`: count rows in `## 1. Traceability matrix` whose `Result` is `PASS` or `Verified` (case-insensitive) vs total rows.
- In `buildTaskInfo`, when `typology == "spike"` and status is `awaiting review`, set `GateInfo.Action` to `"Review <folder>/findings.md; reply 'ACCEPTED T-xxx'"`.
- In `RenderText(ps *ProjectStatus)`, print `  Evidence: X/Y (Z%)` in each active task block when `at.Evidence != nil && at.Evidence.Total > 0` (`RenderJSON` emits `evidence` automatically).

## 4. Implementation steps

| # | Step | Files | Proving test |
|---|---|---|---|
| 1a | `ParseTypology` `"discovery"` alias and `sdd task new` default `"spike"` | `internal/feature/feature.go`, `internal/feature/feature_test.go`, `internal/cli/task.go`, `internal/cli/cli.go`, `internal/cli/task_test.go`, `internal/cli/cli_test.go` | `go test -v ./internal/feature ./internal/cli -run "TestParseTypology\|TestTaskNew"` |
| 1b | Spike-first `sdd prompt discovery` auto-scaffolding & guidance | `internal/cli/prompt_discovery.go`, `internal/cli/prompt_discovery_test.go` | `go test -v ./internal/cli -run TestPromptDiscovery` |
| 2 | Update spike `findings.md` templates, `contract.md.tmpl`, and bump `templates.Version` to `2.15.0` | `internal/templates/data/tasks/spikes/findings.md`, `tasks/spikes/_templates/findings.md`, `internal/templates/data/base/contract.md.tmpl`, `internal/templates/templates.go`, `internal/templates/templates_test.go` | `go test -v ./internal/templates` |
| 3 | Validate spike `## Experiments` and lighter `ACCEPTED T-xxx` closure in `internal/check` | `internal/check/check.go`, `internal/check/check_test.go` | `go test -v ./internal/check -run "TestCheckSpike\|TestCheckContractsMatch"` |
| 4 | Compute and display per-task evidence coverage & spike `GateInfo` in `internal/status` | `internal/status/status.go`, `internal/status/status_test.go` | `go test -v ./internal/status` |
| 5 | Update root contracts, `.sdd/manifest.json`, living docs; run full verification | `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.sdd/manifest.json`, `TECH_STACK.md`, `README.md`, `ROADMAP.md` | `make build && make verify && make lint && ./bin/sdd check --strict` |

## 5. Files to create or modify

| Path | Action | Reason |
|---|---|---|
| `internal/feature/feature.go` | modify | Accept `"discovery"` alias for `TypologySpike` |
| `internal/feature/feature_test.go` | modify | Test `ParseTypology("discovery")` |
| `internal/cli/task.go` | modify | Default `sdd task new --type` to `"spike"` |
| `internal/cli/cli.go` | modify | Update `task new` usage text |
| `internal/cli/task_test.go` | modify | Test `sdd task new` default spike & `--type discovery` |
| `internal/cli/cli_test.go` | modify | Update/verify `task new` CLI tests |
| `internal/cli/prompt_discovery.go` | modify | Default discovery scaffolding/guidance to `tasks/spikes/T-xxx-*` and `ACCEPTED T-xxx` |
| `internal/cli/prompt_discovery_test.go` | modify | Test `sdd prompt discovery` spike scaffolding, guidance, and negative cases |
| `internal/templates/data/tasks/spikes/findings.md` | modify | Add `## Experiments` table & unfilled `Accepted by:` sign-off |
| `tasks/spikes/_templates/findings.md` | modify | Align repo spike template with `2.15.0` |
| `internal/templates/data/base/contract.md.tmpl` | modify | Document lighter spike closure (`ACCEPTED T-xxx`) |
| `internal/templates/templates.go` | modify | Bump `Version` to `2.15.0` (Rule 16) |
| `internal/templates/templates_test.go` | modify | Update `TestVersion` to `2.15.0` |
| `internal/check/check.go` | modify | Validate spike `## Experiments` rows and `ACCEPTED T-xxx` closure |
| `internal/check/check_test.go` | modify | Add `TestCheckSpikeExperiments` & `TestCheckSpikeClosure` |
| `internal/status/status.go` | modify | Add `EvidenceCoverage` per active task in `Scan` & `RenderText` and spike `GateInfo` |
| `internal/status/status_test.go` | modify | Add `TestStatusEvidenceCoverage` |
| `AGENTS.md` | modify | Sync `2.15.0` contract |
| `CLAUDE.md` | modify | Sync `2.15.0` contract |
| `GEMINI.md` | modify | Sync `2.15.0` contract |
| `.sdd/manifest.json` | modify | Bump `templates.version` to `2.15.0` |
| `TECH_STACK.md` | modify | Document `2.15.0` & spike closure verified fact in §7 |
| `README.md` | modify | Document spike-first discovery & evidence coverage |
| `ROADMAP.md` | modify | Update `T-068` status |
| `.sdd/state/T-068/state.json` | create | Task token telemetry (`F-003`) |
| `.sdd/state/T-068/events.jsonl` | create | Task token event log (`F-003`) |
| `tasks/features/T-068-spike-first-discovery-and-closure/*` | create | Task specification, plan, validation, review docs |

## 6. Risks, mitigations & rollback
- **Existing `sdd task new` callers expecting `feature`:** All existing repo tests pass `--type` explicitly; `sdd feature new` remains unchanged (`TypologyFeature`).
- **`TestPromptDiscovery_NegativeCases` (unknown task ID without `ROADMAP.md`):** Auto-scaffolding only triggers when `--scaffold` is set or when `T-xxx` exists in `ROADMAP.md` as an unfoldered discovery task, preserving `"<ID> folder not found"`.
- **Existing spike `findings.md` without `## Experiments`:** `checkSpikeFindings` validates `## Experiments` rows when the section exists and requires it for `awaiting review`/`done` spikes, while keeping legacy `dbguard-kit` unaffected.
- **`coordinator.Qualify` (`sdd task merge`):** `sdd task merge` continues to check `review.md` for non-spike tasks; spikes close via `ACCEPTED T-xxx` + human merge/commit.
- **Rollback:** Revert the feature branch / merge commit to restore `2.14.0` cleanly.

## 7. Living docs & active feedback rules
- `TECH_STACK.md`: add `2.15.0` & spike closure verified fact in §7.
- `README.md`: document spike-first `sdd task new` / `sdd prompt discovery` and `sdd status` evidence coverage.
- `ROADMAP.md`: update `T-068` status.
- **Rule F-001:** Resolve all Review Triad findings before Gate 2.
- **Rule F-002:** Repository-relative paths only.
- **Rule F-003:** Record session token telemetry via `sdd record-tokens T-068`.

## 8. Approval
Approved by: Vikash   Date: 2026-12-04   Phrase received: `APPROVED T-068`

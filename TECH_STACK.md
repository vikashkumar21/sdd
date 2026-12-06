# TECH_STACK — sdd

> **ALWAYS BE DETERMINISTIC. Human approval resolves every decision.**

Status: living document · Last updated: 2026-12-06

**How to read this file.** Every decision has an ID (`D-xxx`) in the Decision register (§6) with a status:

- **Approved** — human-approved, binding.
- **Proposed** — agent or tool recommendation, not binding.
- **Open** — needs a decision at the named task.

Anything `sdd init` inferred from file names (commands, directories, CI, dependency manifests) is **unverified** until a task verifies it. Nothing marked Proposed or Open may be encoded in code until it is Approved.

## 1. Stack at a glance

| Layer | Choice | Status | Decision |
|---|---|---|---|
| Language | Go, standard library only | Approved | D-003, D-007 |
| Go language version in `go.mod` | 1.27 (aligns with host toolchain) | Approved | D-015 |
| Build | `make build` | Approved | D-004 |
| Test | `make test` (`make verify` = format check, vet, tests) | Approved | D-004 |
| Lint | `make lint` (golangci-lint v2) | Approved | D-004 |
| Format | `make fmt` (`gofmt -s`) | Approved | D-004 |
| Templates | Go `text/template`, embedded, with an optional override directory | Approved (embedding and override), Proposed (syntax) | D-013, D-016 |
| Distribution | Single static binary, no cgo | Approved | D-007 |

## 2. Design principles

1. **Pure planning, effects at the edge.** `scaffold.BuildPlan` reads the project and returns a plan without writing; `scaffold.Apply` is the only function that writes. Everything the human sees in a dry run is exactly what Apply does.
2. **Never overwrite.** Existing files are skipped or merged through a managed block; replacements require `--force` and always leave a backup.
3. **Determinism.** Time is injected; all lists are sorted or in canonical order; the same inputs produce byte-identical files (tested).
4. **Fail safe.** Invalid answers, unknown languages, broken templates, or unsafe paths are errors, never defaults.
5. **One source for each fact.** Markers live in `block`, roadmap parsing in `roadmap`, atomic writes in `fsutil`.

## 3. Architecture

```mermaid
flowchart TD
    M["cmd/sdd: main"] --> C["internal/cli: dispatch, flags, prompts"]
    C --> D["detect: read-only scan"]
    C --> S["scaffold: Answers, Plan, Apply, manifest"]
    S --> T["templates: embedded files, override dir, language packs, stack profiles"]
    S --> B["block: managed-block markers"]
    S --> U["fsutil: atomic writes"]
    C --> K["check: consistency rules"]
    K --> R["roadmap: task rows and statuses"]
    K --> B
    C --> F["feature: new task folder"]
    F --> R
    F --> U
    C --> X["context: staged kickoff context and sdd ingest"]
    X --> U
    K --> X
    K --> P["markdown: robust fence and table scanner"]
    K --> W["suppress: finding waivers in .sdd/suppressions.json"]
    C --> Y["repair: safe mechanical repair engine"]
    Y --> U
    Y --> B
    Y --> P
    Y --> W
    W --> U
    C --> Z["permissions: agent permission configs (Claude, Cursor, Gemini)"]
    Z --> U
```

### Data flow of `sdd init`

1. Refuse unsafe roots (`/`, `$HOME`); refuse an already-initialised project unless `--force`.
2. `detect` scans file names and a few manifests (read-only) and suggests mode, languages, and commands.
3. Answers come from flags, prompts (terminal only), or defaults (`--yes`), and are validated and put in canonical order.
4. `scaffold.BuildPlan` renders every file in memory and decides create, merge, replace, or skip per file.
5. The plan is printed; `--dry-run` stops here; otherwise the human confirms.
6. `scaffold.Apply` writes atomically, backs up anything replaced, and writes `.sdd/manifest.json` last.

## 4. Directory layout

```
cmd/sdd/              main: wires the real terminal, clock, and environment into cli.Run
internal/cli/         command dispatch, flag parsing, prompts, init/check/feature/prompt commands
internal/detect/      read-only project scan (languages, mode, stack, suggested commands)
internal/scaffold/    answers, plan, apply, manifest
internal/templates/   embedded templates (data/), override directory, language packs, stack profiles (stacks/)
internal/check/       consistency rules (testdata/dbguard-kit is a real hand-made kit used as a regression fixture)
internal/feature/     creation of tasks/<typology>/T-xxx-<slug>/
internal/roadmap/     parsing and editing of task rows
internal/block/       managed contract block markers
internal/fsutil/      atomic file writes
internal/install/     cross-platform user-level binary self-installation and PATH configuration
internal/permissions/ agent permission manifest generation (.claude, .cursor, .gemini)
internal/docflow/     domain flow & visual architecture documentation engine (init, flow)
internal/passport/    deterministic project passport and micro-index generator for progressive disclosure
internal/transcript/  bounded Antigravity JSONL transcript summariser and confined source resolver
internal/repair/      safe interactive mechanical repair engine (contract parity, table alignment)
internal/suppress/    finding waivers and baseline suppression register (.sdd/suppressions.json)
internal/version/     build version (set with -ldflags)
```

## 5. Conventions

- **Commit convention:** Conventional Commits (Proposed, D-005).
- **Tests:** standard library, table-driven, temporary directories, a fixed clock, and golden comparisons of two identical runs. Run `make verify`.
- **Verification commands:** recorded exactly in each task's `validation.md`.
- **No cgo; no third-party dependencies.**

## 6. Decision register

| ID | Decision | Status | Resolve at | Notes |
|---|---|---|---|---|
| D-001 | Project name `sdd` and module path `github.com/vikashkumar21/sdd` | **Approved** 2026-10-26 | n/a | Module path `github.com/vikashkumar21/sdd` |
| D-002 | Spec-driven workflow with human gates; the human commits; agent contracts in CLAUDE.md, GEMINI.md, AGENTS.md | **Approved** 2026-10-26 | n/a | This repository uses its own kit |
| D-003 | Language: Go | **Approved** 2026-10-26 | n/a | |
| D-004 | Build, test, lint, and format toolchain | **Approved** 2026-10-29 | n/a | Makefile targets; verified locally with Go 1.27.3 and golangci-lint v2.15.0 in T-002 |
| D-005 | Commit message convention | Proposed | T-002 | Conventional Commits |
| D-006 | Build a thin own tool instead of adopting GitHub Spec Kit or OpenSpec | **Approved** 2026-10-26 | n/a | Human decision X1; hypothesis H2 in MISSION.md keeps this under review |
| D-007 | Go, standard library only, single static binary | **Approved** 2026-10-26 | n/a | Human decision X2 |
| D-008 | Command name `sdd` | **Approved** 2026-10-26 | n/a | Human decision X3; check `which sdd` for a clash on the maintainer's machine |
| D-009 | v1 scope: init, check, feature new, prompt, version; upgrade in v1.1 | **Approved** 2026-10-26 | n/a | Human decision X4 |
| D-010 | Brownfield policy: never overwrite; managed-block merge into agent files; a Discovery task is seeded | **Approved** 2026-10-26 | n/a | Human decision X5 |
| D-011 | Language packs in v1: Go, Java, Python, TypeScript, plus a generic fallback | **Approved** 2026-10-26 | n/a | Human decision X6 (Python and TypeScript added by the human) |
| D-012 | Agent files: CLAUDE.md, GEMINI.md, and AGENTS.md, all generated by default | **Approved** 2026-10-26 | n/a | Human decision X7; `--agents` selects a subset |
| D-013 | Template overrides and a manifest | **Approved** 2026-10-26 | n/a | Human decision X8 |
| D-014 | Tool repository and module `github.com/vikashkumar21/sdd` | **Approved** 2026-10-26 | n/a | Human decision X9 |
| D-015 | `go` directive in go.mod | **Approved** 2026-10-29 | n/a | Go 1.27 chosen by human decision; aligns module with host Go 1.27.3 toolchain |
| D-016 | Template syntax: Go `text/template` with `{{ }}`, strict (an unknown field is an error) | Proposed | T-002 | Override templates must not contain a literal `{{` |
| D-017 | Manifest schema 1, managed-block markers, and proposal format | **Approved** 2026-11-02 | n/a | Option A: Confirm manifest schema 1, `<!-- sdd:begin contract templates=<v> -->`, and `<file>.sdd-new` proposal files with unified diff previews as permanent compatibility surfaces |
| D-018 | Ingestion and semantic synthesis architecture | **Approved** 2026-10-29 | n/a | Option A: Agent-assisted staging (.sdd/context/); offline, deterministic, zero secrets; agent extracts under Gate 1 |
| D-019 | Jira task integration method | **Approved** 2026-10-29 | n/a | Option A for v1 (file/text-based JSON/Markdown/text ingestion), Option B (REST API client) as follow-up plugin |
| D-020 | Document/PDF ingestion protocol | **Approved** 2026-10-29 | n/a | Option A: text/string input directly, local CLI extraction or staging for multimodal agents, preserves D-007 stdlib purity |
| D-021 | Windows compatibility scope and sequencing | **Approved** 2026-10-30 | n/a | Option A: Harden T-007 for cross-platform os.Root determinism (filepath.IsLocal, device name rejection, Windows cross-build verification); schedule T-018 in M3 for full Windows support |
| D-022 | Agent permission manifest generation targets and merge behaviour | **Approved** 2026-11-02 | n/a | Option A: Native multi-agent manifests (Claude Code, Cursor, Gemini/Antigravity) with non-destructive merge |
| D-023 | Versioning bump timing and target version | **Approved** 2026-11-02 | n/a | Option Other: Complete T-017 first to finish Milestone 4, then bump release version directly to v1.0.0 |
| D-024 | Agent Skills standard adoption (`agentskills.io`) | **Approved** 2026-11-03 | n/a | Option A: Adopt Linux Foundation/Anthropic `agentskills.io` standard (`skills/<name>/SKILL.md`, YAML frontmatter, stdlib parser, progressive disclosure) |
| D-025 | Cross-platform self-installation architecture and locations | **Approved** 2026-11-04 | n/a | Option A: User-level self-installing binary (~/.local/bin on Unix, %LOCALAPPDATA%\Programs on Windows) with automatic PATH setup, plus universal 1-line scripts (install.sh/install.ps1) |
| D-026 | Code review specification, rubric, and task artifact (`review.md`) | **Approved** 2026-11-05 | n/a | Option A: Standard 4th task artifact (features/T-xxx/review.md), canonical agentskills.io code-review skill (skills/code-review/SKILL.md), 3-tier risk grading (🔴 Blocker, 🟡 Warning, 🟢 Minor), and sdd check strict verification |
| D-027 | Work typology and specialized lifecycle artifacts (Features, Bugfixes, Hotfixes, Spikes) | **Approved** 2026-11-05 | n/a | Option A: Top-level directories (features/, bugfixes/, hotfixes/, spikes/), unified sequential IDs (T-xxx) with Type attribute, failing reproduction test prerequisite for bugs, release-tag branching and post-mortems for hotfixes, non-merging disposable code for spikes, and dedicated CLI subcommands |
| D-028 | Git worktree concurrency and workspace isolation | **Approved** 2026-11-05 | n/a | Option A: Physical workspace isolation via Git Worktrees in .sdd/worktrees/T-xxx-<slug>/, standardized branch naming (feature/, bugfix/, hotfix/, spike/), fail-safe cleanup with backup, and sdd status tracking |
| D-029 | Two-tier git governance and Task Coordinator orchestration | **Approved** 2026-11-05 | n/a | Option A: Worker agents permitted autonomous commits strictly within their isolated task worktree/branch; workers forbidden from touching main. Task Coordinator checks plan.md file overlaps, qualifies merges (0 review blockers, tests passing), simulates merge/rebase, and presents GATE 2 to human expecting "APPROVED MERGE T-xxx". Export canonical skills/task-coordinator/SKILL.md with ensemble review standards (Spec Auditor + AppSec Specialist) |
| D-030 | Unified `tasks/` directory structure and `sdd upgrade` migration | **Approved** 2026-11-10 | n/a | Option A: Unify typology directories under tasks/ (tasks/features/, tasks/bugfixes/, tasks/hotfixes/, tasks/spikes/); sdd upgrade automatically migrates root folders in existing projects and updates manifest |
| D-031 | Pre-GATE 1 Plan Review Subagent and 3-Subagent Parallel Review Triad | **Approved** 2026-11-10 | n/a | Option A: Add Plan Reviewer subagent in Phase A before GATE 1; spawn 3 parallel subagent reviewers (Spec Auditor, AppSec Specialist, Pattern Auditor) in Phase C.2 |
| D-032 | Human Feedback Rule F-001 (Resolve all review findings: Blockers, Warnings, and Minors) | **Approved** 2026-11-10 | n/a | Option A: Enact binding Rule F-001 in SKILLS.md §8 and contracts: worker agents must resolve all Blockers, Warnings, and Minors before GATE 2; any retained item must be explicitly justified |
| D-033 | Lifecycle YAML frontmatter metadata and `.ragignore` for RAG filtering | **Approved** 2026-11-10 | n/a | Option A: Standard YAML frontmatter (status: active/draft/completed/superseded/deprecated, task_id, superseded_by, last_reviewed) and .ragignore generation for deterministic vector/RAG indexing |
| D-034 | Native binary self-update architecture and verification | **Approved** 2026-11-10 | n/a | Option A: In-place self-update via sdd self-update with GitHub Releases API, SHA256 checksum verification, atomic swap, and rollback |
| D-035 | Task state persistence, event journaling, and IPC architecture (`sdd task state`) | **Approved** 2026-11-14 | n/a | Option A: Native stdlib state store in `.sdd/state/<TASK_ID>/`, atomic `state.json` snapshot via temp file & rename, append-only `events.jsonl` with 1MB buffered scanner, task ID regex validation, worktree cross-check, and `--json` output |
| D-036 | Role skill taxonomy, phase-to-role mapping (.sdd/roles.json), and two-tier storage architecture | **Approved** 2026-11-14 | n/a | Option A: Two-tier storage (.sdd/skills/ infrastructure baseline, skills/ project override), .sdd/roles.json phase mapping, agentskills.io compliance, and turnkey sdd prompt/export integration |
| D-037 | Execution and operations role skills taxonomy, conditional plan activation, and roles manifest extension | **Approved** 2026-11-15 | n/a | Option A: Author canonical implementer, qa, and devops role skills, add phase-b mapping in .sdd/roles.json, support conditional plan activation (plans naming QA/DevOps activate respective skills), extend sdd skill export and sdd prompt, and enforce strict execution boundaries |
| D-038 | Cross-project and service dependency register in TECH_STACK.md §8 and sdd check validation | **Approved** 2026-11-15 | n/a | Option A: Extend TECH_STACK.md template with §8.1 packages and §8.2 cross-project/service dependencies (Name, Repo/URL, Direction, Contract/Version, Owner, Decision, Status), sdd check mechanical validation (D-xxx ref, Direction enum, Status enum), bump templates.Version to 1.8.0, and adopt in this repo's §8 |
| D-039 | Role-based agent skill: codebase-analyst and discovery phase mapping | **Approved** 2026-11-15 | n/a | Option A: Canonical codebase-analyst role skill, phase-discovery mapping in .sdd/roles.json, turnkey sdd prompt discovery, 10-role export, and sdd check validation |
| D-040 | Universal CI workflows, automated PR packaging, and CI log ingestion | **Approved** 2026-11-19 | n/a | Option A: Adaptable CI workflow templates for GitHub Actions, GitLab CI, Bitbucket Pipelines, Azure DevOps, Google Cloud Build, and AWS CodeBuild with explicit compile/build steps and placeholder binary/docker publish stages; sdd ci init command; automated sdd task pr packaging engine parsing task documents across all 4 typologies; structured JSON PR bundle (--json); qualification check against review.md blockers |
| D-041 | Multi-agent coordinator contract and handover prompt template alignment | **Approved** 2026-11-16 | n/a | Option A: Codify Task Coordinator and multi-subagent dispatches in contract template Section 2 and 4, update handover prompt with coordinator mandate, bump template version to 2.0.0, and bump release version to 1.7.0 |
| D-042 | Prompt cache prefix pinning, compact handover, task token tracking, and brownfield README proposal | **Approved** 2026-11-18 | n/a | Option A: Static-first prompt prefix ordering, sdd prompt --compact flag, token telemetry in .sdd/state/<TASK_ID>/, and README.md.sdd-new proposal generation in sdd init |
| D-043 | Hard git commit gate architecture and pre-commit hook token protocol | **Approved** 2026-11-24 | n/a | Option A: Native sdd hook install/status/uninstall command provisioning branch-aware .git/hooks/pre-commit and pre-merge-commit with /dev/tty confirmation, SDD_HUMAN_APPROVED=1 token bypass for sdd task merge, Gate 1 discipline check (sdd hook check-gate1), and sdd check --strict validation |
| D-044 | Stateless reviewer context isolation and mechanical audit runner | **Approved** 2026-11-21 | n/a | Option A: Native tabula-rasa context staging for all 4 reviewers (.sdd/review/<TASK_ID>/) by default in sdd prompt plan-review and review, and sdd task audit executing validation commands mechanically for outside verification |
| D-045 | Adversarial discovery ensemble protocol and challenger role | **Approved** 2026-11-21 | n/a | Option A: Canonical discovery-challenger role in .sdd/roles.json, stateless review bundle in .sdd/review/<TASK_ID>/discovery/, sdd prompt discovery --ensemble, 7 blind-spot vectors, and deterministic reconciliation protocol |
| D-046 | Domain flow scaffolding and Mermaid diagram standards | **Approved** 2026-11-22 | n/a | Option A: docs/architecture/ and docs/business_flows/ generation with automated Mermaid topology, ER, and sequence diagrams |
| D-047 | Default task token telemetry, record-tokens command, and template integration | **Approved** 2026-11-21 | n/a | Option A: Default token metrics sections in all task templates (features, bugfixes, hotfixes, spikes), contract enforcement for record-tokens before Gate 2, top-level sdd record-tokens command alias, PR body token section, and templates.Version bumped to 2.2.0 |
| D-048 | Forensic brownfield discovery hardening, coverage ledger, and multi-language review templates | **Approved** 2026-11-23 | n/a | Option A: Add M13 and Task T-056 delivering Coverage Ledger standard with sdd check verification, language-pack-aware review.md scaffolding (Java, TypeScript, Python, Go), unanchored inventory-first challenger protocol, review bundle enrichment (include validation.md in plan review; copy staged context into discovery bundle), and generalized codebase-analyst and discovery-challenger vectors |
| D-049 | Cognitive bias immunity: unanchored traceability ledger, ephemeral reviewer spawning, and heterogeneous model routing | **Approved** 2026-11-24 | n/a | Option A: Author Unanchored Requirements Traceability Ledger in skills/code-review/ and internal/audit/ (Step 1 omission scan before opening diff.patch; negative path execution proof), enforce Ephemeral Tabula-Rasa Reviewer Lifecycle (forbid subagent reuse across remediation loops; re-stage fresh candidate diffs with zero developer transcripts), and extend .sdd/roles.json with heterogeneous model routing (model_tier, reasoning_effort, recommended_family) |
| D-050 | Token consumption mitigation, context hygiene, and provider-aligned caching architecture | **Approved** 2026-11-25 | T-060 | Option A: Subagent model routing & tier enforcement in skills and contracts, lens-scoped review bundles, provider-aligned prompt prefix caching, living document progressive disclosure, and native transcript telemetry ingestion |
| D-051 | Transcript source and trust boundary for native token ingestion | **Approved** 2026-11-26 | T-064 | Option B: `sdd record-tokens` accepts an explicit `--transcript <file>` or a strictly validated `--conversation <id>` resolved under a documented, overridable root through `os.OpenRoot`; regular files only; no directory listing, globbing, or scanning |
| D-052 | Task attribution and idempotent ingestion | **Approved** 2026-11-26 | T-064 | Option A: `--from-step/--to-step` window (first ingestion of a source requires `--from-step`) plus a per-task, per-source ingested-step cursor in `state.json`, updated atomically with the token totals; replays add nothing |
| D-053 | Counted transcript records and subagent attribution | **Approved** 2026-11-26 | T-064 | Option A: count only `MODEL`/`PLANNER_RESPONSE` records; subagents are ingested one run each via their own `--conversation` plus a `--role` label; no automatic discovery of subagent IDs |

## 7. Verified facts log (re-verify at the task shown; do not treat as permanent)

| Date | Fact | Source | Re-verify at |
|---|---|---|---|
| 2026-11-10 | Go 1.22.2 linux/amd64 builds the module; `go vet`, `gofmt -s`, all tests, and `go test -race` pass | Run in the build sandbox (see features/T-001-sdd-v1/validation.md) | M18 |
| 2026-11-10 | Interactive prompts, terminal detection, and confirmation work under a real pseudo-terminal (script(1)) | Run in the build sandbox | M18 |
| 2026-11-10 | Static binaries for darwin/arm64, darwin/amd64, linux/amd64, linux/arm64, windows/amd64, windows/arm64 cross-compile with `CGO_ENABLED=0`; only linux/amd64 and darwin/arm64 executed | Run in the build sandbox and make dist | M18 |
| 2026-11-10 | golangci-lint v2 was NOT available in the build sandbox: `.golangci.yml` is unverified | Absence of the tool | M18 |
| 2026-10-26 | GitHub Spec Kit and OpenSpec exist and are widely used (reported: about 115k and 55.9k stars, June 2026). Source: a secondary blog; not independently verified, and their approval model has not been compared with this contract | Secondary web source | H2 review |
| 2026-11-10 | Go 1.27.3 darwin/arm64 host toolchain verified; matches latest stable Go release on go.dev/dl | Verified on host and go.dev (T-005) | M18 |
| 2026-11-10 | golangci-lint v2.15.0 on darwin/arm64 clean after codebase lint fixes | Run on host machine (T-005 review) | M18 |
| 2026-10-29 | Hypothesis H2 validated: neither Spec Kit nor OpenSpec provides exact gate phrases, human-only commits, or decision registers | Research in T-005 review.md | H2 closed |
| 2026-11-10 | Go 1.27 os.Root on Windows rejects reserved device names (NUL, COM1..9, LPT1..9) via filepathlite.IsLocal and confines operations using native NT handles | Go stdlib src/os/root_windows.go inspection | M18 |
| 2026-11-10 | Monorepo detection up to depth 4, cache directory pruning (.turbo, .pnpm-store, etc.), and deterministic multi-language command composition verified | Run in internal/detect tests (T-010) | M18 |
| 2026-11-10 | Verified-facts expiry, prerequisite dependency drift, and feature status drift checkers active | Run in internal/check tests (T-011) | M18 |
| 2026-11-10 | Safe interactive repair engine (sdd check --fix) with unified diff preview, selective confirmation, and atomic backups verified | Run in internal/repair and cli tests (T-012) | M18 |
| 2026-11-10 | Finding suppressions, waiver register (.sdd/suppressions.json), interactive waivers, and stale waiver pruning verified | Run in internal/suppress, check, and cli tests (T-019) | M18 |
| 2026-11-10 | Agent permission manifest generation for Claude Code, Cursor, and Gemini/Antigravity with non-destructive merge verified | Run in internal/permissions and cli tests (T-013) | M18 |
| 2026-11-10 | Windows platform compatibility: isDriveRoot rejects drive/UNC roots, fsutil rejects colons/device names, check is CRLF-invariant, Makefile builds .exe | Run in tests and make dist (T-018) | M18 |
| 2026-11-10 | Linux Foundation / Anthropic agentskills.io standard YAML frontmatter parser, validation regex, progressive disclosure prompt catalog, and sdd-protocol export verified | Run in internal/skill, internal/check, and cli tests (M5) | M18 |
| 2026-11-10 | Cross-platform binary self-installation (sdd install), interactive double-click terminal setup, and universal 1-line web installer scripts (install.sh/install.ps1) with SHA256 checksum verification verified | Run in internal/install, cli, and script tests (M6) | M18 |
| 2026-11-10 | Code review specification (review.md, 3-tier risk grading, zero unresolved blockers check) and sdd status roadmap/gate aggregator verified | Run in internal/status, internal/check, and cli tests (M7) | M18 |
| 2026-11-10 | Two-tier agent hierarchy, Phase C.2 independent subagent audit, 3-loop circuit breaker, canonical skills/task-coordinator/SKILL.md, sdd prompt review, and template version 1.3.0 verified | Run in internal/skill, internal/cli, internal/check tests (T-032) | M18 |
| 2026-11-10 | Ensemble code review standards (Spec Auditor, AppSec Specialist, Pattern & Quality Auditor), sdd prompt review --lens (spec/security/pattern/all), and Review Triad templates verified | Run in internal/skill, internal/cli, internal/check tests (T-033) | M18 |
| 2026-11-10 | Unified tasks/ directory hierarchy (tasks/features/, tasks/bugfixes/, tasks/hotfixes/, tasks/spikes/), sdd upgrade automated legacy folder migration, manifest path mapping, and template version 1.4.0 verified | Run in internal/upgrade, internal/feature, internal/cli, internal/check tests (T-034) | M18 |
| 2026-11-10 | Pre-GATE 1 plan review protocol (sdd prompt plan-review, --json export), 3-subagent parallel review triad (sdd prompt review --lens), batch remediation protocol, and template version 1.5.0 verified | Run in internal/cli, internal/check, and templates tests (T-035) | M18 |
| 2026-11-10 | Binding Human Feedback Rule F-001 (all review findings resolved before GATE 2), mechanical sdd check verification of Blockers/Warnings/Minors, and template version 1.6.0 verified | Run in internal/check, internal/cli, and templates tests (T-036) | M18 |
| 2026-11-10 | Document lifecycle YAML frontmatter metadata (status, task_id, last_reviewed, superseded_by), .ragignore generation (sdd init/upgrade), mechanical validation (ragignore-missing, lifecycle-status, lifecycle-date, lifecycle-superseded), and template version 1.7.0 verified | Run in internal/doc, internal/scaffold, internal/upgrade, internal/check, and templates tests (T-037) | M18 |
| 2026-11-10 | Native binary self-update (sdd self-update), GitHub Releases API, SHA256 integrity verification, symlink-aware atomic binary replacement, and 100% offline mock tests verified | Run in internal/update, internal/cli tests (T-038) | M18 |
| 2026-11-14 | Deterministic task state store (.sdd/state/<TASK_ID>/), atomic state.json snapshot via temp file & rename, append-only events.jsonl with 1MB buffered scanner, task ID regex validation, worktree cross-check, and sdd task state CLI subcommands verified | Run in internal/state, internal/cli tests (T-039) | M18 |
| 2026-11-14 | Role-based governance skills (coordinator, architect, plan-reviewer, spec-auditor, appsec-specialist, pattern-auditor), .sdd/roles.json phase mapping, two-tier resolution, sdd check validation, and prompt/export integration verified | Run in internal/role, internal/check, internal/cli tests (T-040) | M18 |
| 2026-11-15 | Canonical execution and operations role skills (implementer, qa, devops), conditional plan activation, sdd prompt implement, and 9-role export verified | Run in internal/role, internal/templates, internal/cli, internal/check tests (T-041) | M18 |
| 2026-11-15 | Partitioned dependency register (§8.1 packages, §8.2 cross-project/service dependencies), mechanical sdd check validation (techstack-dep-decision, techstack-dep-direction, techstack-dep-status), and template version 1.8.0 verified | Run in internal/templates, internal/check, internal/scaffold, internal/upgrade tests (T-042) | M18 |
| 2026-11-15 | Canonical codebase-analyst role skill, phase-discovery mapping in .sdd/roles.json, 10-role export, and sdd check mechanical validation verified | Run in internal/role, internal/templates, internal/cli, internal/check tests (T-043) | M18 |
| 2026-11-15 | Canonical protocol skills (sdd-protocol, code-review, coordinator) synchronized with tasks/ typology, Review Triad, Rule F-001, and role aliasing verified | Run in internal/skill, internal/role, internal/templates, internal/cli tests (T-044) | M18 |
| 2026-11-15 | Turnkey sdd prompt discovery CLI command, codebase-analyst role enrichment, 4-pillar progressive extraction checklist, brownfield living document synthesis, and DiscoveryPromptContext JSON verified | Run in internal/cli tests (T-045) | M18 |
| 2026-11-15 | Release v1.6.0 cross-platform static binaries (darwin, linux, windows), template version 1.9.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |
| 2026-11-16 | Multi-agent coordinator contract template, handover prompt briefing, template version 2.0.0, sdd upgrade in-place contract refresh, and CLI version 1.7.0 verified | Run in internal/templates, internal/cli, internal/upgrade tests (T-048) | M18 |
| 2026-11-18 | Prompt cache prefix pinning, sdd prompt --compact, task token tracking (.sdd/state/<TASK_ID>/), brownfield README.md.sdd-new proposal, and template version 2.0.0 verified | Run in internal/cli, internal/state, internal/status, and internal/scaffold tests (T-049) | M18 |
| 2026-11-19 | Universal CI workflow generation (GitHub, GitLab, Bitbucket, Azure DevOps, GCP, AWS) with compile/build step and publish placeholders, sdd task pr packaging engine across 4 typologies, Review Triad blocker qualification, and JSON PR bundles verified | Run in internal/ci, internal/taskpr, and internal/cli tests (T-046) | M18 |
| 2026-11-19 | CI failure log ingestion (sdd ingest --ci-log), ANSI stripping, secret sanitization (AWS, GitHub tokens, Bearer, private keys), bugfix reproduction seeding (sdd bugfix new --from-ci), and sdd prompt repair with configurable loop ceiling (--max-loops) and circuit breaker halt verified | Run in internal/cilog, internal/cli, internal/feature tests (T-047) | M18 |
| 2026-11-20 | Release v1.8.0 cross-platform static binaries (darwin, linux, windows), template version 2.1.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |
| 2026-11-21 | Path hygiene validator (rule path-hygiene / F-002), linear-time RE2 home directory scanner, deconflict header matching fix, and zero personal paths across tracked docs verified | Run in internal/check, internal/deconflict, and sdd check --strict (T-050) | M18 |
| 2026-11-21 | Stateless review context isolation (.sdd/review/<TASK_ID>/), default tabula-rasa bundles for 4 reviewer roles, outside validation runner (sdd task audit), command safety whitelist, and dangerous flag rejection verified | Run in internal/audit, internal/cli tests, and sdd task audit T-052 (T-052) | M18 |
| 2026-11-21 | Adversarial discovery ensemble protocol (sdd prompt discovery --ensemble), discovery-challenger canonical role skill, 7 blind-spot vectors, stateless review bundle (.sdd/review/<TASK_ID>/discovery/), and write-path os.Root confinement verified | Run in internal/audit, internal/cli, internal/upgrade tests, and sdd task audit T-053 (T-053) | M18 |
| 2026-11-21 | Default task token telemetry across all 4 typologies in starter templates, agent contract mandate for record-tokens before Gate 2, top-level sdd record-tokens command alias, PR body token section, review frontmatter immunity, and template version 2.2.0 verified | Run in internal/templates, internal/cli, internal/taskpr, internal/check, and internal/upgrade tests (T-055) | M18 |
| 2026-11-22 | Automated domain flow & architecture scaffolding (sdd doc init, sdd doc flow), deterministic Mermaid syntax validator (mermaid-syntax), docs/ directory check traversal, and template version 2.3.0 verified | Run in internal/docflow, internal/markdown, internal/cli, internal/check, and internal/upgrade tests (T-054) | M18 |
| 2026-11-24 | Forensic brownfield coverage ledger validation, unanchored challenger protocol, plan/discovery bundle enrichment (validation.md in spec.md, .sdd/context/ staging), language-pack-aware review standards (Go, Java, Python, TypeScript, generic), citation hygiene guard, and template version 2.4.0 verified | Run in internal/audit, internal/check, internal/feature, internal/cli, internal/scaffold, internal/templates, internal/upgrade tests (T-056) | M18 |
| 2026-11-24 | Hard Git commit gate and pre-commit hook enforcement (sdd hook install/status/uninstall), pre-commit & pre-merge-commit branch gating (/dev/tty, SDD_HUMAN_APPROVED=1 token), worktree hooks dir resolution, Gate 1 discipline check (sdd hook check-gate1), non-destructive chaining, and coordinator merge token injection verified | Run in internal/hook, internal/cli, internal/coordinator tests (T-051) | M18 |
| 2026-11-24 | Release v1.9.0 cross-platform static binaries (darwin, linux, windows), template version 2.4.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |
| 2026-11-24 | Unanchored Requirements Traceability Ledger validation (traceability-ledger), bundle extraction (ledger.md), Step 1 omission scan before diff.patch, negative test verification, and template version 2.5.0 verified | Run in internal/audit, internal/check, internal/cli, internal/templates tests (T-057) | M18 |
| 2026-11-24 | Ephemeral Tabula-Rasa Reviewer Lifecycle, Zero-Negotiation Loop Isolation, loop-aware review bundle staging (findings_to_verify.md), sdd prompt review --loop, mechanical remediation-hygiene check, and template version 2.6.0 verified | Run in internal/audit, internal/check, internal/cli, internal/skill, internal/templates tests (T-058) | M18 |
| 2026-11-24 | Heterogeneous role model routing (.sdd/roles.json), abstract capability tiers (frontier, advanced, standard, fast), reasoning effort calibration, sdd prompt model routing sections, JSON context export, and template version 2.7.0 verified | Run in internal/role, internal/check, internal/cli, internal/upgrade, internal/templates tests (T-059) | M18 |
| 2026-11-24 | Release v1.10.0 cross-platform static binaries (darwin, linux, windows), template version 2.7.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |
| 2026-11-25 | Subagent model tier routing (Model: "flash" for standard tier roles spec-auditor, pattern-auditor, qa, devops; Model: "inherit"/"pro" for frontier/advanced roles), tier enforcement in coordinator skill & contracts, invoke_subagent dispatch snippets in sdd prompt, mechanical coordinator-tier-dispatch check, and template version 2.8.0 verified | Run in internal/check, internal/cli, internal/templates, and internal/upgrade tests (T-060) | M18 |
| 2026-11-25 | Lens-scoped review bundles (.sdd/review/<TASK_ID>/<lens>/), deterministic diff filtering engine (FilterGitDiffByLens), remediation finding filtering (FilterFindingsForLens), manifest diff telemetry, 30–70% context token savings, and template version 2.9.0 verified | Run in internal/audit, internal/cli, internal/templates, and internal/upgrade tests (T-061) | M18 |
| 2026-11-25 | Provider-aligned prompt prefix caching (>=1,024 tokens / >=4,096 bytes invariant static prefixes across Anthropic, OpenAI, Gemini), dynamic suffix pinning, cross-task & multi-loop byte-stability, and template version 2.10.0 verified (noting Claude 3.5 Haiku 2,048-token floor) | Run in internal/cli and internal/templates tests (T-062) | M18 |
| 2026-11-25 | Living document progressive disclosure, sdd passport (--json, --dir), sdd status --compact, contract Rule 1 micro-index protocol, mechanical passport-consistency check, <=500 token ceiling, and template version 2.11.0 verified | Run in internal/passport, internal/cli, internal/check, and internal/templates tests (T-063) | M18 |
| 2026-11-26 | Antigravity compact transcript (`<id>/.system_generated/logs/transcript.jsonl`) stores JSONL steps with `step_index`, `source`, `type`, `input_tokens`, `cache_read_tokens`, `output_tokens` on `MODEL`/`PLANNER_RESPONSE` and `SYSTEM`/`CHECKPOINT` records; bounded ingestion and cursor idempotency verified (Antigravity format only) | Observed on maintainer Mac transcript and verified in `internal/transcript`, `internal/state`, `internal/cli` tests (T-064) | M18 |
| 2026-11-26 | Release v1.11.0 cross-platform static binaries (darwin, linux, windows), template version 2.11.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |
| 2026-11-26 | Contract git-write alignment (`GATE 2` & `Rule 2` aligned with `Rule 13`), `MISSION.md` §4 scope alignment, and template version `2.12.0` verified | Run in `internal/templates`, `internal/check`, and `internal/cli` tests (T-065) | M18 |
| 2026-11-27 | Release v1.11.1 cross-platform static binaries (darwin, linux, windows), template version 2.12.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |
| 2026-12-03 | Stack-aware agent contract profiles (`go`, `gradle`, `maven`, `npm`, `other`), `detect.Result.SuggestedStack`, `sdd init --stack`, `contract-stack-mismatch` check, and template version `2.13.0` verified | Run in `internal/templates`, `internal/detect`, `internal/scaffold`, `internal/upgrade`, `internal/cli`, and `internal/check` tests (T-066) | M18 |
| 2026-12-03 | Machine-readable `sdd-audit` fenced blocks, confined `.sdd/audit.json` whitelist + stack defaults, 4-state `CommandAudit` (`passed`, `failed`, `not-executable`, `skipped`), and template version `2.14.0` verified | Run in `internal/audit`, `internal/cli`, and `internal/templates` tests (T-067) | M18 |
| 2026-12-04 | Spike-first `sdd task new` / `sdd prompt discovery` (`--type discovery` alias), `## Experiments` table validation, lighter `ACCEPTED T-xxx` spike closure, `sdd status` evidence coverage, and template version `2.15.0` verified | Run in `internal/feature`, `internal/cli`, `internal/check`, `internal/status`, and `internal/templates` tests (T-068) | M18 |
| 2026-12-06 | Allowed values in `sdd check` enum errors (`roadmap.AllowedStatuses`) and idempotent `sdd check --fix` missing `ROADMAP.md` row stub repair (`planRoadmapRowRepairs`) verified | Run in `internal/roadmap`, `internal/check`, and `internal/repair` tests (T-069) | M18 |
| 2026-12-06 | Release v1.12.0 cross-platform static binaries (darwin, linux, windows), template version 2.15.0, and SHA256SUMS verified | Build, tests, and make dist | M18 |

## 8. Dependency register

### 8.1 Package and library dependencies

| Dependency | Purpose | Status |
|---|---|---|
| (none) | Standard library only (D-007) | Approved |

### 8.2 Cross-project and service dependencies

| Name | Repo / URL | Direction | Contract / Version | Owner | Decision | Status |
|---|---|---|---|---|---|---|
| sdd-agent | https://github.com/vikashkumar21/sdd-agent | Outbound | Task State JSON IPC v1 | Vikash | D-035 | Approved |

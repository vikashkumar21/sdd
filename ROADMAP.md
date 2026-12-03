# ROADMAP — sdd

> **ALWAYS BE DETERMINISTIC. Human approval resolves every decision.**

Status: living document · Last updated: 2026-10-26

## 1. How this file works

- **Task IDs** are `T-xxx`. Each task (except `T-000`) gets a folder `features/T-xxx-<slug>/` with `requirements.md`, `plan.md`, and `validation.md`, created from `features/_templates/` when the task starts (`sdd feature new T-xxx <slug>`).
- **Statuses:** `Not started` → `Specifying` → `Awaiting plan approval` → `Implementing` → `Awaiting review` → `Done`. Also `Blocked (<reason>)`.
- **Gates:** the human replies `APPROVED T-xxx` (GATE 1, before any code) and `COMMITTED T-xxx` (GATE 2, after reviewing and committing). See the agent contract.
- **One task at a time.** Work discovered along the way goes to the Parking lot, not into the current task.
- **Decisions** listed per task (D-xxx) must be Approved in the Decision register at that task's GATE 1.
- Task cells must not contain a literal pipe character.

## 2. Estimates and capacity

| Size | Meaning | Rough effort |
|---|---|---|
| S | one focused sitting | about 3 h |
| M | two to three sittings | about 5 h |
| L | four or more sittings | about 9 h |

**Capacity:** 12 hours per week (the maintainer's stated capacity). Re-baseline estimates after the first few tasks using actual hours.

## 3. Milestones

| Milestone | Goal | Tasks | Est. hours | Exit criteria |
|---|---|---|---|---|
| M0 | Project initialisation | T-000 | n/a | Scaffolding reviewed and committed |
| M1 | sdd v1 | T-001 | 9 | init, check, feature new, prompt, and version implemented, tested, and dogfooded |
| M2 | Verification and v1.1 | T-002 – T-005 | 16 | Verified on a real Mac with Go 1.27; upgrade and adopt commands; review completed |
| M3 | Modernisation and Adaptive Architecture | T-006 – T-013, T-018, T-019 | 36 | Linter clean, os.Root confinement, robust parsing, JSON output, repair, drift detection, Windows support, suppressions |
| M4 | Context and Task Ingestion | T-014 – T-017 | 12 | Ingest raw text strings, files, PDFs, and Jira issues into staged context |
| M5 | Open Agent Skills Standards | T-020 – T-023 | 11 | agentskills.io parser, validator, skill new, skill list, prompt progressive disclosure, and sdd-protocol export |
| M6 | Universal Distribution and Ergonomics | T-024 – T-025 | 8 | Cross-platform self-installation, double-click setup, install command, and 1-line curl/powershell scripts |
| M7 | Agent Code Review Standards and Ergonomics | T-026 – T-027 | 10 | review.md 4th task doc, official code-review skill, sdd check verification, and sdd status |
| M8 | Autonomous Multi-Agent Git Workflows and Work Typology | T-028 – T-033 | 18 | Work typology templates, git worktree isolation, static plan deconfliction, task coordinator merge engine, and ensemble review standards |
| M9 | Multi-Agent Workspace Ergonomics and Review Ensemble | T-034 – T-038 | 15 | Unified tasks folder hierarchy, plan review, rule F-001, document lifecycle frontmatter, and native self-update |
| M10 | Autonomous Multi-Agent Architecture, Roles, and State Persistence | T-039 – T-042 | 17 | Task state persistence, event journaling, role-based agentskills.io skills, and cross-project dependency register |
| M11 | Codebase Discovery & Remote CI/PR Orchestration | T-043 – T-049 | 26 | codebase-analyst role skill, sdd prompt discovery, multi-agent coordinator contract alignment, prompt cache boundary optimization, multi-platform CI workflows, sdd task pr packaging, and CI log ingestion |
| M12 | Adversarial Discovery, Hard Git Gating & Stateless Review Isolation | T-050 – T-055 | 25 | Path hygiene check, sdd hook install hard git gate, stateless review isolation harness, adversarial discovery challenger, visual domain flow diagrams, and default token telemetry |
| M13 | Forensic Brownfield Hardening, Coverage Auditing & Multi-Language Rubrics | T-056 | 6 | Coverage ledger standard, mechanical verification in sdd check, language-pack review templates, unanchored challenger inventorying, and enriched review bundles |
| M14 | Cognitive Bias Immunity, Unanchored Auditing & Heterogeneous Model Routing | T-057 – T-059 | 15 | Unanchored traceability ledger, ephemeral reviewer lifecycle, zero-negotiation loop isolation, heterogeneous role model routing in .sdd/roles.json |
| M15 | Token Optimization, Context Hygiene & Provider Caching | T-060 – T-064 | 22 | Subagent model tier routing, lens-scoped review bundles, provider-aligned prefix caching, living doc micro-index, native transcript ingestion |
| M16 | Documentation & Contract Hygiene | T-065 | 2 | Align MISSION.md scope and agent contract git-write rules across template and root contracts |
| M17 | Non-Go Stack & Discovery Hardening (P0) | T-066 – T-068 | 15 | Stack-aware agent contracts, machine-readable configurable task audit, and spike-first discovery closure |
| M18 | Ergonomics, Facts SSOT & Solo Mode (P1) | T-069 – T-073 | 25 | Allowed-value check messages & --fix, non-destructive upgrade, verified facts store, solo process mode & Claude Code transcripts, and machine-checkable coverage ledger |
| M19 | Migration Pipeline & Onboarding Polish (P2) | T-074 – T-076 | 15 | Decision-aware deconflict scheduling, init onboarding (hooks/permissions/gitignore), and build log ingestion into Parking lot |

## 4. Tasks

### M0 — Project initialisation

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-000 | Scaffolding: agent contracts, living docs, feature templates (generated by `sdd init`) | S | none | Files reviewed by the human; `COMMITTED T-000` | D-001, D-002, D-003 | Done |

### M1 — sdd v1

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-001 | sdd v1: init, check, feature new, prompt, version | L | T-000 | All v1 commands implemented with tests, language packs for Go, Java, Python, TypeScript, and this repository's own kit generated and checked by sdd itself | D-006, D-007, D-008, D-009, D-010, D-011, D-012, D-013, D-014 | Done |

### M2 — Verification and v1.1

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-002 | Verify on the maintainer's Mac: Go 1.27, golangci-lint v2, macOS binary; fix findings (P-01) | S | T-001 | `make check` passes locally; the macOS binary runs; D-015 decided; results recorded in validation.md | D-004, D-015 | Done |
| T-003 | sdd upgrade: refresh generated files from newer templates without overwriting human edits | M | T-002 | Uses the manifest hashes: untouched files are replaced, edited files get a side-by-side proposal; never overwrites | D-017 | Done |
| T-004 | sdd adopt: write a manifest for kits created before sdd (P-06, for example dbguard) | S | T-002 | A hand-made kit gains a manifest and passes `sdd check` without modification | D-017 | Done |
| T-005 | Independent review, adaptive-design proposals, and improvement plan (docs only until approved) | M | T-001 | A written review answering the six review questions with evidence; a prioritised, gated improvement plan; proposals for self-checking, self-healing, self-analysis, and adaptation to change | D-015 | Done |

### M3 — Modernisation and Adaptive Architecture

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-006 | P-02: Test suite and coverage for fsutil and cmd/sdd | S | T-002 | Coverage above 85 percent for fsutil and cmd/sdd; fsync and permissions tested | none | Done |
| T-007 | P-03: Filesystem confinement via os.Root | M | T-002 | os.OpenRoot used for path-confined file operations in scaffold and fsutil | D-015, D-021 | Done |
| T-008 | P-04: Robust markdown parser in check | M | T-002 | Deterministic state machine handling nested fences, escaped pipes, and indented tables | none | Done |
| T-009 | P-05: Machine-readable JSON output for sdd check | S | T-002 | sdd check --json outputs structured findings | none | Done |
| T-010 | P-07: Monorepo and polyglot detection enhancement | M | T-002 | Manifest scan depth 4, multi-language command suggestions | none | Done |
| T-011 | P-08: Verified-facts expiry and roadmap drift checker | S | T-002 | Check warns on past-due re-verify milestones | none | Done |
| T-012 | P-09: Safe interactive repair command (sdd check --fix) | M | T-008 | Diff preview, human confirmation, backup before fix | none | Done |
| T-013 | P-10: Agent permission manifest generation | M | T-002 | Optional generation of agent configuration denying git writes | D-022 | Done |
| T-018 | Full Windows platform compatibility (paths, CRLF, unsafe drive roots, .exe in dist) | M | T-007 | Native Windows support, cross-compilation in dist, CRLF normalisation | D-021 | Done |
| T-019 | Finding suppressions and baseline waiver register | S | T-012 | Suppress findings in sdd check, surface in --fix with repair prompt | none | Done |

### M4 — Context and Task Ingestion

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-014 | Context staging pipeline and sdd ingest command | M | T-002 | sdd init and sdd ingest accept files, stdin, and raw text strings | D-018 | Done |
| T-015 | Jira issue ingestion (JSON, Markdown, and text) | S | T-014 | Import Jira issue summary and acceptance criteria into task templates | D-019 | Done |
| T-016 | Handover prompt enrichment for staged context | S | T-014 | sdd prompt includes context digest to guide agent spec extraction | D-018 | Done |
| T-017 | Document and PDF ingestion protocol | M | T-014 | Multimodal agent staging and text extraction for PDF documents | D-020 | Done |

### M5 — Open Agent Skills Standards (agentskills.io)

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-020 | agentskills.io parser, validator, and sdd check integration | M | T-001 | Pure Go YAML frontmatter parser and check rules for skills | D-024 | Done |
| T-021 | sdd skill new command with file and text ingestion | M | T-020 | Scaffold or import skills from scratch, files, or raw text | D-024 | Done |
| T-022 | sdd skill list and progressive disclosure handover prompt | S | T-021 | Skill catalog discovery and handover prompt enrichment | D-024 | Done |
| T-023 | SDD protocol export as native agent skill | S | T-021 | Export SDD contract as native skill for Antigravity & Claude | D-024 | Done |

### M6 — Universal Distribution and Ergonomics

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-024 | Cross-platform binary self-installation (sdd install and double-click setup) | M | T-001 | sdd install command, non-PATH double-click detector, user-level PATH setup | D-025 | Done |
| T-025 | Universal one-line installer scripts (install.sh and install.ps1) | S | T-024 | Multi-platform curl/sh and irm/iex automated installer scripts | D-025 | Done |

### M7 — Agent Code Review Standards and Ergonomics

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-026 | Official code-review skill and task review template (review.md) | M | T-025 | 4th task artifact review.md, canonical agentskills.io code-review skill, and sdd check rules | D-026 | Done |
| T-027 | sdd status: summarise roadmap, task progress, and gate status | S | T-026 | Fast CLI summary of active tasks, roadmap milestones, and pending gates | none | Done |

### M8 — Autonomous Multi-Agent Git Workflows and Work Typology

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-028 | Work typology foundations: bugfixes, hotfixes, spikes, and task templates | M | T-027 | bugfixes/, hotfixes/, spikes/ directories, specialized lifecycle templates (failing reproduction test for bugs, post-mortem for hotfixes, non-merging spike prototypes), 64KB context budget guard in sdd check, template version bump, and CLI commands | D-027 | Done |
| T-029 | Git worktree isolation and concurrent workspace provisioning (sdd task start and clean) | M | T-028 | .sdd/worktrees/ isolation, standardized branch naming, fail-safe cleanup with backup, and sdd status tracking | D-028 | Done |
| T-030 | Static task deconfliction and plan overlap analyzer | S | T-029 | Automated plan file targets analysis, collision detection, and concurrency scheduling | D-028, D-029 | Done |
| T-031 | Task Coordinator pre-merge qualification, simulation, and sdd task merge | M | T-030 | Pre-merge validation (0 blockers, tests pass), blast-radius regression sweep, determinism flake guard, dry-run simulation, rebase helper, and GATE 2 presentation (APPROVED MERGE T-xxx) | D-029 | Done |
| T-032 | Autonomous multi-agent hierarchy and Task Coordinator skill | M | T-031 | Two-level hierarchy specification, agent contract updates, and canonical skills/task-coordinator/SKILL.md | D-029 | Done |
| T-033 | Ensemble code review standards and AppSec Specialist rubric | M | T-032 | Multi-lens review standard in skills/code-review/SKILL.md (Spec Auditor, AppSec Specialist, Pattern Auditor) and end-to-end integration | D-026, D-029 | Done |

### M9 — Multi-Agent Workspace Ergonomics and Review Ensemble

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-034 | Unified tasks/ directory hierarchy and sdd upgrade auto-migration | M | T-033 | Reorganize typology folders under tasks/, sdd upgrade auto-migration, update CLI and sdd check | D-030 | Done |
| T-035 | Pre-GATE 1 Plan Review Subagent and 3-Subagent Parallel Review Triad | M | T-034 | Phase A plan review subagent, 3 parallel review lenses in Phase C.2, contract and CLI updates | D-031 | Done |
| T-036 | Binding Human Feedback Rule F-001 (Resolve all review findings) | S | T-035 | Binding rule F-001 in SKILLS.md §8, contract enforcement, and sdd check rules | D-032 | Done |
| T-037 | Document lifecycle YAML frontmatter metadata and .ragignore generation | M | T-034 | YAML frontmatter (status, task_id, superseded_by) and .ragignore for deterministic RAG filtering | D-033 | Done |
| T-038 | Native sdd self-update CLI binary updater | S | T-034 | In-place self-update command fetching and replacing latest release binary from GitHub | D-034 | Done |

### M10 — Autonomous Multi-Agent Architecture, Roles, and State Persistence

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-039 | Deterministic task state persistence and event journaling (sdd task state) | M | T-034 | Subcommands under sdd task state (show, save, append-event, purge) with POSIX atomic writes, append-only JSONL events, worktree cross-check, and sdd task clean integration | D-035 | Done |
| T-040 | Role-based agent skills: core governance, planning, and review triad | M | T-033, T-035, T-039 | Canonical governance skills (coordinator, architect, plan-reviewer, spec-auditor, appsec-specialist, pattern-auditor), .sdd/roles.json phase mapping, sdd check validation, and turnkey CLI prompt integration | D-036 | Done |
| T-041 | Role-based agent skills: implementer, QA, and DevOps operations | M | T-040 | Execution and operational skills (implementer, qa, devops), conditional plan activation, and roles manifest extension | D-037 | Done |
| T-042 | Cross-project and service dependency register in TECH_STACK.md §8 | S | T-039 | Extended TECH_STACK.md template, §8 cross-project dependency table, and sdd check validation | D-038 | Done |

### M11 — Codebase Discovery & Remote CI/PR Orchestration

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-043 | Role-based agent skills: codebase-analyst and discovery phase mapping | M | T-040, T-041 | Canonical codebase-analyst skill, phase-discovery in .sdd/roles.json, 10-role export, and sdd check validation | D-039 | Done |
| T-044 | Canonical protocol skills synchronization and taxonomy alignment | S | T-043 | Synchronize sdd-protocol, code-review, and coordinator skills with tasks/ typology, Review Triad, Rule F-001, and role aliases | none | Done |
| T-045 | Turnkey sdd prompt discovery and brownfield synthesis protocol | S | T-044 | sdd prompt discovery command, progressive extraction guide, and brownfield synthesis into living docs | D-039 | Done |
| T-046 | Universal CI workflows and automated PR packaging (sdd task pr) | M | T-042 | Adaptable CI workflow templates (GitHub, GitLab, Bitbucket, Azure DevOps, GCP, AWS), sdd task pr packaging command | D-040 | Done |
| T-047 | Remote CI failure ingestion and diagnostic auto-repair loop | S | T-046 | sdd ingest --ci-log with ANSI stripping, secret sanitization, and bugfix reproduction seeding | D-040 | Done |
| T-048 | Multi-agent coordinator contract and handover prompt template alignment | S | T-044, T-045 | Embedded contract and prompt templates updated with coordinator role and multi-subagent dispatches, template version 2.0.0, sdd upgrade parity verified | D-041 | Done |
| T-049 | Prompt cache boundary optimization, compact handover, and brownfield README proposal | M | T-048 | Static-first prefix pinning, sdd prompt --compact, task state token tracking, and sdd init README proposal | D-042 | Done |

### M12 — Adversarial Discovery, Hard Git Gating & Stateless Review Isolation

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-050 | Path hygiene validator and zero-personal-path enforcement | S | T-048 | Mechanical check in sdd check flagging local home paths in tracked files and templates; rule F-002 automated | none | Done |
| T-051 | Hard Git commit gate and pre-commit hook enforcement | M | T-050 | sdd hook install command provisioning .git/hooks/pre-commit with TTY confirmation and SDD_HUMAN_APPROVED token | D-043 | Done |
| T-052 | Stateless review isolation and outside validation audit runner | M | T-048 | Default tabula-rasa context staging for all 4 reviewers (plan review & review triad) and sdd task audit mechanical execution verifier | D-044 | Done |
| T-053 | Adversarial multi-agent brownfield discovery ensemble | M | T-045 | discovery-challenger role skill in .sdd/roles.json, sdd prompt discovery --ensemble, and blind-spot reconciliation | D-045 | Done |
| T-054 | Deep domain flow documentation and visual Mermaid diagrams | M | T-053 | Scaffold docs/architecture/ and docs/business_flows/ with automated Mermaid topology, ER, and sequence diagrams | D-046 | Done |
| T-055 | Default task token telemetry and template integration | S | T-049, T-053 | All task templates contain ## Token Metrics, contract templates mandate sdd task state record-tokens before Gate 2, sdd record-tokens command alias, templates.Version bumped to 2.2.0, and upgrade verified | D-047 | Done |

### M13 — Forensic Brownfield Hardening, Coverage Auditing & Multi-Language Rubrics

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-056 | Forensic brownfield discovery hardening, coverage ledger, and multi-language review templates | M | T-053, T-055 | Coverage ledger standard, mechanical verification in sdd check, language-pack-aware review.md scaffolding, unanchored challenger inventory-first protocol, and review bundle enrichment (validation.md in plan review; staged context in discovery) | D-048 | Done |

### M14 — Cognitive Bias Immunity, Unanchored Auditing & Heterogeneous Model Routing

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-057 | Unanchored Requirements Traceability Ledger and omission-first review protocol | M | T-052, T-056 | Requirements Traceability Ledger standard in skills/code-review/, review bundle update with ledger.md, Step 1 omission scan before diff.patch, negative-path test execution evidence, and sdd check mechanical validation | D-049 | Done |
| T-058 | Ephemeral tabula-rasa reviewer lifecycle and zero-negotiation loop isolation | M | T-057 | Forbid subagent session reuse across remediation loops, re-stage candidate diffs without developer prose, isolate pure finding IDs, and update coordinator review loop instructions | D-049 | Done |
| T-059 | Heterogeneous role model routing, tier specifications, and provider-agnostic dispatch | M | T-058 | Extend .sdd/roles.json with model_tier, reasoning_effort, and recommended_family; multi-model prompt and export orchestration manifests | D-049 | Done |

### M15 — Token Optimization, Context Hygiene & Provider Caching

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-060 | Subagent model routing, tier enforcement, and calibrated reasoning dispatch | M | T-059 | Orchestrator and coordinator skills mandate model tier pinning in invoke_subagent, calibrated reasoning effort, and sdd check verification | D-050 | Done |
| T-061 | Lens-scoped review bundles and diff filtering | M | T-060 | Internal audit bundle generator produces tailored diff and spec slices per reviewer lens (spec/security/pattern), reducing redundant Review Triad context | D-050 | Done |
| T-062 | Provider-aligned prompt prefix caching and dynamic suffix pinning | M | T-061 | Reorganize all sdd prompt templates to enforce invariant >=1024 token prefixes with dynamic metadata pinned to suffix for optimal Anthropic/OpenAI/Gemini KV cache hits | D-050 | Done |
| T-063 | Living document progressive disclosure and Rule 1 micro-index | M | T-062 | Compact project passport/status index for low-token session startup, fetching full living documents on-demand | D-050 | Done |
| T-064 | Native IDE transcript discovery and ingestion in sdd record-tokens | S | T-060 | Explicit-source JSONL parsing of IDE conversation transcripts in sdd record-tokens (Antigravity), eliminating manual estimation | D-050, D-051, D-052, D-053 | Done |

### M16 — Documentation & Contract Hygiene

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-065 | Align MISSION.md scope and contract git-write rules (GATE 2 / Rule 2 vs Rule 13) | S | T-064 | MISSION.md scope matches delivered capabilities; GATE 2 and Rule 2 explicitly carve out isolated task-branch commits per Rule 13; templates.Version bumped to 2.12.0 | none | Done |

### M17 — Non-Go Stack & Discovery Hardening (P0)

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-066 | Stack-aware agent contract (no Go-only rules in non-Go repos) | M | T-065 | Stack packs (`go`, `gradle`, `maven`, `npm`, `other`) supply test, lint, determinism, and confinement rules to `contract.md.tmpl`; `sdd check` flags foreign-stack tools; Go contracts stay byte-identical | none | Awaiting review |
| T-067 | Machine-readable, configurable task audit (`sdd-audit` fenced blocks & `.sdd/audit.json`) | M | T-065 | `sdd task audit` executes explicit fenced `sdd-audit` command blocks (never prose table cells) against `.sdd/audit.json` whitelist, distinguishing passed/failed/not-executable/skipped | none | Not started |
| T-068 | Spike-first discovery and spike closure | M | T-065 | `sdd prompt discovery` and discovery tasks default to `spike`; validated experiments table; lighter spike acceptance gate (`ACCEPTED T-xxx`); `sdd status` reports evidence coverage | none | Not started |

### M18 — Ergonomics, Facts SSOT & Solo Mode (P1)

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-069 | `sdd check`: allowed values in enum errors and mechanical `--fix` | S | T-065 | Every unrecognised enum error lists allowed values; idempotent `sdd check --fix` copies contracts and adds missing row stubs without editing prose | none | Not started |
| T-070 | `sdd upgrade` section-level merge and no-op when templates unchanged | M | T-065 | Same template version outputs "nothing to do" with zero stray `.sdd-new` files; changed templates preview section-level 3-way merge without overwriting edited sections | none | Not started |
| T-071 | Single source of truth for verified facts (`sdd fact add`, `{fact:F-xxx}`) | L | T-069 | `.sdd/facts/` stores verified facts; docs reference `{fact:F-xxx}`; `sdd check` validates fact refs, warns on unbacked numeric claims, and flags duplicates; migration importer | none | Not started |
| T-072 | Solo/exploratory process mode and Claude Code transcript auto-record | M | T-068 | `process: solo\|team` in `.sdd/config`; solo mode simplifies contract/check to single independent review and optional telemetry; `record-tokens` auto-reads Claude Code transcripts | none | Not started |
| T-073 | Machine-checkable Coverage Ledger and evidence grades | L | T-071 | Ledger rows carry cheap check commands and grades (`verified`, `inferred`, `owner`); `sdd check --rerun-ledger` detects count drift and zero-result regex sanity failures | none | Not started |

### M19 — Migration Pipeline & Onboarding Polish (P2)

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-074 | Decision-aware scheduling for parallel migration agents | L | T-068 | `sdd task deconflict` excludes tasks blocked by `Open` decisions or unmet `Depends on`; `sdd status` shows "blocked by human" state deterministically | none | Not started |
| T-075 | `sdd init` onboarding: hooks, permissions, and context ignore | S | T-065 | `sdd init` offers/installs git hooks and permission configs, and proposes `.gitignore` entry for `.sdd/context/` | none | Not started |
| T-076 | Ingest build logs into Parking lot (`sdd ingest --build-log`) | M | T-065 | `sdd ingest --build-log <file> --tool gradle\|maven` extracts and groups build/test failures (missing artifact, compile error, test failure) into `ROADMAP.md` Parking lot | none | Not started |

## 5. Unknown-technology protocol (spikes)

Unfamiliar technology derails projects. To prevent that:

- Anything unfamiliar gets a **time-boxed spike** first (one sitting). Output is notes and a decision, not production code.
- Spike code is disposable: it lives under `features/T-xxx-<slug>/spike/` and is never imported by production code.
- Spikes follow the same gates as any task.
- Record what you learned in `SKILLS.md` (human skill map and pitfalls log).

## 6. Scope-cut order if behind schedule

1. Defer T-004 (adopt).
2. Defer T-003 (upgrade).
3. Never cut: the never-overwrite guarantees (S1), `sdd check`, and the verification on a real Mac (T-002).

## 7. Parking lot (do not start without a new approved task)

- Language packs for Rust, Kotlin, C#
- Optional shell completion
- Enhance table markdown parser to treat backslashes inside inline code spans as non-escaping backticks
- Align internal/coordinator/qualify.go blocker parsing with internal/taskpr/taskpr.go to respect resolved status
- Auto-fill `validation.md` §8 token table from `sdd record-tokens` transcript ingestion
- Add `--conversation` transcript ingestion guidance to coordinator skill and handover prompts (bumps `templates.Version`)
- Add verified transcript parsers for Claude Code, Cursor, and Gemini CLI once formats are verified
- Align git-rule summaries in `internal/templates/data/base/prompt.md.tmpl`, `skills/sdd-protocol/SKILL.md`, and `internal/skill/export.go` with Rule 13 task-branch carve-out

## 8. Next action

1. M0 through M14 are complete (58 tasks delivered).
2. Release v1.11.1 tagged and cross-platform release binaries built.
3. Active milestone: Milestone 17: Non-Go Stack & Discovery Hardening (0/3 complete, 0%).
4. Active task: T-066 Stack-aware agent contract (implementing).

## 9. Change log

| Date | Change |
|---|---|
| 2026-12-03 | T-066: Stack-aware agent contract implementing |
| 2026-12-03 | T-066: Stack-aware agent contract awaiting plan approval |
| 2026-12-03 | M17–M19 added (T-066 to T-076 from pos Java/Gradle discovery backlog; SDD-11 --pdf excluded); T-066 specifying |
| 2026-11-27 | Release v1.11.1: cross-platform static binaries (darwin, linux, windows), template version 2.12.0 (`MISSION.md` & contract git-write alignment, `internal/hook` lint fixes) |
| 2026-11-27 | T-065: Align MISSION.md scope and contract git-write rules done |
| 2026-11-27 | T-065: Align MISSION.md scope and contract git-write rules awaiting review |
| 2026-11-27 | T-065: Align MISSION.md scope and contract git-write rules implementing |
| 2026-11-26 | T-065: Align MISSION.md scope and contract git-write rules awaiting plan approval |
| 2026-11-26 | T-065: Align MISSION.md scope and contract git-write rules specifying |
| 2026-11-26 | Release v1.11.0: cross-platform static binaries (darwin, linux, windows), template version 2.11.0, Milestone 15 complete (tier routing, lens review bundles, prefix caching, passport micro-index, native transcript token ingestion) |
| 2026-11-26 | T-064: Native IDE transcript discovery and ingestion in sdd record-tokens done |
| 2026-11-26 | T-064: Native IDE transcript discovery and ingestion in sdd record-tokens awaiting review |
| 2026-11-26 | T-064: Native IDE transcript discovery and ingestion in sdd record-tokens implementing |
| 2026-11-26 | T-064: Native IDE transcript discovery and ingestion in sdd record-tokens awaiting plan approval |
| 2026-11-26 | T-064: Native IDE transcript discovery and ingestion in sdd record-tokens specifying |
| 2026-11-25 | T-063: Living document progressive disclosure and Rule 1 micro-index done |
| 2026-11-25 | T-063: Living document progressive disclosure and Rule 1 micro-index awaiting review |
| 2026-11-25 | T-063: Living document progressive disclosure and Rule 1 micro-index implementing |
| 2026-11-25 | T-063: Living document progressive disclosure and Rule 1 micro-index awaiting plan approval |
| 2026-11-25 | T-063: Living document progressive disclosure and Rule 1 micro-index specifying |
| 2026-11-25 | T-062: Provider-aligned prompt prefix caching and dynamic suffix pinning done |
| 2026-11-25 | T-062: Provider-aligned prompt prefix caching and dynamic suffix pinning awaiting review |
| 2026-11-25 | T-062: Provider-aligned prompt prefix caching and dynamic suffix pinning implementing |
| 2026-11-25 | T-062: Provider-aligned prompt prefix caching and dynamic suffix pinning awaiting plan approval |
| 2026-11-25 | T-062: Provider-aligned prompt prefix caching and dynamic suffix pinning specifying |
| 2026-11-25 | T-061: Lens-scoped review bundles and diff filtering done |
| 2026-11-25 | T-061: Lens-scoped review bundles and diff filtering awaiting review |
| 2026-11-25 | T-060: Subagent model routing, tier enforcement, and calibrated reasoning dispatch done |
| 2026-11-25 | T-060: Subagent model routing, tier enforcement, and calibrated reasoning dispatch awaiting review |
| 2026-11-25 | T-060: Subagent model routing, tier enforcement, and calibrated reasoning dispatch specifying |
| 2026-11-25 | Milestone 15 added: Token Optimization, Context Hygiene & Provider Caching (T-060 to T-064; D-050) |
| 2026-11-24 | Release v1.10.0: cross-platform static binaries (darwin, linux, windows), template version 2.7.0, unanchored traceability ledger, ephemeral reviewer lifecycle, and heterogeneous model routing |
| 2026-11-24 | T-059: Heterogeneous role model routing, tier specifications, and provider-agnostic dispatch done (Milestone 14 complete) |
| 2026-11-24 | T-059: Heterogeneous role model routing, tier specifications, and provider-agnostic dispatch awaiting review |
| 2026-11-24 | T-059: Heterogeneous role model routing, tier specifications, and provider-agnostic dispatch specifying |
| 2026-11-24 | T-058: Ephemeral tabula-rasa reviewer lifecycle and zero-negotiation loop isolation done |
| 2026-11-24 | T-058: Ephemeral tabula-rasa reviewer lifecycle and zero-negotiation loop isolation awaiting review |
| 2026-11-24 | T-057: Unanchored Requirements Traceability Ledger and omission-first review protocol done |
| 2026-11-24 | T-057: Unanchored Requirements Traceability Ledger and omission-first review protocol awaiting review |
| 2026-11-24 | Milestone 14 added: Cognitive Bias Immunity, Unanchored Auditing & Heterogeneous Model Routing (T-057 to T-059; D-049) |
| 2026-11-24 | Release v1.9.0: multi-platform static binaries (darwin, linux, windows), template version 2.4.0, hard git commit gate, pre-commit hook enforcement, coverage ledger validation, adversarial discovery, and multi-language review templates |
| 2026-11-24 | T-051: Hard Git commit gate and pre-commit hook enforcement done (Milestone 12 complete) |
| 2026-11-24 | T-051: Hard Git commit gate and pre-commit hook enforcement awaiting review |
| 2026-11-24 | T-056: Forensic brownfield discovery hardening, coverage ledger, and multi-language review templates done |
| 2026-11-24 | T-056: Forensic brownfield discovery hardening, coverage ledger, and multi-language review templates awaiting review |
| 2026-11-23 | Milestone 13 added: Forensic Brownfield Hardening, Coverage Auditing & Multi-Language Rubrics (T-056; D-048) |
| 2026-11-23 | T-054: Deep domain flow documentation, automated Mermaid diagrams, sdd doc commands, and template version 2.3.0 done |
| 2026-11-22 | T-054: Deep domain flow documentation, automated Mermaid diagrams, sdd doc commands, and template version 2.3.0 awaiting review |
| 2026-11-22 | T-055: Default task token telemetry, starter template metrics, top-level sdd record-tokens command, and template version 2.2.0 done |
| 2026-11-21 | T-055: Default task token telemetry, starter template metrics, top-level sdd record-tokens command, and template version 2.2.0 awaiting review |
| 2026-11-21 | T-053: Adversarial multi-agent brownfield discovery ensemble, discovery-challenger role skill, and 7 blind-spot vectors done |
| 2026-11-21 | T-052: Stateless review context isolation, Review Triad tabula-rasa bundles, outside validation audit runner (sdd task audit) done |
| 2026-11-21 | T-050: Path hygiene validator (rule F-002), deconflict header matching fix, and zero personal paths done |
| 2026-11-20 | Release v1.8.0: multi-platform static binaries (darwin, linux, windows), template version 2.1.0, CI failure ingestion, universal CI templates, task PR packaging, prompt cache optimization, and compact handover |
| 2026-11-19 | T-047: Remote CI failure ingestion, diagnostic auto-repair loop, and secret sanitization done |
| 2026-11-19 | T-046: Universal CI workflows and automated PR packaging (sdd task pr) done |
| 2026-11-19 | T-049: Prompt cache boundary optimization, compact handover, and brownfield README proposal done |
| 2026-11-18 | T-049: Prompt cache boundary optimization, compact handover, and brownfield README proposal awaiting review |
| 2026-11-16 | T-048: Multi-agent coordinator contract and handover prompt template alignment done |
| 2026-11-15 | T-045: Turnkey sdd prompt discovery and brownfield synthesis protocol done |
| 2026-11-15 | T-044: Canonical protocol skills synchronization and taxonomy alignment done |
| 2026-11-15 | T-043: Role-based agent skills: codebase-analyst and discovery phase mapping done |
| 2026-11-15 | T-042: Cross-project and service dependency register in TECH_STACK.md §8 done (Milestone 10 complete) |
| 2026-11-15 | T-041: Role-based agent skills: implementer, QA, and DevOps operations done (Milestone 10 complete) |
| 2026-11-15 | T-040: Role-based agent skills: core governance, planning, and review triad done |
| 2026-11-14 | T-039: Deterministic task state persistence and event journaling (sdd task state) done |
| 2026-11-10 | T-038: Native sdd self-update CLI binary updater done (Milestone 9 complete) |
| 2026-11-10 | T-037: Document lifecycle YAML frontmatter metadata and .ragignore generation done |
| 2026-11-10 | T-036: Binding Human Feedback Rule F-001 (Resolve all review findings) done |
| 2026-11-10 | T-035: Pre-GATE 1 Plan Review Subagent and 3-Subagent Parallel Review Triad done |
| 2026-11-10 | T-034: Unified tasks/ directory hierarchy and sdd upgrade auto-migration done |
| 2026-11-10 | Milestone 9 added: Multi-Agent Workspace Ergonomics and Review Ensemble (T-034 to T-038; D-030, D-031, D-032, D-033) |
| 2026-11-05 | T-033: Ensemble code review standards and AppSec Specialist rubric done (Milestone 8 complete) |
| 2026-11-05 | T-032: Autonomous multi-agent hierarchy and Task Coordinator skill done |
| 2026-11-05 | T-031: Task Coordinator pre-merge qualification, simulation, and sdd task merge done |
| 2026-11-05 | T-030: Static task deconfliction and plan overlap analyzer done |
| 2026-11-05 | T-029: Git worktree isolation and concurrent workspace provisioning (sdd task start and clean) done |
| 2026-11-05 | T-028: Work typology foundations: bugfixes, hotfixes, spikes, and task templates done |
| 2026-11-05 | Milestone 8 added: Autonomous Multi-Agent Git Workflows and Work Typology (T-028 to T-033; D-027, D-028, D-029) |
| 2026-11-05 | M7 complete: T-026 (review.md & code-review skill) and T-027 (sdd status command) |
| 2026-11-04 | M6 complete: T-024 (sdd install & double-click setup) and T-025 (universal 1-line install scripts) |
| 2026-10-26 | Roadmap generated by `sdd init` (sdd 0.1.0, templates 1.0.0) and completed by hand |
| 2026-11-02 | T-018: Full Windows platform compatibility (drive roots, colons, CRLF, .exe dist) awaiting review |
| 2026-11-02 | T-003: sdd upgrade command with hash checking and proposal generation awaiting review |
| 2026-11-02 | T-004: sdd adopt command for pre-existing hand-crafted kits awaiting review |
| 2026-11-02 | T-015: Jira issue ingestion (JSON, Markdown, text, --from-jira, and --jira) awaiting review |
| 2026-11-02 | T-017: Document and PDF ingestion protocol (--from-doc, --pdf, multimodal guidance) awaiting review |
| 2026-11-03 | Milestone 5 added: Open Agent Skills Standards (T-020 to T-023) |
| 2026-11-03 | T-020: agentskills.io parser, validator, and sdd check integration done |
| 2026-11-03 | T-021: sdd skill new command with file and text ingestion done |
| 2026-11-03 | T-022: sdd skill list and progressive disclosure handover prompt done |
| 2026-11-03 | T-023: SDD protocol export as native agent skill done (Milestone 5 complete) |

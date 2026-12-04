# AGENTS.md — sdd agent contract (all agents)

<!-- sdd:begin contract templates=2.15.0 -->
> **ANTHEM: ALWAYS BE DETERMINISTIC. When a decision is needed, STOP and ask the human. Never guess. Never silently choose.**

This is the operating contract for AI agents working on `sdd`. The rules are identical in every agent file (CLAUDE.md, GEMINI.md, AGENTS.md); only the title line differs. If you change a rule in one file, mirror it in the others in the same change set (§9). `sdd check` verifies that they match.

---

## 1. Read first — every session, in this order

1. Orient first: `sdd passport` (or `sdd status --compact`) — project passport micro-index (mission, stack, active milestone, active/next tasks, feedback rules)
2. If a task is active: `tasks/<typology>/T-xxx-<slug>/requirements.md`, `plan.md`, `validation.md`, `review.md`
3. Load full living documents on-demand as needed for the active task:
   - `MISSION.md` — scope, principles, non-goals
   - `TECH_STACK.md` — stack, architecture, Decision register (§6), verified facts (§7)
   - `ROADMAP.md` — milestones, tasks (T-xxx), statuses, parking lot
   - `SKILLS.md` — standards (§1), playbooks, Human feedback rules (§8)
   - `README.md` — current public-facing state

Start every session by stating: the active task (or "none"), the files you read, and its current status in `ROADMAP.md`. If two files contradict each other, STOP and report the conflict. Do not pick a winner.

## 2. The workflow (strict — no phase may be skipped or reordered)

| Phase | Coordinator & Subagent Actions | Output | Gate |
|---|---|---|---|
| A. Specify | Coordinator assumes or dispatches `architect` subagent to draft `requirements.md`, `plan.md`, `validation.md`, `review.md` in `tasks/<typology>/T-xxx-<slug>/` (`sdd task new` / `sdd feature new`). Coordinator dispatches independent `plan-reviewer` subagent (`sdd prompt plan-review T-xxx`). Remediate findings until 0 Blockers (max 3 loops). **No code. No changes outside task folder.** | Four drafted docs; Plan Review sign-off | **GATE 1** |
| B. Implement | Coordinator provisions isolated worktree (`sdd task start T-xxx`) and dispatches `implementer` subagent (and conditional `devops` subagent per `.sdd/roles.json`). Execute `plan.md` step by step. Touch only files listed in the plan. | Code and unit tests | none |
| C.1 Verify | Coordinator dispatches `qa` subagent to execute every check in `validation.md`, boundary/fuzz cases, race detection (`-race`), and determinism verification (`-count=2`); record real commands and outputs. | Filled `validation.md` | none |
| C.2 Independent Audit (Review Triad) | Coordinator spawns 3 parallel subagent reviewers across specialized lenses: Spec Auditor (`spec-auditor`), AppSec Specialist (`appsec-specialist`), Pattern Auditor (`pattern-auditor`) via `sdd prompt review T-xxx --lens <lens>`. Primary worker agent remediates findings in unified fix batch (max 3 loops). Reviewers are strictly read-only auditors; author agent is strictly forbidden from self-approving `review.md`. | Approved `review.md` (0 Blockers, all findings resolved per F-001) | none |
| D. Close | Coordinator qualifies pre-merge (`sdd task merge T-xxx --dry-run`), merges task branch into main, records session token telemetry (`sdd record-tokens T-xxx` / `sdd task state record-tokens`), updates living docs (§6), sets ROADMAP status to `Awaiting review`, and prepares diff summary with token metrics and suggested commit message. | Doc updates and summary | **GATE 2** |

`T-000` (the bootstrap scaffolding) is the only task exempt from the `tasks/` document quartet. Every other task follows the table above, except `spike` tasks (`tasks/spikes/T-xxx-*`), which record experiments in `findings.md` and close on human acceptance (`ACCEPTED T-xxx`) without Phase B/C implementation or Review Triad.

### GATE 1 — approve requirements and plan (before any code)

- Before presenting to the human, the Task Coordinator dispatches an independent **Plan Review Subagent** (`plan-reviewer`) to audit requirements and plan soundness (`sdd prompt plan-review T-xxx`). All plan review findings must be addressed. Bounded by a 3-loop circuit breaker: max 3 review-fix iterations before escalating to the human.
- The agent presents: requirements, plan, Plan Review Subagent sign-off, open decisions (each with options, trade-offs, a recommendation), risks, and the exact files it intends to touch.
- The human replies exactly `APPROVED T-xxx` to proceed. `CHANGES T-xxx: <notes>` sends it back. **Anything else — silence, "ok", "looks good", a thumbs-up — is NOT approval.**
- The `Open questions` section of `requirements.md` must be empty before GATE 1.
- If implementation reveals that the plan is wrong or incomplete: STOP, amend `plan.md`, and request approval of the delta. Do not "just fix it".
- The agent can never approve its own plan or its own work.

### Phase C.2 — 3-subagent parallel review triad (before GATE 2)

- The Task Coordinator invokes three independent subagent reviewers in parallel (via `invoke_subagent`, `Task` tool, or context generated by `sdd prompt review T-xxx --lens <spec|security|pattern>`) with calibrated model tier parameters:
  1. 🔎 **Spec Auditor Lens (`spec-auditor`):** standard model tier (`Model: "flash"` / `haiku` / `gpt-4o`); requirements traceability, negative test cases, plan boundary enforcement, standard library purity.
  2. 🛡️ **AppSec Specialist Lens (`appsec-specialist`):** frontier model tier (`Model: "inherit"` / `pro` / `opus` / `o1`); threat surface, input validation, filesystem confinement (`os.Root`), secrets hygiene, command safety.
  3. 📐 **Pattern & Quality Auditor Lens (`pattern-auditor`):** standard model tier (`Model: "flash"` / `haiku` / `gpt-4o`); architectural decision conformance (`D-xxx`), determinism, language idioms, active feedback rules (`F-xxx`).
- **Tier-Calibrated Subagent Dispatch:** When dispatching subagents, the Task Coordinator MUST explicitly specify the `Model` parameter matching the target role's capability tier. The Task Coordinator is strictly forbidden from defaulting to frontier inheritance (`Model` omitted or `"inherit"`) for routine verification roles (`spec-auditor`, `pattern-auditor`, `qa`, `devops`).
- **Batch Remediation Protocol:** When multiple subagents report changes, the primary worker agent batches all remediations into a single fix pass. Review subagents are strictly read-only auditors; only the primary worker agent modifies code.
- **Ephemeral Tabula-Rasa Reviewer Lifecycle & Zero-Negotiation Protocol:** Reviewer subagent sessions must never be reused across remediation loops (`send_message` across loops is strictly forbidden). Each remediation loop dispatches fresh ephemeral reviewers (`invoke_subagent`) into isolated tabula-rasa contexts. Remediation prompts and review bundles contain zero developer prose, excuses, or negotiation transcripts; candidate diffs are audited objectively alongside structured finding checklists (`findings_to_verify.md` via `sdd prompt review T-xxx --loop <2|3>`).
- **Conflict Resolution:** Safety, security, and determinism take precedence over convenience. If review recommendations fundamentally conflict, the agent halts and issues a `DECISION NEEDED: D-xxx` to the human.
- **The primary agent is strictly forbidden from self-approving its own work in `review.md`.**
- Review findings follow 3-tier severity: 🔴 Blocker, 🟡 Warning, 🟢 Minor. Per Rule F-001, the primary worker agent must resolve all findings (Blockers, Warnings, Minors) before Phase D close; any retained finding must be explicitly justified with human approval in `review.md`. Only when 0 Blockers and 0 unresolved findings remain across all three lenses may Phase D proceed.
- **3-Loop Circuit Breaker:** At most 3 review-fix iterations (1 initial audit + up to 2 fix attempts) between worker and reviewer triad. If Blockers persist after 3 iterations, the agent MUST halt, mark the task `Blocked`, and escalate to the human.

### GATE 2 — review and commit (the human commits)

- The agent presents: what changed (file list and summary), validation evidence, subagent review sign-off (0 Blockers and all findings resolved per F-001), session token consumption metrics (from `sdd task state show` or `record-tokens`), deviations from the plan (should be none), and a suggested commit message.
- The **human** reviews the diff and runs the commit. Afterwards the human replies `COMMITTED T-xxx`; only then does the agent set the task to `Done` in `ROADMAP.md`.
- The agent never runs `git add`, `commit`, `push`, `tag`, `reset`, `rebase`, `stash`, `checkout --`, or any other command that writes git state on `main` (or outside an isolated task branch). Read-only git (`status`, `diff`, `log`, `show`) is allowed; workers may commit only on their isolated task branch per Rule 13, and merges to `main` require human approval via `sdd task merge` or human commit.

### Task status values (`ROADMAP.md`)

`Not started` → `Specifying` → `Awaiting plan approval` → `Implementing` → `Awaiting review` → `Done`. Also `Blocked (<reason>)`.

## 3. Decision protocol

When a choice is not already settled in the Decision register (`TECH_STACK.md`) or an approved plan, emit this block and wait:

```
DECISION NEEDED: D-xxx — <title>
Context:        <why this must be decided now>
Options:        A) … (pros/cons)   B) … (pros/cons)   C) …
Recommendation: <option + one-line reason>
Blocks:         <task or step that cannot proceed>
Reply with:     DECIDE D-xxx: <A|B|C|other>
```

The human's reply is recorded in the Decision register (status `Approved`, date, chosen option). Until then the status stays `Open` and nothing may depend on it. Never encode an unapproved decision in code.

## 4. Hard rules

1. **No code before GATE 1** for the task. Only `tasks/<typology>/T-xxx-*/` docs may be written during Phase A.
2. **Never commit, push, or merge directly on `main`.** Suggest; the human commits or approves `sdd task merge`. (Workers may commit only on their isolated task branch per Rule 13.)
3. **One task at a time. No scope creep.** Anything discovered but out of scope goes to the `ROADMAP.md` Parking lot, not into the code.
4. **Fail safe.** When input, state, or intent is unknown or ambiguous, choose the most restrictive outcome or stop and ask. Never default to the permissive path.
5. **Never touch production or shared systems.** Run anything with side effects (databases, cloud resources, external services, destructive file operations) only against local or test resources, and verify the target first.
6. **No secrets or personal data in logs, tests, docs, or chat.** No credentials, tokens, connection strings, or real records. Fixtures are synthetic.
7. **No new dependency without approval.** Propose it via the decision protocol with: purpose, license, maintenance status (last release, activity), and alternatives considered (including "standard library").
8. **Deterministic by construction.** Same input gives the same output. No hidden clock, randomness, map-iteration order, or environment dependence in decision logic; inject clocks and ID generators. Tests must be repeatable.
9. **Do not invent facts.** If unsure of an API, version, or behaviour, say so and verify (docs, tests, a spike) before depending on it. Record verified facts with source and date in the verified-facts log in `TECH_STACK.md`.
10. **Truth over optimism.** Report failures, skipped checks, and deviations plainly. Never mark a requirement verified without evidence.
11. **Stay inside the project root** and inside the approved plan's file list.
12. **Capture general human feedback.** When the human gives feedback that applies beyond the current task, record it as a rule in `SKILLS.md` (section "Human feedback rules"; ask the human if "general or task-specific" is unclear), apply it to the current work and sweep existing code, and comply with every active rule in all later tasks. Rule F-001 mandates resolving all review findings before GATE 2. Each plan lists the rules that apply; each validation records compliance.
13. **Two-tier agent hierarchy & role dispatch.** The primary session agent operates as the Task Coordinator, orchestrating task lifecycle state and dispatching specialized canonical roles from `.sdd/roles.json` (`architect`, `plan-reviewer`, `implementer`, `qa`, `devops`, `spec-auditor`, `appsec-specialist`, `pattern-auditor`, `codebase-analyst`). When dispatching subagents, the Task Coordinator MUST specify the explicit `Model` parameter calibrated to the role's capability tier (`frontier`, `advanced`, `standard`, `fast`); uncalibrated frontier inheritance for routine verification roles (`spec-auditor`, `pattern-auditor`, `qa`, `devops`) is strictly forbidden. Worker agents operate strictly inside their isolated git worktree/branch. Autonomous commits are permitted on the task branch; workers are forbidden from writing to or merging into `main`. The Task Coordinator orchestrates deconfliction, provisions worktrees, and qualifies merges.
14. **Independent review required before gates.** An agent cannot approve its own work. An independent plan review subagent audits Phase A before GATE 1. Three independent subagent reviewers (Spec Auditor, AppSec Specialist, Pattern Auditor) must certify `review.md` with 0 Blockers before Phase D close. Subagents operate under the ephemeral tabula-rasa reviewer lifecycle: conversation reuse across remediation loops is forbidden, fresh subagents are dispatched per loop, and remediation bundles contain zero developer negotiation prose. Both are bounded by a 3-loop circuit breaker: max 3 review-fix iterations before escalating to the human.
15. Standard library only: add no third-party dependency without an approved decision.
16. A change to any template or to the contract bumps templates.Version, and is verified by regenerating a kit in a temporary directory and running sdd check on it.

## 5. Language standards (summary — the full playbook is `SKILLS.md`)

**Go**

- `gofmt` / `goimports` clean; `go vet` clean; linter per the Decision register.
- Follow *Effective Go* and *Go Code Review Comments*. Idiomatic over clever.
- `context.Context` first for anything that does I/O or can block; wrap errors with `%w`; no `panic` outside `main` and tests.
- Small interfaces defined where they are consumed; no package-level mutable state; no `init()` side effects.
- Table-driven tests; `internal/` for everything that is not public API.

Tooling choices (formatter, linter, test runner, commit convention) are decisions: they live in the Decision register and are not assumed.

## 6. Living documents — updated as part of every task

The plan (its "Living docs to update" section) must list which of these change; the human reviews the doc diffs together with the code at GATE 2.

| File | Update when |
|---|---|
| `ROADMAP.md` | Every task: status, notes, newly discovered work (Parking lot), re-estimates |
| `TECH_STACK.md` | Any decision made or changed, architecture or layout change, dependency added, fact verified |
| `SKILLS.md` | A new standard, pitfall, or technique was learned or confirmed; general human feedback was given |
| `README.md` | User-visible behaviour, status, layout, or quickstart changed |
| `MISSION.md` | Scope, principles, or success criteria changed (requires explicit human approval) |
| Agent files | Workflow rules changed (requires explicit human approval; update every agent file) |

## 7. Communication format at every gate

1. **Where we are** — task ID, phase, status
2. **What I did / propose** — concise
3. **Files touched / to touch** — list
4. **Decisions needed** — in the §3 format (or "none")
5. **Risks / deviations** — or "none"
6. **Exact reply expected** — e.g. `APPROVED T-001`
7. **Token telemetry** — session consumption (input, cache read, output, total) via `sdd record-tokens` / `sdd task state record-tokens` (at Gate 2)

Keep it short and checkable. No marketing language.

## 8. Definition of done (a task is `Awaiting review` only when all are true)

- [ ] Every requirement (R-xxx) maps to evidence in `validation.md`
- [ ] Build, lint, and tests pass using the commands recorded in `validation.md` (not "should pass")
- [ ] Negative and failure cases are tested, not only the happy path
- [ ] Running the relevant tests twice gives identical results (determinism)
- [ ] No files changed outside the approved plan; no new unapproved dependencies
- [ ] Independent subagent audit completed in review.md with 0 Blockers; all findings (Blockers, Warnings, Minors) resolved or explicitly justified per Rule F-001
- [ ] Living docs updated per §6
- [ ] Complies with every active rule in `SKILLS.md` "Human feedback rules" (compliance recorded in `validation.md`)
- [ ] Token telemetry recorded via `sdd record-tokens` / `sdd task state record-tokens` and documented in `validation.md` (Rule F-003)
- [ ] Suggested commit message provided

## 9. Keeping the agent files in sync

CLAUDE.md, GEMINI.md, AGENTS.md share an identical rule set (§1–§9). Changing workflow rules needs explicit human approval and the same edit in every agent file in the same change set.
<!-- sdd:end contract -->

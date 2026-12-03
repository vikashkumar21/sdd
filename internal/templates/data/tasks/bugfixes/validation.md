---
status: draft
---
# Bugfix Validation — T-xxx <title>

> ALWAYS BE DETERMINISTIC. Human approval resolves every decision.

Status: Not run | In progress | Complete

## 1. Reproduction Proof & Verification

| Check | Command / Test | Before Patch (Unpatched) | After Patch (Fixed) | Status |
|---|---|---|---|---|
| Step 0 Failing Test | `<command>` | FAILED (verified in reproduction.md) | PASSED | PASS / FAIL |

## 2. Regression Suite & Blast Radius Checks
List executable commands for `sdd task audit` in the `sdd-audit` block below:

```sdd-audit
# Add one executable verification command per line
```

| Target / Package | Command | Expected | Actual | Result |
|---|---|---|---|---|
| Modified Package | `go test -v ./<path>` | pass | <actual> | PASS / FAIL |
| Downstream Blast Radius | `go test -v ./<downstream>` | pass | <actual> | PASS / FAIL |
| Full Repository Suite | `make verify` | pass | <actual> | PASS / FAIL |

## 3. Negative and Boundary Cases
- <boundary condition 1 → observed result>
- <boundary condition 2 → observed result>

## 4. Determinism Check
Ran test suite twice; outputs identical: yes / no.

## 5. Definition of Done
- [ ] Reproduction test failed before patch and passes after patch
- [ ] Full regression suite passes with 0 failures
- [ ] No files modified outside approved plan
- [ ] Living docs updated
- [ ] Token telemetry recorded via sdd task state record-tokens (or sdd record-tokens) and documented below (Rule F-003)
- [ ] Suggested commit message provided

## 6. Token Metrics

| Agent / Role | Model | Input Tokens | Cache Read Tokens | Output Tokens | Total Tokens |
|---|---|---|---|---|---|
| Task Coordinator | <model> | <input> | <cache> | <output> | <total> |
| <Worker / Reviewer> | <model> | <input> | <cache> | <output> | <total> |
| **Total for T-xxx** | | **<input>** | **<cache>** | **<output>** | **<total>** |
| **Cumulative Project Total** | | **<input>** | **<cache>** | **<output>** | **<total>** |

## 7. Sign-off
Suggested commit message: `fix(<scope>): <summary> (T-xxx)`
Reviewed by: ______   Date: ______   Reply received: `COMMITTED T-xxx`

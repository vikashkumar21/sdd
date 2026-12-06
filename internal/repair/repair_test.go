package repair

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vikashkumar21/sdd/internal/block"
)

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, root, rel string) string {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDiff(t *testing.T) {
	orig := "line 1\nline 2\nline 3\n"
	mod := "line 1\nline 2 modified\nline 3\n"
	diff := Diff(orig, mod, "test.md")
	if !strings.Contains(diff, "--- a/test.md") || !strings.Contains(diff, "+++ b/test.md") {
		t.Fatalf("diff missing header:\n%s", diff)
	}
	if !strings.Contains(diff, "-line 2") || !strings.Contains(diff, "+line 2 modified") {
		t.Fatalf("diff missing changes:\n%s", diff)
	}

	sameDiff := Diff(orig, orig, "test.md")
	if sameDiff != "" {
		t.Fatalf("expected empty diff for identical inputs, got %q", sameDiff)
	}
}

func TestRepairContractParity(t *testing.T) {
	root := t.TempDir()

	canonicalBlock := "CONTRACT RULES v2\n- rule 1\n- rule 2"
	agentsContent := "# AGENTS\n\n" + block.Begin("1.0.0") + "\n" + canonicalBlock + "\n<!-- sdd:end contract -->\n\nHuman footer"
	writeTestFile(t, root, "AGENTS.md", agentsContent)

	geminiContent := "# GEMINI\n\n" + block.Begin("1.0.0") + "\nOLD RULES\n<!-- sdd:end contract -->\n\nHuman notes"
	writeTestFile(t, root, "GEMINI.md", geminiContent)

	claudeContent := "# CLAUDE\n\nSome custom human instructions."
	writeTestFile(t, root, "CLAUDE.md", claudeContent)

	plan, err := PlanRepairs(root, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(plan.Patches) != 2 {
		t.Fatalf("expected 2 patches, got %d", len(plan.Patches))
	}

	// Verify patches
	var geminiPatch, claudePatch *Patch
	for i := range plan.Patches {
		p := &plan.Patches[i]
		switch p.Path {
		case "GEMINI.md":
			geminiPatch = p
		case "CLAUDE.md":
			claudePatch = p
		}
	}
	if geminiPatch == nil || claudePatch == nil {
		t.Fatalf("expected patches for both GEMINI.md and CLAUDE.md, got %+v", plan.Patches)
	}

	// Apply repairs
	now := time.Date(2026, 11, 2, 16, 0, 0, 0, time.UTC)
	res, err := Apply(root, plan, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Repaired) != 2 {
		t.Errorf("repaired count = %d, want 2", len(res.Repaired))
	}
	if res.BackupDir != ".sdd/backup/20261102-160000" {
		t.Errorf("backupDir = %s, want .sdd/backup/20261102-160000", res.BackupDir)
	}

	// Verify GEMINI.md has canonical block and preserved footer
	geminiAfter := readTestFile(t, root, "GEMINI.md")
	if !strings.Contains(geminiAfter, canonicalBlock) {
		t.Errorf("GEMINI.md missing canonical block:\n%s", geminiAfter)
	}
	if !strings.Contains(geminiAfter, "Human notes") {
		t.Errorf("GEMINI.md lost human notes outside block:\n%s", geminiAfter)
	}

	// Verify backup was created
	geminiBackup := readTestFile(t, root, ".sdd/backup/20261102-160000/GEMINI.md")
	if geminiBackup != geminiContent {
		t.Errorf("backup content mismatch:\ngot: %s\nwant: %s", geminiBackup, geminiContent)
	}

	// Idempotency: second PlanRepairs pass produces zero patches
	plan2, err := PlanRepairs(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan2.Patches) != 0 {
		t.Fatalf("expected 0 patches after contract parity repair, got %+v", plan2.Patches)
	}
}

func TestRepairTableDelimiters(t *testing.T) {
	root := t.TempDir()

	brokenTable := `# Document

| Col 1 | Col 2 | Col 3 |
|---|---|
| A | B | C |
`
	writeTestFile(t, root, "doc.md", brokenTable)

	plan, err := PlanRepairs(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Patches) != 1 {
		t.Fatalf("expected 1 table patch, got %d", len(plan.Patches))
	}
	p := plan.Patches[0]
	if p.Path != "doc.md" {
		t.Errorf("patch path = %s, want doc.md", p.Path)
	}
	if !strings.Contains(p.Modified, "|---|---|---|") {
		t.Errorf("expected 3-column delimiter row, got:\n%s", p.Modified)
	}

	now := time.Now()
	res, err := Apply(root, plan, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Repaired) != 1 {
		t.Errorf("repaired = %v", res.Repaired)
	}
	after := readTestFile(t, root, "doc.md")
	if !strings.Contains(after, "|---|---|---|") {
		t.Errorf("file after repair wrong:\n%s", after)
	}
}

func TestRepairFilterFiles(t *testing.T) {
	root := t.TempDir()
	canonicalBlock := "CONTRACT RULES"
	writeTestFile(t, root, "AGENTS.md", block.Begin("1.0.0")+"\n"+canonicalBlock+"\n<!-- sdd:end contract -->")
	writeTestFile(t, root, "GEMINI.md", block.Begin("1.0.0")+"\nOLD\n<!-- sdd:end contract -->")
	writeTestFile(t, root, "CLAUDE.md", block.Begin("1.0.0")+"\nOLD\n<!-- sdd:end contract -->")

	// Filter to only GEMINI.md
	plan, err := PlanRepairs(root, []string{"GEMINI.md"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Patches) != 1 || plan.Patches[0].Path != "GEMINI.md" {
		t.Fatalf("expected only GEMINI.md patch, got %+v", plan.Patches)
	}
}

func TestRepairSuppression(t *testing.T) {
	root := t.TempDir()
	canonicalBlock := "CONTRACT RULES"
	writeTestFile(t, root, "AGENTS.md", block.Begin("1.0.0")+"\n"+canonicalBlock+"\n<!-- sdd:end contract -->")
	writeTestFile(t, root, "GEMINI.md", block.Begin("1.0.0")+"\nOLD\n<!-- sdd:end contract -->")

	// Write suppression waiver for GEMINI.md contract-parity
	suppJSON := `{
  "schema": 1,
  "suppressions": [
    {
      "file": "GEMINI.md",
      "rule": "contract-parity",
      "reason": "temporarily waived for spike",
      "date": "2026-11-02"
    }
  ]
}`
	writeTestFile(t, root, ".sdd/suppressions.json", suppJSON)

	// 1. Plan repairs: verify GEMINI.md patch is marked Suppressed=true with reason
	plan, err := PlanRepairs(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Patches) != 1 {
		t.Fatalf("expected 1 patch, got %d", len(plan.Patches))
	}
	p := plan.Patches[0]
	if !p.Suppressed {
		t.Errorf("expected Patch.Suppressed to be true")
	}
	if p.SuppressReason != "temporarily waived for spike" {
		t.Errorf("unexpected Patch.SuppressReason: %s", p.SuppressReason)
	}

	// 2. Apply repair: verify file is repaired and suppression is cleared
	res, err := Apply(root, plan, nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Repaired) != 1 || res.Repaired[0] != "GEMINI.md" {
		t.Errorf("expected GEMINI.md repaired, got %v", res.Repaired)
	}

	// 3. Verify .sdd/suppressions.json no longer contains GEMINI.md waiver
	suppAfter := readTestFile(t, root, ".sdd/suppressions.json")
	if strings.Contains(suppAfter, "GEMINI.md") {
		t.Errorf("expected suppression to be cleared from suppressions.json, got:\n%s", suppAfter)
	}
}

func TestRepairMissingRoadmapRow(t *testing.T) {
	t.Run("inserts stub preserving prose and is idempotent", func(t *testing.T) {
		root := t.TempDir()
		roadmapContent := `# ROADMAP — demo

Intro prose must remain untouched.

### M1 — Core

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
| T-001 | First task | S | none | Done | none | Done |

Trailing prose must remain untouched.
`
		writeTestFile(t, root, "ROADMAP.md", roadmapContent)
		writeTestFile(t, root, "tasks/features/T-002-add-auth/requirements.md", "# Reqs\n")
		writeTestFile(t, root, "tasks/features/_templates/requirements.md", "# Template\n")
		writeTestFile(t, root, "tasks/features/not-a-task/notes.md", "# Ignore\n")

		plan, err := PlanRepairs(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Patches) != 1 || plan.Patches[0].Path != "ROADMAP.md" {
			t.Fatalf("expected 1 ROADMAP.md patch, got %+v", plan.Patches)
		}
		if _, err := Apply(root, plan, nil, time.Now()); err != nil {
			t.Fatal(err)
		}

		updated := readTestFile(t, root, "ROADMAP.md")
		if !strings.Contains(updated, "| T-002 | Add auth | S | none | TODO(human) | none | Not started |") {
			t.Errorf("missing expected stub row in:\n%s", updated)
		}
		if !strings.Contains(updated, "Intro prose must remain untouched.") || !strings.Contains(updated, "Trailing prose must remain untouched.") {
			t.Errorf("prose was modified:\n%s", updated)
		}

		// Idempotency check
		plan2, err := PlanRepairs(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan2.Patches) != 0 {
			t.Fatalf("expected 0 patches on second run, got %+v", plan2.Patches)
		}
	})

	t.Run("composes with table delimiter repair and respects filter", func(t *testing.T) {
		root := t.TempDir()
		brokenTable := `# ROADMAP

| ID | Title | Size | Status |
|---|---|---|---|---|
| T-001 | First | S | Done |
`
		writeTestFile(t, root, "ROADMAP.md", brokenTable)
		writeTestFile(t, root, "tasks/spikes/T-002-probe/hypotheses.md", "# Hyp\n")

		// Excluded by filter
		filtered, err := PlanRepairs(root, []string{"README.md"})
		if err != nil {
			t.Fatal(err)
		}
		if len(filtered.Patches) != 0 {
			t.Fatalf("expected 0 patches when ROADMAP.md filtered out, got %+v", filtered.Patches)
		}

		// Included: single composed patch fixing both delimiter and missing row
		plan, err := PlanRepairs(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Patches) != 1 || plan.Patches[0].Path != "ROADMAP.md" {
			t.Fatalf("expected 1 composed ROADMAP.md patch, got %+v", plan.Patches)
		}
		if _, err := Apply(root, plan, nil, time.Now()); err != nil {
			t.Fatal(err)
		}
		got := readTestFile(t, root, "ROADMAP.md")
		if !strings.Contains(got, "| T-002 | Probe | S | Not started |") {
			t.Errorf("expected 4-column stub row, got:\n%s", got)
		}

		plan2, err := PlanRepairs(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan2.Patches) != 0 {
			t.Fatalf("expected 0 patches after composed repair, got %+v", plan2.Patches)
		}
	})

	t.Run("legacy folders, empty task table, sorting and dedup", func(t *testing.T) {
		root := t.TempDir()
		emptyTable := `# ROADMAP

| ID | Title | Size | Depends on | Outcome | Decisions | Status |
|---|---|---|---|---|---|---|
`
		writeTestFile(t, root, "ROADMAP.md", emptyTable)
		writeTestFile(t, root, "tasks/features/T-003-zebra/requirements.md", "# Reqs\n")
		writeTestFile(t, root, "features/T-002-alpha/requirements.md", "# Legacy Reqs\n")
		writeTestFile(t, root, "spikes/T-002-dup/hypotheses.md", "# Dup ID\n")

		plan, err := PlanRepairs(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Patches) != 1 {
			t.Fatalf("expected 1 patch, got %+v", plan.Patches)
		}
		if _, err := Apply(root, plan, nil, time.Now()); err != nil {
			t.Fatal(err)
		}
		got := readTestFile(t, root, "ROADMAP.md")
		idx2 := strings.Index(got, "| T-002 | Alpha |")
		idx3 := strings.Index(got, "| T-003 | Zebra |")
		if idx2 < 0 || idx3 < 0 || idx2 >= idx3 {
			t.Errorf("expected sorted deduplicated T-002 before T-003, got:\n%s", got)
		}
		if strings.Count(got, "| T-002 |") != 1 {
			t.Errorf("expected T-002 deduplicated to 1 row, got:\n%s", got)
		}
	})

	t.Run("no task table skips safely", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "ROADMAP.md", "# ROADMAP\n\nJust prose.\n")
		writeTestFile(t, root, "tasks/features/T-002-add-auth/requirements.md", "# Reqs\n")
		plan, err := PlanRepairs(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.Patches) != 0 {
			t.Fatalf("expected 0 patches when no task table exists, got %+v", plan.Patches)
		}
	})
}

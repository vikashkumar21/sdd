package upgrade

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vikashkumar21/sdd/internal/block"
	"github.com/vikashkumar21/sdd/internal/detect"
	"github.com/vikashkumar21/sdd/internal/role"
	"github.com/vikashkumar21/sdd/internal/scaffold"
	"github.com/vikashkumar21/sdd/internal/templates"
)

var fixedNow = time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)

func generateKit(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	set, err := templates.New("")
	if err != nil {
		t.Fatal(err)
	}
	det, _ := detect.Detect(root)
	a := scaffold.Answers{
		Project:   "upgradedemo",
		Mode:      scaffold.ModeGreenfield,
		Languages: []string{"go"},
		Agents:    []string{"claude", "gemini", "agents"},
	}
	plan, err := scaffold.BuildPlan(root, a, det, set, fixedNow, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Apply(plan, fixedNow, ""); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestUpgradeMissingManifest(t *testing.T) {
	emptyDir := t.TempDir()
	_, err := BuildPlan(emptyDir, Options{})
	if err == nil || !strings.Contains(err.Error(), "project has no manifest") {
		t.Fatalf("expected missing manifest error, got: %v", err)
	}
}

func TestUpgradeUnsupportedSchema(t *testing.T) {
	root := generateKit(t)
	manifestPath := filepath.Join(root, ".sdd", "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	corrupted := strings.Replace(string(data), `"schema": 1`, `"schema": 99`, 1)
	if err := os.WriteFile(manifestPath, []byte(corrupted), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = BuildPlan(root, Options{})
	if err == nil || !strings.Contains(err.Error(), "unsupported manifest schema") {
		t.Fatalf("expected unsupported schema error, got: %v", err)
	}
}

func TestUpgradeAlreadyUpToDate(t *testing.T) {
	root := generateKit(t)
	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if !plan.UpToDate {
		t.Errorf("expected clean kit to be UpToDate, but got false")
	}

	rep, err := Apply(plan, fixedNow)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if !rep.UpToDate {
		t.Errorf("expected report to be UpToDate, got false")
	}
	if len(rep.Updated) != 0 || len(rep.Proposals) != 0 {
		t.Errorf("expected 0 updates and 0 proposals, got: %+v", rep)
	}
}

func TestUpgradeUntouchedFiles(t *testing.T) {
	root := generateKit(t)

	// Create an override template with updated mission template
	overrideDir := t.TempDir()
	baseDir := filepath.Join(overrideDir, "base")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	newMissionTmpl := "# MISSION — {{.Project}}\n\nUpdated mission statement in newer template.\n"
	if err := os.WriteFile(filepath.Join(baseDir, "MISSION.md.tmpl"), []byte(newMissionTmpl), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{
		TemplatesDir: overrideDir,
		Now:          fixedNow,
	})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	if plan.UpToDate {
		t.Fatal("expected plan not to be up-to-date with new template override")
	}

	var missionItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == "MISSION.md" {
			missionItem = &plan.Items[i]
			break
		}
	}
	if missionItem == nil {
		t.Fatal("expected MISSION.md in plan items")
	}
	if missionItem.Action != ActionUpdate {
		t.Fatalf("expected ActionUpdate for untouched MISSION.md, got %v", missionItem.Action)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if len(rep.Updated) == 0 {
		t.Fatal("expected updated files, got none")
	}

	// Verify MISSION.md was updated on disk
	content, err := os.ReadFile(filepath.Join(root, "MISSION.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "Updated mission statement in newer template.") {
		t.Errorf("expected updated content in MISSION.md, got:\n%s", string(content))
	}

	// Verify backup was created
	if rep.BackupDir == "" {
		t.Fatal("expected BackupDir to be set in report")
	}
	backupContent, err := os.ReadFile(filepath.Join(root, rep.BackupDir, "MISSION.md"))
	if err != nil {
		t.Fatalf("backup file missing: %v", err)
	}
	if strings.Contains(string(backupContent), "Updated mission statement") {
		t.Errorf("backup contains new content instead of original: %s", string(backupContent))
	}

	// Verify manifest was updated
	m, ok, err := scaffold.ReadManifest(root)
	if err != nil || !ok {
		t.Fatalf("ReadManifest failed: %v", err)
	}
	var missionEntry *scaffold.FileEntry
	for i := range m.Files {
		if m.Files[i].Path == "MISSION.md" {
			missionEntry = &m.Files[i]
			break
		}
	}
	if missionEntry == nil || missionEntry.State != "replaced" {
		t.Errorf("expected manifest entry for MISSION.md to be 'replaced', got: %+v", missionEntry)
	}
}

func TestUpgradePreservesEditedFiles(t *testing.T) {
	root := generateKit(t)

	// Simulate human edit in MISSION.md
	missionPath := filepath.Join(root, "MISSION.md")
	humanText := "# MISSION — customized\n\nHuman wrote specific custom goals here.\n"
	if err := os.WriteFile(missionPath, []byte(humanText), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create an override template with updated mission template
	overrideDir := t.TempDir()
	baseDir := filepath.Join(overrideDir, "base")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	newMissionTmpl := "# MISSION — {{.Project}}\n\nUpdated mission statement in newer template.\n"
	if err := os.WriteFile(filepath.Join(baseDir, "MISSION.md.tmpl"), []byte(newMissionTmpl), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{
		TemplatesDir: overrideDir,
		Now:          fixedNow,
	})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var missionItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == "MISSION.md" {
			missionItem = &plan.Items[i]
			break
		}
	}
	if missionItem == nil {
		t.Fatal("expected MISSION.md in plan items")
	}
	if missionItem.Action != ActionProposal {
		t.Fatalf("expected ActionProposal for edited MISSION.md, got %v", missionItem.Action)
	}
	if missionItem.Diff == "" {
		t.Fatal("expected unified diff preview for proposal")
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	// Verify original MISSION.md was NOT overwritten
	content, err := os.ReadFile(missionPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != humanText {
		t.Errorf("original MISSION.md was overwritten! Got:\n%s", string(content))
	}

	// Verify MISSION.md.sdd-new proposal was written
	proposalPath := filepath.Join(root, "MISSION.md.sdd-new")
	propContent, err := os.ReadFile(proposalPath)
	if err != nil {
		t.Fatalf("proposal file missing: %v", err)
	}
	if !strings.Contains(string(propContent), "Updated mission statement in newer template.") {
		t.Errorf("expected new template content in proposal, got:\n%s", string(propContent))
	}
	if len(rep.Proposals) != 1 || rep.Proposals[0] != "MISSION.md.sdd-new" {
		t.Errorf("expected rep.Proposals to list MISSION.md.sdd-new, got: %+v", rep.Proposals)
	}
}

func TestUpgradeManagedBlocks(t *testing.T) {
	root := generateKit(t)

	// Append human custom rules outside the managed block in CLAUDE.md
	claudePath := filepath.Join(root, "CLAUDE.md")
	existing, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	humanAppendix := "\n## My Custom Project Rules\n\n1. Always write unit tests.\n2. Never push on Friday.\n"
	if err := os.WriteFile(claudePath, append(existing, []byte(humanAppendix)...), 0o644); err != nil {
		t.Fatal(err)
	}

	// Override base/contract.md.tmpl
	overrideDir := t.TempDir()
	baseDir := filepath.Join(overrideDir, "base")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	newContractTmpl := "> ANTHEM: UPDATED ANTHEM FOR V2.\n\n## 1. Updated workflow\n..."
	if err := os.WriteFile(filepath.Join(baseDir, "contract.md.tmpl"), []byte(newContractTmpl), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{
		TemplatesDir: overrideDir,
		Now:          fixedNow,
	})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var claudeItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == "CLAUDE.md" {
			claudeItem = &plan.Items[i]
			break
		}
	}
	if claudeItem == nil {
		t.Fatal("expected CLAUDE.md in plan items")
	}
	if claudeItem.Action != ActionUpdate {
		t.Fatalf("expected ActionUpdate for untouched managed block with outside text, got %v", claudeItem.Action)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	if len(rep.Updated) == 0 {
		t.Fatal("expected CLAUDE.md to be updated")
	}

	// Verify updated CLAUDE.md contains both the new contract AND human custom rules
	updatedData, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	updatedStr := string(updatedData)
	if !strings.Contains(updatedStr, "UPDATED ANTHEM FOR V2.") {
		t.Error("managed block was not updated with new template")
	}
	if !strings.Contains(updatedStr, "## My Custom Project Rules") || !strings.Contains(updatedStr, "Never push on Friday.") {
		t.Error("human custom rules outside managed block were deleted or lost!")
	}
}

func TestUpgradeForce(t *testing.T) {
	root := generateKit(t)

	// Human edits MISSION.md
	missionPath := filepath.Join(root, "MISSION.md")
	humanText := "# Human mission\n"
	if err := os.WriteFile(missionPath, []byte(humanText), 0o644); err != nil {
		t.Fatal(err)
	}

	overrideDir := t.TempDir()
	baseDir := filepath.Join(overrideDir, "base")
	_ = os.MkdirAll(baseDir, 0o755)
	_ = os.WriteFile(filepath.Join(baseDir, "MISSION.md.tmpl"), []byte("# Force updated mission\n"), 0o644)

	plan, err := BuildPlan(root, Options{
		TemplatesDir: overrideDir,
		Force:        true,
		Now:          fixedNow,
	})
	if err != nil {
		t.Fatal(err)
	}

	var missionItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == "MISSION.md" {
			missionItem = &plan.Items[i]
			break
		}
	}
	if missionItem == nil || missionItem.Action != ActionForce {
		t.Fatalf("expected ActionForce under --force, got: %+v", missionItem)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(missionPath)
	if !strings.Contains(string(content), "Force updated mission") {
		t.Errorf("expected force updated content, got: %s", string(content))
	}
	if rep.BackupDir == "" {
		t.Error("expected backup under --force")
	}
}

func TestUpgradeCreatesMissingReviewTemplate(t *testing.T) {
	root := generateKit(t)
	reviewPath := filepath.Join(root, "tasks", "features", "_templates", "review.md")
	_ = os.Remove(reviewPath)

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}

	var reviewItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == "tasks/features/_templates/review.md" {
			reviewItem = &plan.Items[i]
			break
		}
	}
	if reviewItem == nil || reviewItem.Action != ActionCreate {
		t.Fatalf("expected ActionCreate for missing review.md template, got: %+v", reviewItem)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Created) == 0 {
		t.Errorf("expected review.md to be created in report")
	}

	content, err := os.ReadFile(reviewPath)
	if err != nil {
		t.Fatalf("failed to read created review.md: %v", err)
	}
	if !strings.Contains(string(content), "# Code Review — T-xxx <title>") {
		t.Errorf("unexpected content in created review.md: %s", string(content))
	}
}

func TestUpgradeTypologies(t *testing.T) {
	root := generateKit(t)

	// Remove bugfixes, hotfixes, spikes templates to simulate an older kit
	_ = os.RemoveAll(filepath.Join(root, "tasks", "bugfixes"))
	_ = os.RemoveAll(filepath.Join(root, "tasks", "hotfixes"))
	_ = os.RemoveAll(filepath.Join(root, "tasks", "spikes"))

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}

	createdMap := map[string]bool{}
	for _, it := range plan.Items {
		if it.Action == ActionCreate {
			createdMap[it.Path] = true
		}
	}

	expectedTemplates := []string{
		"tasks/bugfixes/_templates/reproduction.md",
		"tasks/bugfixes/_templates/rca.md",
		"tasks/bugfixes/_templates/plan.md",
		"tasks/bugfixes/_templates/validation.md",
		"tasks/bugfixes/_templates/review.md",
		"tasks/hotfixes/_templates/incident.md",
		"tasks/hotfixes/_templates/patch.md",
		"tasks/hotfixes/_templates/validation.md",
		"tasks/hotfixes/_templates/post_mortem.md",
		"tasks/spikes/_templates/hypotheses.md",
		"tasks/spikes/_templates/findings.md",
		"tasks/spikes/_templates/plan.md",
	}

	for _, tmpl := range expectedTemplates {
		if !createdMap[tmpl] {
			t.Errorf("expected plan to create %s, but it was not in create items", tmpl)
		}
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	for _, tmpl := range expectedTemplates {
		abs := filepath.Join(root, filepath.FromSlash(tmpl))
		if _, err := os.Stat(abs); err != nil {
			t.Errorf("expected %s to be created on disk, but stat failed: %v", tmpl, err)
		}
	}

	if len(rep.Created) < len(expectedTemplates) {
		t.Errorf("expected at least %d created templates, got %d", len(expectedTemplates), len(rep.Created))
	}
}

func TestUpgradeLegacyFolderMigration(t *testing.T) {
	root := generateKit(t)

	// Transform kit to legacy layout: move tasks/features to features, etc.
	for _, topo := range []string{"features", "bugfixes", "hotfixes", "spikes"} {
		src := filepath.Join(root, "tasks", topo)
		dst := filepath.Join(root, topo)
		if err := os.Rename(src, dst); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.Remove(filepath.Join(root, "tasks"))

	// Create a dummy task in legacy features/
	taskDir := filepath.Join(root, "features", "T-001-legacy-task")
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		t.Fatal(err)
	}
	taskReq := filepath.Join(taskDir, "requirements.md")
	if err := os.WriteFile(taskReq, []byte("# Requirements"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Update manifest to match legacy paths
	manifestPath := filepath.Join(root, ".sdd", "manifest.json")
	mBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	updatedManifest := strings.ReplaceAll(string(mBytes), "tasks/features/", "features/")
	updatedManifest = strings.ReplaceAll(updatedManifest, "tasks/bugfixes/", "bugfixes/")
	updatedManifest = strings.ReplaceAll(updatedManifest, "tasks/hotfixes/", "hotfixes/")
	updatedManifest = strings.ReplaceAll(updatedManifest, "tasks/spikes/", "spikes/")
	if err := os.WriteFile(manifestPath, []byte(updatedManifest), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	if plan.UpToDate {
		t.Errorf("expected plan not to be up-to-date due to legacy folders")
	}

	if len(plan.Migrations) != 4 {
		t.Fatalf("expected 4 folder migrations, got %d: %+v", len(plan.Migrations), plan.Migrations)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	if len(rep.Migrated) != 4 {
		t.Errorf("expected 4 migrated folders in report, got %d: %+v", len(rep.Migrated), rep.Migrated)
	}

	// Verify legacy folders no longer exist at root
	for _, topo := range []string{"features", "bugfixes", "hotfixes", "spikes"} {
		if _, err := os.Stat(filepath.Join(root, topo)); !os.IsNotExist(err) {
			t.Errorf("expected legacy folder %s to be moved, but it still exists", topo)
		}
	}

	// Verify canonical folders exist under tasks/
	for _, topo := range []string{"features", "bugfixes", "hotfixes", "spikes"} {
		if info, err := os.Stat(filepath.Join(root, "tasks", topo)); err != nil || !info.IsDir() {
			t.Errorf("expected tasks/%s to exist", topo)
		}
	}

	// Verify task folder moved
	migratedTaskReq := filepath.Join(root, "tasks", "features", "T-001-legacy-task", "requirements.md")
	if _, err := os.Stat(migratedTaskReq); err != nil {
		t.Errorf("expected migrated task requirements.md to exist: %v", err)
	}

	// Verify manifest paths updated
	man, ok, err := scaffold.ReadManifest(root)
	if err != nil || !ok {
		t.Fatalf("failed to read updated manifest: %v", err)
	}
	for _, f := range man.Files {
		if strings.HasPrefix(f.Path, "features/") || strings.HasPrefix(f.Path, "bugfixes/") {
			t.Errorf("found unmigrated manifest path: %s", f.Path)
		}
	}
}

func TestUpgradeDryRunMigration(t *testing.T) {
	root := generateKit(t)

	// Move tasks/features to root features
	src := filepath.Join(root, "tasks", "features")
	dst := filepath.Join(root, "features")
	if err := os.Rename(src, dst); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(root, "tasks"))

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	hasFeatureMigration := false
	for _, mig := range plan.Migrations {
		if mig.From == "features" && mig.To == "tasks/features" {
			hasFeatureMigration = true
			break
		}
	}
	if !hasFeatureMigration {
		t.Errorf("expected migration from features to tasks/features in plan")
	}

	// In a dry run, Apply is never called. Verify root features still exists.
	if _, err := os.Stat(filepath.Join(root, "features")); err != nil {
		t.Errorf("features directory should still exist in dry-run mode: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "tasks", "features")); !os.IsNotExist(err) {
		t.Errorf("tasks/features directory should not exist in dry-run mode")
	}
}

func TestUpgradeMigrationIsDeterministic(t *testing.T) {
	createLegacyKit := func() string {
		root := generateKit(t)
		for _, topo := range []string{"features", "bugfixes", "hotfixes", "spikes"} {
			src := filepath.Join(root, "tasks", topo)
			dst := filepath.Join(root, topo)
			if err := os.Rename(src, dst); err != nil {
				t.Fatal(err)
			}
		}
		_ = os.Remove(filepath.Join(root, "tasks"))

		manifestPath := filepath.Join(root, ".sdd", "manifest.json")
		mBytes, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		updatedManifest := strings.ReplaceAll(string(mBytes), "tasks/features/", "features/")
		updatedManifest = strings.ReplaceAll(updatedManifest, "tasks/bugfixes/", "bugfixes/")
		updatedManifest = strings.ReplaceAll(updatedManifest, "tasks/hotfixes/", "hotfixes/")
		updatedManifest = strings.ReplaceAll(updatedManifest, "tasks/spikes/", "spikes/")
		if err := os.WriteFile(manifestPath, []byte(updatedManifest), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}

	root1 := createLegacyKit()
	root2 := createLegacyKit()

	plan1, err := BuildPlan(root1, Options{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Apply(plan1, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	plan2, err := BuildPlan(root2, Options{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Apply(plan2, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	m1, err := os.ReadFile(filepath.Join(root1, ".sdd", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	m2, err := os.ReadFile(filepath.Join(root2, ".sdd", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}

	if string(m1) != string(m2) {
		t.Errorf("manifests after upgrade are not identical across runs:\n--- run 1 ---\n%s\n--- run 2 ---\n%s", string(m1), string(m2))
	}
}

func TestUpgradeInstallsMissingRAGIgnore(t *testing.T) {
	root := generateKit(t)

	// Remove .ragignore if present
	ragignorePath := filepath.Join(root, ".ragignore")
	_ = os.Remove(ragignorePath)

	// Also remove .ragignore entry from manifest to simulate kit created before .ragignore
	manifestPath := filepath.Join(root, ".sdd", "manifest.json")
	m, ok, err := scaffold.ReadManifest(root)
	if err != nil || !ok {
		t.Fatal(err)
	}
	var filtered []scaffold.FileEntry
	for _, f := range m.Files {
		if f.Path != ".ragignore" {
			filtered = append(filtered, f)
		}
	}
	m.Files = filtered
	mBytes, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, append(mBytes, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var ragItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == ".ragignore" {
			ragItem = &plan.Items[i]
			break
		}
	}
	if ragItem == nil {
		t.Fatal("expected .ragignore in plan items")
	}
	if ragItem.Action != ActionCreate {
		t.Fatalf("expected ActionCreate for missing .ragignore, got %v", ragItem.Action)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	found := false
	for _, c := range rep.Created {
		if c == ".ragignore" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected .ragignore in rep.Created, got: %+v", rep.Created)
	}

	content, err := os.ReadFile(ragignorePath)
	if err != nil {
		t.Fatalf("missing .ragignore file on disk: %v", err)
	}
	if !strings.Contains(string(content), ".sdd/") {
		t.Errorf("expected .sdd/ in .ragignore content, got:\n%s", string(content))
	}
}

func TestUpgradeInstallsMissingRolesJson(t *testing.T) {
	root := generateKit(t)
	rolesPath := filepath.Join(root, ".sdd", "roles.json")
	_ = os.Remove(rolesPath)

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var rolesItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == ".sdd/roles.json" {
			rolesItem = &plan.Items[i]
			break
		}
	}
	if rolesItem == nil {
		t.Fatal("expected .sdd/roles.json in plan items")
	}
	if rolesItem.Action != ActionCreate {
		t.Fatalf("expected ActionCreate for missing .sdd/roles.json, got %v", rolesItem.Action)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	found := false
	for _, c := range rep.Created {
		if c == ".sdd/roles.json" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected .sdd/roles.json in rep.Created, got: %+v", rep.Created)
	}

	content, err := os.ReadFile(rolesPath)
	if err != nil {
		t.Fatalf("missing .sdd/roles.json file on disk: %v", err)
	}
	if !strings.Contains(string(content), "coordinator") {
		t.Errorf("expected coordinator in .sdd/roles.json content, got:\n%s", string(content))
	}
}

func TestUpgradeExtendedRolesJson(t *testing.T) {
	root := generateKit(t)
	rolesPath := filepath.Join(root, ".sdd", "roles.json")
	_ = os.Remove(rolesPath)

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	_, err = Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	content, err := os.ReadFile(rolesPath)
	if err != nil {
		t.Fatalf("missing .sdd/roles.json file on disk: %v", err)
	}
	s := string(content)
	for _, r := range []string{"implementer", "qa", "devops", "codebase-analyst", "discovery-challenger"} {
		if !strings.Contains(s, `"`+r+`"`) {
			t.Errorf("expected role %s in upgraded .sdd/roles.json", r)
		}
	}
	if !strings.Contains(s, `"phase-b"`) {
		t.Errorf("expected phase-b in upgraded .sdd/roles.json")
	}
	if !strings.Contains(s, `"phase-discovery"`) {
		t.Errorf("expected phase-discovery in upgraded .sdd/roles.json")
	}
	if !strings.Contains(s, `"discovery-challenger"`) {
		t.Errorf("expected discovery-challenger in upgraded .sdd/roles.json")
	}
	if !strings.Contains(s, `"operations"`) {
		t.Errorf("expected operations in upgraded .sdd/roles.json")
	}
}

func TestUpgradeExistingRolesJson_AddsDiscoveryChallenger(t *testing.T) {
	root := generateKit(t)
	rolesPath := filepath.Join(root, ".sdd", "roles.json")

	// Write a pre-T-053 roles.json with a custom role and missing discovery-challenger
	legacyJSON := `{
  "schema": 1,
  "roles": {
    "custom-agent": {
      "skill": "custom-skill",
      "description": "My custom specialist"
    },
    "codebase-analyst": {
      "skill": "codebase-analyst",
      "description": "Original analyst"
    }
  },
  "phases": {
    "phase-discovery": {
      "analyst": "codebase-analyst"
    }
  }
}`
	if err := os.WriteFile(rolesPath, []byte(legacyJSON), 0644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var rolesItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == ".sdd/roles.json" {
			rolesItem = &plan.Items[i]
			break
		}
	}
	if rolesItem == nil {
		t.Fatal("expected .sdd/roles.json in upgrade plan")
	}
	if rolesItem.Action != ActionUpdate {
		t.Fatalf("expected ActionUpdate for legacy roles.json, got %v", rolesItem.Action)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	foundUpdated := false
	for _, u := range rep.Updated {
		if u == ".sdd/roles.json" {
			foundUpdated = true
			break
		}
	}
	if !foundUpdated {
		t.Errorf("expected .sdd/roles.json in rep.Updated: %+v", rep.Updated)
	}

	content, err := os.ReadFile(rolesPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(content)
	// Must have discovery-challenger
	if !strings.Contains(s, `"discovery-challenger"`) {
		t.Errorf("expected discovery-challenger in upgraded roles.json:\n%s", s)
	}
	// Must preserve custom-agent
	if !strings.Contains(s, `"custom-agent"`) || !strings.Contains(s, `"My custom specialist"`) {
		t.Errorf("expected custom-agent preserved in upgraded roles.json:\n%s", s)
	}
	// Must update phase-discovery with challenger
	if !strings.Contains(s, `"challenger": "discovery-challenger"`) {
		t.Errorf("expected challenger mapping in phase-discovery:\n%s", s)
	}
}

func TestUpgradeExistingRolesJson_PreservesCustomChallengerAndDescription(t *testing.T) {
	root := generateKit(t)
	rolesPath := filepath.Join(root, ".sdd", "roles.json")

	// Custom description and custom challenger mapping
	customJSON := `{
  "schema": 1,
  "roles": {
    "discovery-challenger": {
      "skill": "custom-challenger-skill",
      "description": "User customized discovery challenger description",
      "model_tier": "frontier",
      "reasoning_effort": "high",
      "recommended_family": "claude-opus / gemini-pro / o1"
    }
  },
  "phases": {
    "phase-discovery": {
      "analyst": "codebase-analyst",
      "challenger": "my-custom-challenger"
    }
  }
}
`
	if err := os.WriteFile(rolesPath, []byte(customJSON), 0644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var rolesItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == ".sdd/roles.json" {
			rolesItem = &plan.Items[i]
			break
		}
	}
	if rolesItem == nil {
		t.Fatal("expected .sdd/roles.json in upgrade plan")
	}
	if rolesItem.Action != ActionUnchanged {
		t.Fatalf("expected ActionUnchanged when custom challenger already present, got %v", rolesItem.Action)
	}

	content, err := os.ReadFile(rolesPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(content)
	if !strings.Contains(s, "User customized discovery challenger description") {
		t.Errorf("expected custom description preserved:\n%s", s)
	}
	if !strings.Contains(s, `"challenger": "my-custom-challenger"`) {
		t.Errorf("expected custom challenger mapping preserved:\n%s", s)
	}
}

func TestUpgradeExistingRolesJson_MalformedAndUnsupportedSchema(t *testing.T) {
	root := generateKit(t)
	rolesPath := filepath.Join(root, ".sdd", "roles.json")

	// 1. Malformed JSON
	if err := os.WriteFile(rolesPath, []byte(`{ invalid json `), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := BuildPlan(root, Options{Now: fixedNow})
	if err == nil || !strings.Contains(err.Error(), "parsing .sdd/roles.json") {
		t.Fatalf("expected malformed JSON error for .sdd/roles.json, got: %v", err)
	}

	// 2. Unsupported schema
	if err := os.WriteFile(rolesPath, []byte(`{"schema": 99}`), 0644); err != nil {
		t.Fatal(err)
	}
	_, err = BuildPlan(root, Options{Now: fixedNow})
	if err == nil || !strings.Contains(err.Error(), "unsupported .sdd/roles.json schema") {
		t.Fatalf("expected unsupported schema error for .sdd/roles.json, got: %v", err)
	}
}

func TestUpgradeTECH_STACK(t *testing.T) {
	root := generateKit(t)
	// Simulate an older kit where TECH_STACK was recorded under an older template version
	manifestPath := filepath.Join(root, ".sdd", "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	oldManifest := strings.Replace(string(data), `"version": "`+templates.Version+`"`, `"version": "1.7.0"`, 1)
	if err := os.WriteFile(manifestPath, []byte(oldManifest), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Untouched TECH_STACK.md should be updated in place to 1.8.0 with §8.1 and §8.2
	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}
	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	updatedData, err := os.ReadFile(filepath.Join(root, "TECH_STACK.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(updatedData)
	if !strings.Contains(s, "### 8.1 Package and library dependencies") {
		t.Errorf("upgraded TECH_STACK.md missing Section 8.1")
	}
	if !strings.Contains(s, "### 8.2 Cross-project and service dependencies") {
		t.Errorf("upgraded TECH_STACK.md missing Section 8.2")
	}
	_ = rep
}

func TestUpgradeContractToV2(t *testing.T) {
	root := generateKit(t)

	// Put 1.9.0 contract in CLAUDE.md with a human custom section outside the block
	claudePath := filepath.Join(root, "CLAUDE.md")
	existingClaude, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	v190Claude := strings.Replace(string(existingClaude), "templates="+templates.Version, "templates=1.9.0", 1)
	v190Claude = strings.Replace(v190Claude, "Coordinator & Subagent Actions", "What the agent does", 1)
	v190Claude = strings.Replace(v190Claude, "Two-tier agent hierarchy & role dispatch", "Two-tier agent hierarchy", 1)
	humanNote := "\n\n## Custom User Guidelines\n- Always use deterministic timestamps.\n"
	v190Claude += humanNote

	if err := os.WriteFile(claudePath, []byte(v190Claude), 0o644); err != nil {
		t.Fatal(err)
	}

	inner, ok := block.Inner(v190Claude)
	if !ok {
		t.Fatal("failed to extract inner block from simulated 1.9.0 CLAUDE.md")
	}

	// Update manifest to simulate 1.9.0 templates with untouched CLAUDE.md
	manifestPath := filepath.Join(root, ".sdd", "manifest.json")
	man, ok, err := scaffold.ReadManifest(root)
	if err != nil || !ok {
		t.Fatalf("ReadManifest failed: %v", err)
	}
	man.Templates.Version = "1.9.0"
	for i := range man.Files {
		if man.Files[i].Path == "CLAUDE.md" {
			man.Files[i].SHA256 = sum(inner)
		}
	}
	manifestBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, append(manifestBytes, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	// Run sdd upgrade
	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	// Verify CLAUDE.md was upgraded in place
	upgradedBytes, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	upgradedStr := string(upgradedBytes)

	if !strings.Contains(upgradedStr, "templates="+templates.Version) {
		t.Errorf("expected CLAUDE.md to have templates=%s, got:\n%s", templates.Version, upgradedStr)
	}
	if !strings.Contains(upgradedStr, "Coordinator & Subagent Actions") {
		t.Errorf("expected CLAUDE.md to have Coordinator & Subagent Actions, got:\n%s", upgradedStr)
	}
	if !strings.Contains(upgradedStr, "Two-tier agent hierarchy & role dispatch") {
		t.Errorf("expected CLAUDE.md to have Two-tier agent hierarchy & role dispatch, got:\n%s", upgradedStr)
	}
	if !strings.Contains(upgradedStr, "## Custom User Guidelines") {
		t.Errorf("custom human text outside managed block was lost!\n%s", upgradedStr)
	}

	// Verify manifest was updated to templates.Version
	upgradedManifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(upgradedManifestBytes), `"version": "`+templates.Version+`"`) {
		t.Errorf("expected manifest to be updated to %s, got:\n%s", templates.Version, string(upgradedManifestBytes))
	}
	_ = rep
}

func TestUpgrade_RolesModelRouting(t *testing.T) {
	root := generateKit(t)
	rolesPath := filepath.Join(root, ".sdd", "roles.json")

	// Create legacy roles.json with:
	// - coordinator has user-customized model_tier ("advanced") and custom description
	// - spec-auditor has missing model_tier and reasoning_effort
	// - custom-worker is a non-canonical role
	legacyRolesJSON := `{
  "schema": 1,
  "roles": {
    "coordinator": {
      "skill": "coordinator",
      "description": "Custom user coordinator",
      "model_tier": "advanced"
    },
    "spec-auditor": {
      "skill": "spec-auditor",
      "description": "Standard spec auditor"
    },
    "custom-worker": {
      "skill": "custom-worker",
      "description": "Non-canonical worker"
    }
  },
  "phases": {}
}
`
	if err := os.WriteFile(rolesPath, []byte(legacyRolesJSON), 0644); err != nil {
		t.Fatal(err)
	}

	plan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatalf("BuildPlan failed: %v", err)
	}

	var rolesItem *Item
	for i := range plan.Items {
		if plan.Items[i].Path == ".sdd/roles.json" {
			rolesItem = &plan.Items[i]
			break
		}
	}
	if rolesItem == nil {
		t.Fatal("expected .sdd/roles.json in upgrade plan")
	}
	if rolesItem.Action != ActionUpdate {
		t.Fatalf("expected ActionUpdate for legacy roles with missing model routing, got %v", rolesItem.Action)
	}

	rep, err := Apply(plan, fixedNow.Add(time.Hour))
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}
	_ = rep

	// Read upgraded roles.json
	data, err := os.ReadFile(rolesPath)
	if err != nil {
		t.Fatal(err)
	}

	var upgradedCfg role.RoleConfig
	if err := json.Unmarshal(data, &upgradedCfg); err != nil {
		t.Fatalf("failed to parse upgraded roles.json: %v", err)
	}

	// 1. User override on coordinator model_tier ("advanced") is preserved!
	coord := upgradedCfg.Roles["coordinator"]
	if coord.ModelTier != "advanced" {
		t.Errorf("expected coordinator model_tier override 'advanced' preserved, got %q", coord.ModelTier)
	}
	if coord.Description != "Custom user coordinator" {
		t.Errorf("expected custom description preserved, got %q", coord.Description)
	}
	// Missing reasoning_effort on coordinator was backfilled
	if coord.ReasoningEffort != string(role.ReasoningMedium) {
		t.Errorf("expected coordinator reasoning_effort backfilled to 'medium', got %q", coord.ReasoningEffort)
	}

	// 2. spec-auditor had all routing fields backfilled
	spec := upgradedCfg.Roles["spec-auditor"]
	if spec.ModelTier != string(role.TierStandard) {
		t.Errorf("expected spec-auditor model_tier backfilled to 'standard', got %q", spec.ModelTier)
	}
	if spec.ReasoningEffort != string(role.ReasoningMedium) {
		t.Errorf("expected spec-auditor reasoning_effort backfilled to 'medium', got %q", spec.ReasoningEffort)
	}
	if !strings.Contains(spec.RecommendedFamily, "claude-sonnet") {
		t.Errorf("expected spec-auditor recommended_family backfilled, got %q", spec.RecommendedFamily)
	}

	// 3. custom-worker was preserved without forced routing
	customWorker := upgradedCfg.Roles["custom-worker"]
	if customWorker.Description != "Non-canonical worker" {
		t.Errorf("expected custom-worker preserved, got %+v", customWorker)
	}
	if customWorker.ModelTier != "" {
		t.Errorf("expected custom-worker model_tier to remain empty, got %q", customWorker.ModelTier)
	}
}

func TestUpgradeStackFallback(t *testing.T) {
	root := t.TempDir()
	set, err := templates.New("")
	if err != nil {
		t.Fatal(err)
	}
	det, _ := detect.Detect(root)
	a := scaffold.Answers{
		Project:   "pos",
		Mode:      scaffold.ModeBrownfield,
		Languages: []string{"java"},
		Build:     "./gradlew build",
		Test:      "./gradlew test",
		Agents:    []string{"claude"},
	}
	p, err := scaffold.BuildPlan(root, a, det, set, fixedNow, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Apply(p, fixedNow, ""); err != nil {
		t.Fatal(err)
	}

	// Simulate an older manifest version so upgrade regenerates CLAUDE.md.
	manifestPath := filepath.Join(root, ".sdd", "manifest.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	oldManifest := strings.Replace(string(raw), templates.Version, "2.12.0", 1)
	if err := os.WriteFile(manifestPath, []byte(oldManifest), 0o644); err != nil {
		t.Fatal(err)
	}

	upPlan, err := BuildPlan(root, Options{Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(upPlan, fixedNow); err != nil {
		t.Fatal(err)
	}
	claude, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(claude), "run tests twice with --rerun-tasks and compare") {
		t.Errorf("upgraded CLAUDE.md missing gradle determinism clause")
	}
	if strings.Contains(string(claude), "os.Root") {
		t.Errorf("upgraded CLAUDE.md unexpectedly contains os.Root")
	}
}

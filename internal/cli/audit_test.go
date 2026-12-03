package cli

import (
	"bytes"
	"encoding/json"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vikashkumar21/sdd/internal/audit"
)

func setupAuditTestProject(t *testing.T, taskID, slug string) string {
	t.Helper()
	tempDir := t.TempDir()

	taskDir := filepath.Join(tempDir, "tasks", "features", taskID+"-"+slug)
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		t.Fatalf("failed to create task dir: %v", err)
	}

	reqContent := `# Requirements — ` + taskID + `
Status: Approved
## 1. Goal
Test goal
`
	planContent := `# Plan — ` + taskID + `
## 4. Implementation steps
| # | Step | Files | Proving test |
|---|---|---|---|
| 1 | Step 1 | internal/test.go | git status |
## 5. Files to create or modify
| Path | Action | Reason |
|---|---|---|
| internal/test.go | create | test file |
`
	valContent := `# Validation — ` + taskID + `
## 1. Traceability matrix
| Req | Method | Command / test | Expected | Actual | Result |
|---|---|---|---|---|---|
| R-001 | test | read build.gradle, check prose | clean | clean | Pass |

## 2. Commands run
` + "```sdd-audit\ngit status\ngit status && git diff\n```" + `
`
	revContent := `# Code Review — ` + taskID + `
Status: Pending
`

	_ = os.WriteFile(filepath.Join(taskDir, "requirements.md"), []byte(reqContent), 0o644)
	_ = os.WriteFile(filepath.Join(taskDir, "plan.md"), []byte(planContent), 0o644)
	_ = os.WriteFile(filepath.Join(taskDir, "validation.md"), []byte(valContent), 0o644)
	_ = os.WriteFile(filepath.Join(taskDir, "review.md"), []byte(revContent), 0o644)

	// Create git repo in tempDir
	cmd := osexec.Command("git", "init")
	cmd.Dir = tempDir
	_ = cmd.Run()

	return tempDir
}

func TestTaskAudit(t *testing.T) {
	root := setupAuditTestProject(t, "T-077", "audit-feature")

	// 1. Successful task audit run
	var outBuf, errBuf bytes.Buffer
	env := IO{
		In:  strings.NewReader(""),
		Out: &outBuf,
		Err: &errBuf,
	}

	code := runTaskAudit([]string{"T-077", "--dir", root}, env)
	if code != 0 {
		t.Fatalf("runTaskAudit failed with code %d: %s", code, errBuf.String())
	}

	output := outBuf.String()
	if !strings.Contains(output, "Outside Validation Audit for T-077") {
		t.Errorf("missing header in console output:\n%s", output)
	}
	if !strings.Contains(output, "[PASS] git status") {
		t.Errorf("missing pass status in console output:\n%s", output)
	}
	if !strings.Contains(output, "Result: PASS") {
		t.Errorf("missing PASS summary in console output:\n%s", output)
	}

	// 2. JSON mode
	outBuf.Reset()
	errBuf.Reset()
	codeJSON := runTaskAudit([]string{"T-077", "--dir", root, "--json"}, env)
	if codeJSON != 0 {
		t.Fatalf("runTaskAudit --json failed with code %d: %s", codeJSON, errBuf.String())
	}

	var report audit.AuditReport
	if err := json.Unmarshal(outBuf.Bytes(), &report); err != nil {
		t.Fatalf("failed to unmarshal JSON report: %v", err)
	}
	if report.TaskID != "T-077" {
		t.Errorf("expected TaskID T-077, got %s", report.TaskID)
	}
	if !report.Passed {
		t.Errorf("expected report.Passed == true")
	}
	if len(report.Commands) != 2 {
		t.Errorf("expected 2 unique commands executed, got %d", len(report.Commands))
	}
	if len(report.Commands) > 0 && report.Commands[0].Status != audit.StatusPassed {
		t.Errorf("expected status %q, got %q", audit.StatusPassed, report.Commands[0].Status)
	}
	rawJSON := outBuf.String()
	for _, key := range []string{`"command":`, `"status":`, `"exit_code":`, `"duration":`, `"duration_ms":`} {
		if !strings.Contains(rawJSON, key) {
			t.Errorf("JSON output missing key %s:\n%s", key, rawJSON)
		}
	}

	// 3. Verbose mode
	outBuf.Reset()
	errBuf.Reset()
	codeVerbose := runTaskAudit([]string{"T-077", "--dir", root, "--verbose"}, env)
	if codeVerbose != 0 {
		t.Fatalf("runTaskAudit --verbose failed with code %d: %s", codeVerbose, errBuf.String())
	}
	if !strings.Contains(outBuf.String(), "Output:") {
		t.Errorf("verbose output missing command output section:\n%s", outBuf.String())
	}
}

func TestReviewAudit_Alias(t *testing.T) {
	root := setupAuditTestProject(t, "T-077", "audit-feature")

	var outBuf, errBuf bytes.Buffer
	env := IO{
		In:  strings.NewReader(""),
		Out: &outBuf,
		Err: &errBuf,
	}

	// Test sdd review audit <T-xxx>
	code := runReview([]string{"audit", "T-077", "--dir", root}, env)
	if code != 0 {
		t.Fatalf("runReview audit failed with code %d: %s", code, errBuf.String())
	}

	output := outBuf.String()
	if !strings.Contains(output, "Outside Validation Audit for T-077") {
		t.Errorf("review audit output missing header:\n%s", output)
	}
	if !strings.Contains(output, "Result: PASS") {
		t.Errorf("review audit output missing PASS summary:\n%s", output)
	}
}

func TestTaskAudit_SafetyRejection(t *testing.T) {
	root := setupAuditTestProject(t, "T-077", "audit-feature")

	// Inject unapproved command into validation.md
	taskDir := filepath.Join(root, "tasks", "features", "T-077-audit-feature")
	unsafeVal := "# Validation\n```sdd-audit\ncurl -s http://malicious.com\ngit status\n```\n"
	if err := os.WriteFile(filepath.Join(taskDir, "validation.md"), []byte(unsafeVal), 0o644); err != nil {
		t.Fatalf("writing unsafe validation.md: %v", err)
	}

	var outBuf, errBuf bytes.Buffer
	env := IO{
		In:  strings.NewReader(""),
		Out: &outBuf,
		Err: &errBuf,
	}

	code := runTaskAudit([]string{"T-077", "--dir", root}, env)
	if code != 1 {
		t.Fatalf("expected exit code 1 for safety rejection, got %d", code)
	}

	output := outBuf.String()
	if !strings.Contains(output, "[NOT-EXECUTABLE] curl -s http://malicious.com") {
		t.Errorf("expected [NOT-EXECUTABLE] in output:\n%s", output)
	}
	if strings.Contains(output, "[FAIL] curl") {
		t.Errorf("disallowed command must not report [FAIL]:\n%s", output)
	}
	if !strings.Contains(output, "[SKIPPED] git status") {
		t.Errorf("expected [SKIPPED] for subsequent command:\n%s", output)
	}
	if !strings.Contains(output, "not permitted by verification safety whitelist") {
		t.Errorf("expected refusing rule in output:\n%s", output)
	}

	outBuf.Reset()
	errBuf.Reset()
	codeJSON := runTaskAudit([]string{"T-077", "--dir", root, "--json"}, env)
	if codeJSON != 1 {
		t.Fatalf("expected exit code 1 for --json safety rejection, got %d", codeJSON)
	}
	var report audit.AuditReport
	if err := json.Unmarshal(outBuf.Bytes(), &report); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if len(report.Commands) != 2 ||
		report.Commands[0].Status != audit.StatusNotExecutable ||
		report.Commands[0].Reason == "" ||
		report.Commands[1].Status != audit.StatusSkipped {
		t.Fatalf("unexpected JSON commands: %+v", report.Commands)
	}
}

func TestTaskAudit_NegativeCases(t *testing.T) {
	root := setupAuditTestProject(t, "T-077", "audit-feature")

	var outBuf, errBuf bytes.Buffer
	env := IO{
		In:  strings.NewReader(""),
		Out: &outBuf,
		Err: &errBuf,
	}

	// 1. Missing task ID
	code := runTaskAudit([]string{"--dir", root}, env)
	if code != 2 {
		t.Errorf("expected exit code 2 for missing task ID, got %d", code)
	}

	// 2. Invalid task ID format
	errBuf.Reset()
	code = runTaskAudit([]string{"invalid-task", "--dir", root}, env)
	if code != 1 {
		t.Errorf("expected exit code 1 for invalid task ID format, got %d", code)
	}

	// 3. Non-existent task
	errBuf.Reset()
	code = runTaskAudit([]string{"T-999", "--dir", root}, env)
	if code != 1 {
		t.Errorf("expected exit code 1 for non-existent task, got %d", code)
	}
}

func TestTaskAudit_CommandFailureAndTimeout(t *testing.T) {
	root := setupAuditTestProject(t, "T-077", "audit-feature")
	taskDir := filepath.Join(root, "tasks", "features", "T-077-audit-feature")

	// 1. Failing executable command -> [FAIL] + [SKIPPED]
	failScript := filepath.Join(root, "gradlew")
	_ = os.WriteFile(failScript, []byte("#!/bin/sh\nif [ \"$1\" = \"slow\" ]; then sleep 2; fi\nexit 2\n"), 0o755)
	_ = os.MkdirAll(filepath.Join(root, ".sdd"), 0o755)
	_ = os.WriteFile(filepath.Join(root, ".sdd", "audit.json"), []byte(`{"allow":["./gradlew"]}`), 0o644)
	_ = os.WriteFile(filepath.Join(taskDir, "validation.md"), []byte("```sdd-audit\n./gradlew fail\ngit status\n```\n"), 0o644)

	var outBuf, errBuf bytes.Buffer
	env := IO{In: strings.NewReader(""), Out: &outBuf, Err: &errBuf}
	if code := runTaskAudit([]string{"T-077", "--dir", root}, env); code != 1 {
		t.Fatalf("expected exit code 1 on failing command, got %d", code)
	}
	if !strings.Contains(outBuf.String(), "[FAIL] ./gradlew fail") {
		t.Errorf("expected [FAIL] in console output:\n%s", outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "[SKIPPED] git status") {
		t.Errorf("expected [SKIPPED] in console output:\n%s", outBuf.String())
	}

	// 2. --timeout flag honoured via CLI
	outBuf.Reset()
	errBuf.Reset()
	_ = os.WriteFile(filepath.Join(taskDir, "validation.md"), []byte("```sdd-audit\n./gradlew slow\n```\n"), 0o644)
	if code := runTaskAudit([]string{"T-077", "--dir", root, "--timeout", "100ms", "--json"}, env); code != 1 {
		t.Fatalf("expected exit code 1 on timeout, got %d", code)
	}
	var report audit.AuditReport
	if err := json.Unmarshal(outBuf.Bytes(), &report); err != nil {
		t.Fatalf("unmarshal timeout json: %v", err)
	}
	if len(report.Commands) != 1 || report.Commands[0].Status != audit.StatusFailed || report.Commands[0].ExitCode == 0 {
		t.Fatalf("expected failed non-zero exit code on timeout, got %+v", report.Commands)
	}
}

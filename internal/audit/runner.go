package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/vikashkumar21/sdd/internal/scaffold"
)

// Command execution status values reported in CommandAudit.Status.
const (
	StatusPassed        = "passed"
	StatusFailed        = "failed"
	StatusNotExecutable = "not-executable"
	StatusSkipped       = "skipped"
)

// AuditConfig holds project-level audit configuration loaded from .sdd/audit.json.
type AuditConfig struct {
	Allow []string `json:"allow"`
}

// AuditOpts configures the outside verification audit runner.
type AuditOpts struct {
	Verbose bool          `json:"verbose"`
	Timeout time.Duration `json:"timeout"`
}

// CommandAudit records the execution metrics of a single verification command.
type CommandAudit struct {
	Command    string        `json:"command"`
	Status     string        `json:"status"`
	Passed     bool          `json:"passed"`
	ExitCode   int           `json:"exit_code"`
	Duration   time.Duration `json:"duration"`
	DurationMs int64         `json:"duration_ms"`
	Reason     string        `json:"reason,omitempty"`
	Output     string        `json:"output,omitempty"`
	Error      string        `json:"error,omitempty"`
}

// AuditReport aggregates the overall outside verification audit outcome.
type AuditReport struct {
	TaskID    string         `json:"task_id"`
	Passed    bool           `json:"passed"`
	Commands  []CommandAudit `json:"commands"`
	TotalTime time.Duration  `json:"total_time"`
}

var permittedPrefixes = []string{
	"go test",
	"go vet",
	"make",
	"sdd check",
	"./bin/sdd check",
	"bin/sdd check",
	"sdd status",
	"./bin/sdd status",
	"bin/sdd status",
	"git grep",
	"git diff",
	"git status",
}

var forbiddenShellChars = []string{">", "<", "|", ";", "$", "(", ")", "&", "`"}

// LoadAuditConfig reads optional .sdd/audit.json using confined root reads.
func LoadAuditConfig(root string) (AuditConfig, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return AuditConfig{}, fmt.Errorf("open root: %w", err)
	}
	defer func() { _ = r.Close() }()

	data, err := r.ReadFile(".sdd/audit.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AuditConfig{}, nil
		}
		return AuditConfig{}, fmt.Errorf("read .sdd/audit.json: %w", err)
	}

	var cfg AuditConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return AuditConfig{}, fmt.Errorf("parse .sdd/audit.json: %w", err)
	}

	cleaned := make([]string, 0, len(cfg.Allow))
	for _, entry := range cfg.Allow {
		if strings.ContainsAny(entry, "\r\n") {
			return AuditConfig{}, fmt.Errorf("invalid allow entry %q in .sdd/audit.json: contains newline", entry)
		}
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			return AuditConfig{}, errors.New("invalid allow entry in .sdd/audit.json: empty entry")
		}
		for _, ch := range forbiddenShellChars {
			if strings.Contains(trimmed, ch) {
				return AuditConfig{}, fmt.Errorf("invalid allow entry %q in .sdd/audit.json: contains forbidden character %q", entry, ch)
			}
		}
		cleaned = append(cleaned, trimmed)
	}
	cfg.Allow = cleaned
	return cfg, nil
}

// StackDefaultPrefixes returns default allowed command prefixes for a project stack.
func StackDefaultPrefixes(stackID string) []string {
	switch strings.ToLower(strings.TrimSpace(stackID)) {
	case "gradle":
		return []string{"./gradlew", "gradle"}
	case "maven":
		return []string{"./mvnw", "mvn"}
	case "npm":
		return []string{"npm test", "npm run"}
	default:
		return nil
	}
}

// IsCommandSafe validates whether a command adheres to the default verification safety whitelist.
func IsCommandSafe(cmdStr string) (bool, string) {
	return IsCommandSafeWithPrefixes(cmdStr, nil)
}

// IsCommandSafeWithPrefixes validates a command against shell safety rules and permitted + extra prefixes.
func IsCommandSafeWithPrefixes(cmdStr string, extraPrefixes []string) (bool, string) {
	trimmed := strings.TrimSpace(cmdStr)
	if trimmed == "" {
		return false, "empty command"
	}

	// Reject shell redirection, backgrounding, pipes, semicolons, and backticks (SEC-002)
	for _, forbidden := range forbiddenShellChars {
		if strings.Contains(trimmed, forbidden) {
			return false, fmt.Sprintf("contains unapproved shell character %q", forbidden)
		}
	}

	parts := strings.Fields(trimmed)
	if len(parts) == 0 {
		return false, "empty command"
	}

	// Reject dangerous flags known to execute external binaries or write arbitrary paths (SEC-003)
	for _, arg := range parts[1:] {
		lower := strings.ToLower(arg)
		if lower == "-exec" || strings.HasPrefix(lower, "-exec=") ||
			lower == "--output" || strings.HasPrefix(lower, "--output=") ||
			lower == "--ext-diff" || strings.HasPrefix(lower, "--ext-diff=") ||
			lower == "--eval" || strings.HasPrefix(lower, "--eval=") {
			return false, fmt.Sprintf("flag %q is not permitted by verification safety whitelist", arg)
		}

		if parts[0] == "make" {
			// Disallow make flags that change directories or load external Makefiles
			if lower == "-f" || strings.HasPrefix(lower, "-f=") ||
				lower == "-c" || strings.HasPrefix(lower, "-c=") ||
				lower == "--file" || strings.HasPrefix(lower, "--file=") ||
				lower == "--directory" || strings.HasPrefix(lower, "--directory=") {
				return false, fmt.Sprintf("make flag %q is not permitted by verification safety whitelist", arg)
			}
		}
	}

	for _, prefix := range permittedPrefixes {
		if trimmed == prefix || strings.HasPrefix(trimmed, prefix+" ") {
			return true, ""
		}
	}
	for _, prefix := range extraPrefixes {
		p := strings.TrimSpace(prefix)
		if p != "" && (trimmed == p || strings.HasPrefix(trimmed, p+" ")) {
			return true, ""
		}
	}

	return false, fmt.Sprintf("command %q not permitted by verification safety whitelist", trimmed)
}

// ExtractValidationCommands extracts executable verification commands exclusively
// from properly closed ```sdd-audit fenced blocks in validation.md.
func ExtractValidationCommands(validationContent string) []string {
	var commands []string
	seen := make(map[string]bool)

	normalized := strings.ReplaceAll(validationContent, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	inAuditFence := false
	inOtherFence := false
	var blockLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case !inAuditFence && !inOtherFence:
			if trimmed == "```sdd-audit" {
				inAuditFence = true
				blockLines = nil
			} else if strings.HasPrefix(trimmed, "```") {
				inOtherFence = true
			}
		case inOtherFence:
			if trimmed == "```" {
				inOtherFence = false
			}
		case inAuditFence:
			if trimmed == "```" {
				for _, rawLine := range blockLines {
					lineTrimmed := strings.TrimSpace(rawLine)
					if lineTrimmed == "" || strings.HasPrefix(lineTrimmed, "#") {
						continue
					}
					for _, sub := range strings.Split(lineTrimmed, "&&") {
						norm := strings.TrimSpace(sub)
						if norm == "" {
							continue
						}
						if !seen[norm] {
							seen[norm] = true
							commands = append(commands, norm)
						}
					}
				}
				inAuditFence = false
				blockLines = nil
			} else {
				blockLines = append(blockLines, line)
			}
		}
	}

	return commands
}

// RunAudit parses validation.md for taskID and executes verification commands mechanically.
func RunAudit(ctx context.Context, root, taskID string, opts AuditOpts) (*AuditReport, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	normTaskID := strings.ToUpper(strings.TrimSpace(taskID))
	if !taskIDPattern.MatchString(normTaskID) {
		return nil, fmt.Errorf("invalid task ID format %q (expected format like T-001)", taskID)
	}

	taskRelDir, _, err := findTaskDirectory(root, normTaskID)
	if err != nil {
		return nil, err
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 2 * time.Minute
	}

	taskDirAbs := filepath.Join(root, filepath.FromSlash(taskRelDir))
	valContent := readDoc(taskDirAbs, "validation.md")
	if strings.TrimSpace(valContent) == "" {
		return nil, fmt.Errorf("validation.md not found or empty in %s", taskRelDir)
	}

	cfg, err := LoadAuditConfig(root)
	if err != nil {
		return nil, err
	}

	var extraPrefixes []string
	manifest, hasManifest, mErr := scaffold.ReadManifest(root)
	if mErr != nil {
		return nil, fmt.Errorf("read manifest: %w", mErr)
	}
	if hasManifest {
		extraPrefixes = append(extraPrefixes, StackDefaultPrefixes(scaffold.ResolveStack(manifest.Answers))...)
	}
	extraPrefixes = append(extraPrefixes, cfg.Allow...)

	commands := ExtractValidationCommands(valContent)
	if len(commands) == 0 {
		return nil, fmt.Errorf("no ```sdd-audit``` command block found in %s/validation.md", taskRelDir)
	}

	report := &AuditReport{
		TaskID:   normTaskID,
		Passed:   true,
		Commands: make([]CommandAudit, 0, len(commands)),
	}

	startTotal := time.Now()

	for i, cmdStr := range commands {
		cmdAudit := CommandAudit{
			Command: cmdStr,
		}

		safe, reason := IsCommandSafeWithPrefixes(cmdStr, extraPrefixes)
		if !safe {
			cmdAudit.Status = StatusNotExecutable
			cmdAudit.Passed = false
			cmdAudit.ExitCode = 126
			cmdAudit.Reason = reason
			cmdAudit.Error = fmt.Sprintf("safety violation: %s", reason)
			report.Commands = append(report.Commands, cmdAudit)
			report.Passed = false
			for _, rem := range commands[i+1:] {
				report.Commands = append(report.Commands, CommandAudit{
					Command: rem,
					Status:  StatusSkipped,
				})
			}
			break
		}

		parts := strings.Fields(cmdStr)
		if len(parts) == 0 {
			continue
		}

		cmdCtx, cancel := context.WithTimeout(ctx, timeout)
		cmd := exec.CommandContext(cmdCtx, parts[0], parts[1:]...)
		cmd.Dir = root

		var outBuf bytes.Buffer
		cmd.Stdout = &outBuf
		cmd.Stderr = &outBuf

		cmdStart := time.Now()
		runErr := cmd.Run()
		cmdAudit.Duration = time.Since(cmdStart)
		cmdAudit.DurationMs = cmdAudit.Duration.Milliseconds()
		cancel()

		cmdAudit.Output = outBuf.String()
		if runErr != nil {
			cmdAudit.Status = StatusFailed
			cmdAudit.Passed = false
			var exitErr *exec.ExitError
			if errors.As(runErr, &exitErr) {
				cmdAudit.ExitCode = exitErr.ExitCode()
			} else {
				cmdAudit.ExitCode = 1
			}
			cmdAudit.Error = runErr.Error()
			report.Passed = false
		} else {
			cmdAudit.Status = StatusPassed
			cmdAudit.Passed = true
			cmdAudit.ExitCode = 0
		}

		if !opts.Verbose && len(cmdAudit.Output) > 1024 {
			// In non-verbose mode truncate output to keep report clean
			cmdAudit.Output = cmdAudit.Output[:1024] + "\n... (truncated)"
		}

		report.Commands = append(report.Commands, cmdAudit)

		if !cmdAudit.Passed {
			for _, rem := range commands[i+1:] {
				report.Commands = append(report.Commands, CommandAudit{
					Command: rem,
					Status:  StatusSkipped,
				})
			}
			break
		}
	}

	report.TotalTime = time.Since(startTotal)
	return report, nil
}

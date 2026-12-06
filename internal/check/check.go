// Package check verifies, mechanically, that a project's spec-driven kit is
// internally consistent: required files exist, agent contracts match, every
// decision and task reference resolves, tables and code fences are intact,
// and task statuses agree with the feature folders.
package check

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/vikashkumar21/sdd/internal/block"
	"github.com/vikashkumar21/sdd/internal/context"
	"github.com/vikashkumar21/sdd/internal/deconflict"
	"github.com/vikashkumar21/sdd/internal/doc"
	"github.com/vikashkumar21/sdd/internal/markdown"
	"github.com/vikashkumar21/sdd/internal/roadmap"
	"github.com/vikashkumar21/sdd/internal/scaffold"
	"github.com/vikashkumar21/sdd/internal/suppress"
	"github.com/vikashkumar21/sdd/internal/worktree"
)

// Severity of a finding.
type Severity string

// Severities, from most to least serious.
const (
	Error Severity = "ERROR"
	Warn  Severity = "WARN"
	Info  Severity = "INFO"
)

// Finding is one problem (or note) found by Run.
type Finding struct {
	Severity       Severity `json:"severity"`
	File           string   `json:"file"`
	Line           int      `json:"line,omitempty"` // 0 when not applicable
	Message        string   `json:"message"`
	Rule           string   `json:"rule,omitempty"`
	Suppressed     bool     `json:"suppressed,omitempty"`
	SuppressReason string   `json:"suppress_reason,omitempty"`
}

// Summary provides aggregate counts by severity.
type Summary struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Notes    int `json:"notes"`
}

// JSONReport is the machine-readable output structure for sdd check.
type JSONReport struct {
	Valid    bool      `json:"valid"`
	Summary  Summary   `json:"summary"`
	Findings []Finding `json:"findings"`
}

// Report is the result of Run.
type Report struct {
	Findings     []Finding
	StaleWaivers []suppress.Entry
}

// Count returns how many findings have the given severity.
func (r Report) Count(s Severity) int {
	n := 0
	for _, f := range r.Findings {
		if f.Severity == s {
			n++
		}
	}
	return n
}

// Failed reports whether the check should fail: any error, or any warning in
// strict mode.
func (r Report) Failed(strict bool) bool {
	return r.Count(Error) > 0 || (strict && r.Count(Warn) > 0)
}

// JSON renders the report as indented, machine-readable JSON.
func (r Report) JSON(strict bool) ([]byte, error) {
	findings := r.Findings
	if findings == nil {
		findings = []Finding{}
	}
	jr := JSONReport{
		Valid: !r.Failed(strict),
		Summary: Summary{
			Errors:   r.Count(Error),
			Warnings: r.Count(Warn),
			Notes:    r.Count(Info),
		},
		Findings: findings,
	}
	return json.MarshalIndent(jr, "", "  ")
}

var (
	decisionRowRe      = regexp.MustCompile(`(?m)^\|\s*(D-\d{3})\s*\|`)
	decisionRefRe      = regexp.MustCompile(`\bD-\d{3}\b`)
	taskRefRe          = regexp.MustCompile(`\bT-\d{3}\b`)
	featureDirRe       = regexp.MustCompile(`^(T-\d{3})-[a-z0-9]+(?:-[a-z0-9]+)*$`)
	feedbackRe         = regexp.MustCompile(`(?m)^##\s+.*Human feedback rules`)
	approvalRe         = regexp.MustCompile(`Approved by:\s*_{3,}`)
	factHdrRe          = regexp.MustCompile(`(?i)^\|\s*Date\s*\|\s*Fact\s*\|\s*Source\s*\|\s*Re-verify at\s*\|`)
	milestoneRefRe     = regexp.MustCompile(`\bM\d+\b`)
	statusHeaderRe     = regexp.MustCompile(`(?m)^Status:\s*([^\r\n]+)`)
	crossDepHdrRe      = regexp.MustCompile(`(?i)^###\s*8\.2\s+Cross-project and service dependencies`)
	crossDepTableHdrRe = regexp.MustCompile(`(?i)^\|\s*Name\s*\|\s*Repo\s*(?:/\s*URL)?\s*\|\s*Direction\s*\|\s*Contract\s*(?:/\s*Version)?\s*\|\s*Owner\s*\|\s*Decision\s*\|\s*Status\s*\|`)
)

var validDirections = map[string]bool{
	"":                   true,
	"-":                  true,
	"n/a":                true,
	"(none)":             true,
	"none":               true,
	"inbound":            true,
	"outbound":           true,
	"bidirectional":      true,
	"inbound / outbound": true,
	"inbound/outbound":   true,
	"producer":           true,
	"consumer":           true,
}

var validDepStatuses = map[string]bool{
	"":           true,
	"-":          true,
	"n/a":        true,
	"(none)":     true,
	"approved":   true,
	"proposed":   true,
	"deprecated": true,
	"active":     true,
	"draft":      true,
	"retired":    true,
}

var coreDocs = []string{"MISSION.md", "TECH_STACK.md", "ROADMAP.md", "SKILLS.md"}

// Run checks the project at root. It only reads.
func Run(root string) (Report, error) {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return Report{}, fmt.Errorf("check: %s is not a readable directory", root)
	}
	c := &checker{root: root, texts: map[string]string{}}
	c.run()

	// Load suppressions and apply them
	var staleWaivers []suppress.Entry
	suppManifest, hasSupp, suppErr := suppress.Load(root)
	if suppErr != nil {
		c.add(Error, suppress.SuppressionsFile, 0, "suppress-syntax", "invalid suppressions manifest: %v", suppErr)
	} else if hasSupp && len(suppManifest.Suppressions) > 0 {
		matcher := suppress.NewMatcher(suppManifest)
		for i := range c.findings {
			f := &c.findings[i]
			if entry, ok := matcher.Match(f.File, f.Rule); ok {
				f.Suppressed = true
				f.SuppressReason = entry.Reason
				f.Severity = Info
				f.Message = fmt.Sprintf("%s (suppressed: %s)", f.Message, entry.Reason)
			}
		}
		staleWaivers = matcher.Stale()
		for _, stale := range staleWaivers {
			c.add(Info, suppress.SuppressionsFile, 0, "stale-waiver", "stale waiver for %s (%s) is no longer triggered", stale.File, stale.Rule)
		}
	}

	sort.SliceStable(c.findings, func(i, j int) bool {
		a, b := c.findings[i], c.findings[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Message < b.Message
	})
	return Report{Findings: c.findings, StaleWaivers: staleWaivers}, nil
}

type checker struct {
	root         string
	texts        map[string]string // slash-relative path -> content (CRLF normalised)
	findings     []Finding
	taskStatuses map[string]string // normalized task ID -> status kind
}

func (c *checker) add(sev Severity, file string, line int, rule string, format string, args ...any) {
	c.findings = append(c.findings, Finding{
		Severity: sev,
		File:     file,
		Line:     line,
		Rule:     rule,
		Message:  fmt.Sprintf(format, args...),
	})
}

func (c *checker) load(rel string) (string, bool) {
	if t, ok := c.texts[rel]; ok {
		return t, true
	}
	data, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(rel)))
	if err != nil {
		return "", false
	}
	t := strings.ReplaceAll(string(data), "\r\n", "\n")
	c.texts[rel] = t
	return t, true
}

func (c *checker) run() {
	manifest, hasManifest, mErr := scaffold.ReadManifest(c.root)
	agents := []string{"CLAUDE.md", "GEMINI.md"}
	switch {
	case mErr != nil:
		c.add(Error, scaffold.ManifestPath, 0, "manifest-syntax", "%v", mErr)
	case hasManifest:
		if manifest.Schema != 1 {
			c.add(Error, scaffold.ManifestPath, 0, "manifest-schema", "unsupported manifest schema %d (this sdd understands 1)", manifest.Schema)
		}
		agents = nil
		for _, id := range manifest.Answers.Agents {
			agents = append(agents, scaffold.AgentFile(id))
		}
	}

	c.requireFiles(agents)
	c.checkReadme()
	c.checkRAGIgnore()
	docs := c.markdownFiles()
	for _, rel := range docs {
		text, ok := c.load(rel)
		if !ok {
			continue
		}
		c.checkFences(rel, text)
		c.checkTables(rel, text)
		c.checkMermaid(rel, text)
		c.checkLifecycle(rel, text)
		c.checkPathHygiene(rel, text)
		c.checkCitationHygiene(rel, text)
	}
	c.checkReferences(docs)
	c.checkParity(agents)
	c.checkSkills()
	c.checkTodos(append(append([]string{}, coreDocs...), agents...))
	tasks := c.checkRoadmap()
	c.checkFeatures(tasks)
	c.checkVerifiedFactsExpiry(tasks)
	c.checkTechStackDependencies()
	if hasManifest && mErr == nil {
		c.checkManifestDrift(manifest)
		c.checkContractStack(agents, manifest)
	}
	c.checkOptionalAgents(agents)
	c.checkContextManifest()
	c.checkPermissions()
	c.checkAgentSkills()
	c.checkRoles()
	c.checkCoordinatorTierDispatch(agents)
	c.checkWorktrees(tasks)
	c.checkPassportConsistency(tasks)
}

func (c *checker) checkContractStack(agents []string, m scaffold.Manifest) {
	stackID := scaffold.ResolveStack(m.Answers)
	hasLang := map[string]bool{}
	for _, l := range m.Answers.Languages {
		hasLang[strings.ToLower(strings.TrimSpace(l))] = true
	}
	foreignByStack := []struct {
		stack  string
		lang   string
		tokens []string
	}{
		{"go", "go", []string{"-race", "-count=2", "os.Root", "standard library purity"}},
		{"gradle", "java", []string{"--rerun-tasks", "./gradlew"}},
		{"maven", "java", []string{"mvn test", "./mvnw"}},
		{"npm", "typescript", []string{"npm test"}},
	}
	var forbidden []string
	for _, entry := range foreignByStack {
		if entry.stack == stackID {
			continue
		}
		if hasLang[entry.lang] || (entry.stack == "npm" && hasLang["javascript"]) {
			continue
		}
		forbidden = append(forbidden, entry.tokens...)
	}
	for _, rel := range agents {
		text, ok := c.load(rel)
		if !ok {
			continue
		}
		inner, ok := block.Inner(text)
		if !ok {
			continue
		}
		startLine := 1
		if idx := strings.Index(text, inner); idx > 0 {
			startLine = 1 + strings.Count(text[:idx], "\n")
		}
		for i, line := range strings.Split(inner, "\n") {
			for _, tok := range forbidden {
				if strings.Contains(line, tok) {
					c.add(Error, rel, startLine+i, "contract-stack-mismatch",
						"contract for stack %q references foreign-stack tool %q", stackID, tok)
				}
			}
		}
	}
}

func (c *checker) checkWorktrees(tasks []roadmap.Task) {
	reg, err := worktree.ReadRegistry(c.root)
	if err != nil {
		c.add(Error, worktree.RegistryRelPath, 0, "worktree-syntax", "%v", err)
		return
	}
	if len(reg.Worktrees) == 0 {
		return
	}

	taskMap := map[string]bool{}
	for _, t := range tasks {
		taskMap[strings.ToUpper(t.ID)] = true
	}

	for _, wt := range reg.Worktrees {
		if !worktree.IsValidBranch(wt.Branch) {
			c.add(Warn, worktree.RegistryRelPath, 0, "worktree-branch", "worktree branch %q for %s does not follow standard naming (<typology>/<taskID>-<slug>)", wt.Branch, wt.TaskID)
		}
		if len(tasks) > 0 && !taskMap[strings.ToUpper(wt.TaskID)] {
			c.add(Error, worktree.RegistryRelPath, 0, "worktree-registry", "worktree entry for %s has no corresponding task in ROADMAP.md", wt.TaskID)
		}
	}
}

func (c *checker) checkPermissions() {
	claudePath := filepath.Join(c.root, ".claude", "settings.json")
	if data, err := os.ReadFile(claudePath); err == nil {
		var obj map[string]any
		if err := json.Unmarshal(data, &obj); err != nil {
			c.add(Error, ".claude/settings.json", 0, "permissions-syntax", "invalid JSON in Claude settings: %v", err)
		}
	}
}

func (c *checker) checkContextManifest() {
	m, ok, err := context.ReadManifest(c.root)
	if !ok {
		return
	}
	if err != nil {
		c.add(Error, context.ManifestPath, 0, "context-syntax", "%v", err)
		return
	}
	for _, entry := range m.Entries {
		if entry.Path == "" {
			c.add(Error, context.ManifestPath, 0, "context-entry", "entry %s has empty path", entry.ID)
			continue
		}
		path := filepath.Join(c.root, filepath.FromSlash(entry.Path))
		if _, err := os.Stat(path); err != nil {
			c.add(Error, context.ManifestPath, 0, "context-missing", "staged context file %s does not exist: %s", entry.ID, entry.Path)
		}
	}
}

func (c *checker) requireFiles(agents []string) {
	required := append(append([]string{}, agents...), coreDocs...)
	for _, rel := range required {
		if _, ok := c.load(rel); !ok {
			c.add(Error, rel, 0, "required-file", "required file is missing (run `sdd init`, or restore it)")
		}
	}
	// Verify task feature templates: check tasks/features/_templates/ first, fallback to features/_templates/
	baseDir := "tasks/features/_templates"
	if _, ok := c.load("tasks/features/_templates/plan.md"); !ok {
		if _, legacyOk := c.load("features/_templates/plan.md"); legacyOk {
			baseDir = "features/_templates"
		}
	}
	for _, f := range []string{"requirements.md", "plan.md", "validation.md"} {
		rel := baseDir + "/" + f
		if _, ok := c.load(rel); !ok {
			c.add(Error, rel, 0, "required-file", "required file is missing (run `sdd init`, or restore it)")
		}
	}
}

func (c *checker) checkReadme() {
	if _, ok := c.load("README.md"); !ok {
		c.add(Warn, "README.md", 0, "required-file", "README.md is missing")
	}
}

func (c *checker) checkRAGIgnore() {
	ragignorePath := filepath.Join(c.root, ".ragignore")
	if _, err := os.Stat(ragignorePath); os.IsNotExist(err) {
		c.add(Warn, ".ragignore", 0, "ragignore-missing", "missing root .ragignore file; run sdd upgrade or create one for RAG filtering")
	}
}

func (c *checker) checkOptionalAgents(required []string) {
	have := map[string]bool{}
	for _, r := range required {
		have[r] = true
	}
	if _, ok := c.load("AGENTS.md"); !ok && !have["AGENTS.md"] {
		c.add(Info, "AGENTS.md", 0, "optional-file", "AGENTS.md is not present (optional unless the manifest lists it)")
	}
}

// markdownFiles returns the root-level .md files and every .md file under
// features/ except the templates, in sorted order.
func (c *checker) markdownFiles() []string {
	var out []string
	entries, err := os.ReadDir(c.root)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
				out = append(out, e.Name())
			}
		}
	}
	scanDirs := []string{
		filepath.Join("tasks", "features"),
		filepath.Join("tasks", "bugfixes"),
		filepath.Join("tasks", "hotfixes"),
		filepath.Join("tasks", "spikes"),
		"features", "bugfixes", "hotfixes", "spikes",
		"docs",
	}
	for _, dName := range scanDirs {
		dirPath := filepath.Join(c.root, dName)
		_ = filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, rerr := filepath.Rel(c.root, path)
			if rerr != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() && strings.HasSuffix(rel, "/_templates") {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(rel, ".md") {
				out = append(out, rel)
			}
			return nil
		})
	}
	sort.Strings(out)
	return out
}

func (c *checker) checkFences(rel, text string) {
	for _, f := range markdown.CheckFences(text) {
		c.add(Error, rel, f.Line, "code-fence", "unbalanced code fence: %s", f.Message)
	}
}

func (c *checker) checkTables(rel, text string) {
	tables := markdown.ExtractTables(text)
	for _, t := range tables {
		want := t.Header.Columns
		for _, r := range t.Rows {
			if r.Columns != want {
				c.add(Error, rel, r.LineNo, "table-format", "table row has %d columns, header has %d (pipes mismatch or unescaped literal pipe)", r.Columns, want)
			}
		}
	}
}

func (c *checker) checkMermaid(rel, text string) {
	for _, f := range markdown.CheckMermaid(text) {
		c.add(Error, rel, f.Line, f.Rule, "%s", f.Message)
	}
}

func (c *checker) checkLifecycle(rel, text string) {
	meta, hasFM, isLife, _, err := doc.ParseFrontmatter([]byte(text))
	if err != nil {
		c.add(Warn, rel, 0, "lifecycle-syntax", "malformed frontmatter: %v", err)
		return
	}
	if !hasFM || !isLife {
		return
	}

	rootHandle, rerr := os.OpenRoot(c.root)
	if rerr != nil {
		c.add(Error, rel, 0, "lifecycle-root", "cannot open project root: %v", rerr)
		return
	}
	defer func() { _ = rootHandle.Close() }()

	fileExists := func(target string) bool {
		clean := filepath.Clean(filepath.FromSlash(strings.TrimSpace(target)))
		if !filepath.IsLocal(clean) {
			return false
		}
		_, err := rootHandle.Stat(clean)
		return err == nil
	}

	errs := doc.ValidateLifecycle(meta, rel, fileExists)
	for _, e := range errs {
		c.add(Warn, rel, 0, e.Rule, "%s", e.Message)
	}
}

func (c *checker) checkReferences(docs []string) {
	decisions := map[string]bool{}
	if t, ok := c.load("TECH_STACK.md"); ok {
		for _, m := range decisionRowRe.FindAllStringSubmatch(t, -1) {
			decisions[m[1]] = true
		}
	}
	tasks := map[string]bool{}
	if t, ok := c.load("ROADMAP.md"); ok {
		for _, task := range roadmap.Parse(t) {
			tasks[task.ID] = true
			tasks[strings.SplitN(task.ID, ".", 2)[0]] = true
		}
	}
	_, haveStack := c.load("TECH_STACK.md")
	_, haveRoad := c.load("ROADMAP.md")
	reportedD, reportedT := map[string]bool{}, map[string]bool{}
	for _, rel := range docs {
		text, ok := c.load(rel)
		if !ok {
			continue
		}
		inCrossDepTable := false
		for i, line := range strings.Split(text, "\n") {
			trimmed := strings.TrimSpace(line)
			if rel == "TECH_STACK.md" {
				if crossDepHdrRe.MatchString(trimmed) {
					inCrossDepTable = true
					continue
				}
				if inCrossDepTable {
					if strings.HasPrefix(trimmed, "#") {
						inCrossDepTable = false
					} else if strings.HasPrefix(trimmed, "|") {
						// Delegated to checkTechStackDependencies to provide specialized techstack-dep-decision rule
						continue
					}
				}
			}
			if haveStack {
				for _, id := range decisionRefRe.FindAllString(line, -1) {
					if !decisions[id] && !reportedD[id] {
						reportedD[id] = true
						c.add(Error, rel, i+1, "unresolved-decision", "%s is referenced but has no row in the Decision register (TECH_STACK.md)", id)
					}
				}
			}
			if haveRoad {
				for _, id := range taskRefRe.FindAllString(line, -1) {
					if !tasks[id] && !reportedT[id] {
						reportedT[id] = true
						c.add(Error, rel, i+1, "unresolved-task", "%s is referenced but has no task row in ROADMAP.md", id)
					}
				}
			}
		}
	}
}

// contractText returns the text that must be identical across agent files:
// the managed block when there is one, otherwise everything after the title
// line (for kits written before managed blocks existed).
func contractText(content string) string {
	text, ok := block.Inner(content)
	if !ok {
		if i := strings.Index(content, "\n"); i >= 0 {
			text = content[i+1:]
		}
	}
	lines := strings.Split(text, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \r\t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

func (c *checker) checkParity(required []string) {
	seen := map[string]bool{}
	var files []string
	for _, f := range append(append([]string{}, required...), "CLAUDE.md", "GEMINI.md", "AGENTS.md") {
		if seen[f] {
			continue
		}
		seen[f] = true
		if _, ok := c.load(f); ok {
			files = append(files, f)
		}
	}
	if len(files) < 2 {
		return
	}
	base, _ := c.load(files[0])
	baseText := contractText(base)
	for _, f := range files[1:] {
		other, _ := c.load(f)
		otherText := contractText(other)
		if otherText == baseText {
			continue
		}
		a, b := strings.Split(baseText, "\n"), strings.Split(otherText, "\n")
		line := 0
		for line < len(a) && line < len(b) && a[line] == b[line] {
			line++
		}
		c.add(Error, f, line+1, "contract-parity", "agent contract differs from %s (first difference at contract line %d); the rules must be identical in every agent file", files[0], line+1)
	}
}

func (c *checker) checkSkills() {
	t, ok := c.load("SKILLS.md")
	if ok && !feedbackRe.MatchString(t) {
		c.add(Error, "SKILLS.md", 0, "human-feedback-rules", `no "Human feedback rules" section; the agent contract depends on it`)
	}
}

func (c *checker) checkTodos(files []string) {
	total := 0
	var parts []string
	for _, f := range files {
		t, ok := c.load(f)
		if !ok {
			continue
		}
		if n := strings.Count(t, scaffold.Todo); n > 0 {
			total += n
			parts = append(parts, fmt.Sprintf("%s: %d", f, n))
		}
	}
	if total > 0 {
		c.add(Warn, "", 0, "todo-placeholder", "%d unresolved %s placeholder(s) (%s)", total, scaffold.Todo, strings.Join(parts, ", "))
	}
}

func (c *checker) checkRoadmap() []roadmap.Task {
	t, ok := c.load("ROADMAP.md")
	if !ok {
		return nil
	}
	tasks := roadmap.Parse(t)
	if len(tasks) == 0 {
		c.add(Warn, "ROADMAP.md", 0, "roadmap-drift", "no task rows found (rows must start with | T-nnn |)")
	}
	taskMap := map[string]roadmap.Task{}
	for _, task := range tasks {
		taskMap[task.ID] = task
	}
	seen := map[string]bool{}
	for _, task := range tasks {
		if seen[task.ID] {
			c.add(Error, "ROADMAP.md", task.Line, "roadmap-drift", "duplicate task ID %s", task.ID)
		}
		seen[task.ID] = true
		if !roadmap.ValidStatus(task.Status) {
			c.add(Warn, "ROADMAP.md", task.Line, "roadmap-drift", "%s has an unrecognised status %q (allowed: %s)",
				task.ID, roadmap.Normalize(task.Status), strings.Join(roadmap.AllowedStatuses(), ", "))
		}
		kind := roadmap.Kind(task.Status)
		if kind == "implementing" || kind == "awaiting review" || kind == "done" {
			for _, depID := range task.DependsOn {
				dep, exists := taskMap[depID]
				if !exists {
					continue
				}
				depKind := roadmap.Kind(dep.Status)
				if depKind == "not started" || depKind == "specifying" || depKind == "blocked" {
					c.add(Warn, "ROADMAP.md", task.Line, "roadmap-drift", "%s is %s but prerequisite %s is %s",
						task.ID, roadmap.Normalize(task.Status), depID, roadmap.Normalize(dep.Status))
				}
			}
		}
	}
	return tasks
}

func (c *checker) checkFeatures(tasks []roadmap.Task) {
	status := map[string]string{}
	titles := map[string]string{}
	for _, task := range tasks {
		if _, dup := status[task.ID]; !dup {
			status[task.ID] = roadmap.Kind(task.Status)
			titles[task.ID] = task.Title
		}
	}
	folders := map[string]string{} // task ID -> folder rel path
	typologies := []struct {
		dirs []string
		name string
	}{
		{[]string{filepath.Join("tasks", "features"), "features"}, "features"},
		{[]string{filepath.Join("tasks", "bugfixes"), "bugfixes"}, "bugfixes"},
		{[]string{filepath.Join("tasks", "hotfixes"), "hotfixes"}, "hotfixes"},
		{[]string{filepath.Join("tasks", "spikes"), "spikes"}, "spikes"},
	}
	typologyRequiredFiles := map[string][]string{
		"features": {"requirements.md", "plan.md", "validation.md"},
		"bugfixes": {"reproduction.md", "rca.md", "plan.md", "validation.md"},
		"hotfixes": {"incident.md", "patch.md", "validation.md", "post_mortem.md"},
		"spikes":   {"hypotheses.md", "findings.md", "plan.md"},
	}

	for _, topo := range typologies {
		for _, topDir := range topo.dirs {
			entries, _ := os.ReadDir(filepath.Join(c.root, topDir))
			for _, e := range entries {
				if !e.IsDir() || e.Name() == "_templates" {
					continue
				}
				rel := filepath.ToSlash(filepath.Join(topDir, e.Name()))
				m := featureDirRe.FindStringSubmatch(e.Name())
				if m == nil {
					c.add(Error, rel, 0, "feature-folder", "%s folder name must look like T-001-short-slug (lower-case, hyphens)", topo.name)
					continue
				}
				id := m[1]
				if prev, dup := folders[id]; dup {
					if prev != rel {
						c.add(Error, rel, 0, "feature-folder", "%s already has a task folder (%s)", id, prev)
					}
				}
				folders[id] = rel
				if len(tasks) > 0 {
					if _, ok := status[id]; !ok {
						c.add(Error, rel, 0, "feature-folder", "%s has no task row in ROADMAP.md", id)
					}
				}
				required := typologyRequiredFiles[topo.name]
				for _, f := range required {
					content, ok := c.load(rel + "/" + f)
					if !ok {
						c.add(Error, rel+"/"+f, 0, "feature-folder", "%s folder is missing %s", topo.name, f)
					} else {
						// 64KB context budget guard
						if len(content) > 65536 {
							c.add(Warn, rel+"/"+f, 0, "context-budget", "%s is %d KB (exceeds recommended 64KB context budget; consider splitting into smaller tasks or moving background data to .sdd/context/)", f, len(content)/1024)
						}
					}
				}
				// Check context budget for optional templates if present
				if revContent, ok := c.load(rel + "/review.md"); ok {
					if len(revContent) > 65536 {
						c.add(Warn, rel+"/review.md", 0, "context-budget", "review.md is %d KB (exceeds recommended 64KB context budget; consider archiving findings)", len(revContent)/1024)
					}
				}
				// Bugfix Step 0 check
				if topo.name == "bugfixes" && (status[id] == "awaiting review" || status[id] == "done") {
					if repro, ok := c.load(rel + "/reproduction.md"); ok {
						if strings.Contains(repro, "<paste real failure output") || strings.Contains(repro, "[ ] Yes") {
							c.add(Error, rel+"/reproduction.md", 0, "bugfix-reproduction", "task is %s but reproduction.md has not verified a minimal failing test case (Step 0)", status[id])
						}
					}
				}
				if topo.name == "spikes" {
					if findings, ok := c.load(rel + "/findings.md"); ok {
						c.checkSpikeFindings(rel+"/findings.md", findings, id, status[id])
					}
				}
				c.checkGateDiscipline(rel, status[id])
				if topo.name == "features" || topo.name == "bugfixes" {
					c.checkReviewDocument(rel, status[id])
				}
				c.checkCoverageLedger(rel, id, status[id], titles[id], topo.name)
			}
		}
	}
	for _, task := range tasks {
		base := strings.SplitN(task.ID, ".", 2)[0]
		if base == "T-000" || strings.Contains(task.ID, ".") {
			continue
		}
		if _, has := folders[task.ID]; has {
			continue
		}
		switch roadmap.Kind(task.Status) {
		case "specifying", "awaiting plan approval", "implementing", "awaiting review":
			c.add(Error, "ROADMAP.md", task.Line, "feature-folder", "%s is %q but has no features/%s-<slug>/ folder", task.ID, roadmap.Normalize(task.Status), task.ID)
		case "done":
			c.add(Warn, "ROADMAP.md", task.Line, "feature-folder", "%s is Done but has no features/%s-<slug>/ folder", task.ID, task.ID)
		}
	}

	// Check concurrent tasks for plan overlap hazards
	var activePlans []deconflict.TaskPlan
	for _, task := range tasks {
		kind := roadmap.Kind(task.Status)
		if kind == "implementing" || kind == "awaiting review" {
			folder, hasFolder := folders[task.ID]
			if !hasFolder {
				continue
			}
			planPath := folder + "/plan.md"
			content, ok := c.load(planPath)
			if !ok {
				patchPath := folder + "/patch.md"
				content, ok = c.load(patchPath)
			}
			if ok {
				files := deconflict.ExtractPlanFiles(content)
				if len(files) > 0 {
					activePlans = append(activePlans, deconflict.TaskPlan{
						TaskID: task.ID,
						Files:  files,
					})
				}
			}
		}
	}
	if len(activePlans) > 1 {
		rep := deconflict.Analyze(activePlans)
		if rep.HasConflict {
			for _, conflict := range rep.Conflicts {
				c.add(Warn, "ROADMAP.md", 0, "task-overlap", "concurrent tasks %s and %s share planned target file(s): %s", conflict.TaskA, conflict.TaskB, strings.Join(conflict.SharedFiles, ", "))
			}
		}
	}
}

func (c *checker) checkSpikeFindings(rel, content, id, taskStatus string) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	inExp := false
	hasExpSection := false
	validRows := 0
	isConcluded := false
	hasAcceptedBy := false

	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		lower := strings.ToLower(trimmed)

		if strings.HasPrefix(lower, "status:") {
			val := strings.TrimSpace(strings.TrimPrefix(lower, "status:"))
			if val == "concluded" {
				isConcluded = true
			}
		}
		if strings.HasPrefix(lower, "accepted by:") {
			rest := strings.TrimSpace(trimmed[len("accepted by:"):])
			lowerRest := strings.ToLower(rest)
			if idx := strings.Index(lowerRest, "date:"); idx >= 0 {
				rest = strings.TrimSpace(lowerRest[:idx])
			}
			if rest != "" && !strings.Contains(rest, "___") && !strings.EqualFold(rest, "<human>") {
				hasAcceptedBy = true
			}
		}

		if strings.HasPrefix(trimmed, "## ") {
			heading := strings.TrimSpace(strings.TrimPrefix(lower, "## "))
			if heading == "experiments" || strings.HasSuffix(heading, ". experiments") {
				inExp = true
				hasExpSection = true
				continue
			}
			inExp = false
		}

		if !inExp || !strings.HasPrefix(trimmed, "|") || strings.Contains(trimmed, "---") {
			continue
		}
		cells := splitPipeTableCells(trimmed)
		if len(cells) < 3 {
			continue
		}
		idCell := strings.TrimSpace(cells[0])
		cmdCell := strings.TrimSpace(cells[1])
		resCell := strings.TrimSpace(cells[2])
		if strings.EqualFold(idCell, "id") && strings.EqualFold(cmdCell, "command") {
			continue
		}
		isClosed := taskStatus == "awaiting review" || taskStatus == "done"
		isTemplatePlaceholder := strings.Contains(cmdCell, "<command>") || strings.Contains(resCell, "<observed output>")
		if !isClosed && isTemplatePlaceholder {
			continue
		}
		if cmdCell == "" || resCell == "" || isTemplatePlaceholder {
			c.add(Error, rel, i+1, "spike-experiments", "experiment row %q must have non-empty Command and Result", idCell)
			continue
		}
		validRows++
	}

	if taskStatus == "awaiting review" || taskStatus == "done" {
		if !hasExpSection || validRows == 0 {
			c.add(Error, rel, 0, "spike-experiments", "spike %s is %s but findings.md has no validated ## Experiments rows", id, taskStatus)
		}
		if !isConcluded {
			c.add(Error, rel, 0, "spike-closure", "spike %s is %s but findings.md Status is not Concluded", id, taskStatus)
		}
		if taskStatus == "done" && !hasAcceptedBy {
			c.add(Error, rel, 0, "spike-closure", "spike %s is Done but findings.md Accepted by is blank", id)
		}
	}
}

func splitPipeTableCells(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	var cells []string
	var cur strings.Builder
	escaped := false
	inCode := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			cur.WriteByte(ch)
			continue
		}
		if ch == '`' {
			inCode = !inCode
		}
		if ch == '|' && !inCode {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

func (c *checker) checkGateDiscipline(rel, kind string) {
	planFile := "plan.md"
	if _, ok := c.load(rel + "/patch.md"); ok {
		planFile = "patch.md"
	}
	switch kind {
	case "implementing", "awaiting review", "done":
		if plan, ok := c.load(rel + "/" + planFile); ok && approvalRe.MatchString(plan) {
			c.add(Warn, rel+"/"+planFile, 0, "gate-discipline", "task is past plan approval but the approval record is still blank")
		}
	}
	switch kind {
	case "awaiting review", "done":
		if val, ok := c.load(rel + "/validation.md"); ok && strings.Contains(val, "NOT RUN") {
			c.add(Warn, rel+"/validation.md", 0, "gate-discipline", "task is awaiting review or done but validation.md still contains NOT RUN")
		}
	}
	if kind == "done" {
		if val, ok := c.load(rel + "/validation.md"); ok {
			if m := statusHeaderRe.FindStringSubmatch(val); m != nil {
				st := strings.ToLower(m[1])
				if (strings.Contains(st, "not run") || strings.Contains(st, "in progress")) && !strings.Contains(st, "complete") {
					c.add(Warn, rel+"/validation.md", 0, "gate-discipline", "task is Done in ROADMAP.md but validation.md status is %q", strings.TrimSpace(m[1]))
				}
			}
		}
		if plan, ok := c.load(rel + "/plan.md"); ok {
			if m := statusHeaderRe.FindStringSubmatch(plan); m != nil {
				st := strings.ToLower(m[1])
				if (strings.Contains(st, "draft") || strings.Contains(st, "awaiting approval")) && !strings.Contains(st, "approved") && !strings.Contains(st, "implemented") {
					c.add(Warn, rel+"/plan.md", 0, "gate-discipline", "task is Done in ROADMAP.md but plan.md status is %q", strings.TrimSpace(m[1]))
				}
			}
		}
	}
}

func (c *checker) checkVerifiedFactsExpiry(tasks []roadmap.Task) {
	text, ok := c.load("TECH_STACK.md")
	if !ok {
		return
	}
	taskMap := map[string]roadmap.Task{}
	milestoneTasks := map[string][]roadmap.Task{}
	for _, t := range tasks {
		taskMap[t.ID] = t
		if t.Milestone != "" {
			milestoneTasks[t.Milestone] = append(milestoneTasks[t.Milestone], t)
		}
	}

	completedMilestones := map[string]bool{}
	for m, mTasks := range milestoneTasks {
		if len(mTasks) == 0 {
			continue
		}
		allDone := true
		for _, t := range mTasks {
			if roadmap.Kind(t.Status) != "done" {
				allDone = false
				break
			}
		}
		if allDone {
			completedMilestones[m] = true
		}
	}

	lines := strings.Split(text, "\n")
	inFactsTable := false
	for i, line := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(line)
		if factHdrRe.MatchString(trimmed) {
			inFactsTable = true
			continue
		}
		if inFactsTable {
			if !strings.HasPrefix(trimmed, "|") {
				inFactsTable = false
				continue
			}
			if strings.Contains(trimmed, "---") {
				continue
			}
			cells := splitRow(trimmed)
			if len(cells) < 4 {
				continue
			}
			fact := cells[1]
			reVerifyAt := cells[3]
			if fact == "" || strings.HasPrefix(fact, "(") {
				continue
			}

			// Check task references
			for _, tID := range taskRefRe.FindAllString(reVerifyAt, -1) {
				if t, exists := taskMap[tID]; exists {
					if roadmap.Kind(t.Status) == "done" {
						c.add(Warn, "TECH_STACK.md", lineNo, "fact-expiry",
							"verified fact %q is past due for re-verification (%s is Done)", truncate(fact, 50), tID)
					}
				}
			}

			// Check milestone references
			for _, mID := range milestoneRefRe.FindAllString(reVerifyAt, -1) {
				if completedMilestones[strings.ToUpper(mID)] {
					c.add(Warn, "TECH_STACK.md", lineNo, "fact-expiry",
						"verified fact %q is past due for re-verification (milestone %s is completed)", truncate(fact, 50), mID)
				}
			}
		}
	}
}

func (c *checker) checkTechStackDependencies() {
	text, ok := c.load("TECH_STACK.md")
	if !ok {
		return
	}

	decisions := map[string]bool{}
	for _, m := range decisionRowRe.FindAllStringSubmatch(text, -1) {
		decisions[m[1]] = true
	}

	lines := strings.Split(text, "\n")
	inCrossDepSection := false

	for i, line := range lines {
		lineNo := i + 1
		trimmed := strings.TrimSpace(line)

		if crossDepHdrRe.MatchString(trimmed) {
			inCrossDepSection = true
			continue
		}

		if inCrossDepSection {
			// If we hit another heading, section has ended
			if strings.HasPrefix(trimmed, "#") {
				inCrossDepSection = false
				continue
			}

			if !strings.HasPrefix(trimmed, "|") {
				continue
			}

			if crossDepTableHdrRe.MatchString(trimmed) || strings.Contains(trimmed, "---") {
				continue
			}

			cells := splitRow(trimmed)
			if len(cells) != 7 {
				c.add(Warn, "TECH_STACK.md", lineNo, "techstack-dep-columns",
					"row in §8.2 cross-project dependency table has %d columns (expected 7: Name, Repo / URL, Direction, Contract / Version, Owner, Decision, Status)", len(cells))
				continue
			}

			name := strings.TrimSpace(cells[0])
			if name == "" || name == "-" || name == "(none)" || strings.HasPrefix(name, "(") {
				continue
			}

			dir := strings.TrimSpace(cells[2])
			if !validDirections[strings.ToLower(dir)] {
				c.add(Warn, "TECH_STACK.md", lineNo, "techstack-dep-direction",
					"unrecognized dependency direction %q in §8.2 (expected Inbound, Outbound, Bidirectional, Producer, Consumer, or None)", dir)
			}

			decisionCol := strings.TrimSpace(cells[5])
			if decisionCol != "" && decisionCol != "-" && !strings.EqualFold(decisionCol, "n/a") && decisionCol != "(none)" && !strings.EqualFold(decisionCol, "none") {
				dTokens := strings.FieldsFunc(decisionCol, func(r rune) bool {
					return r == ',' || r == ';' || r == ' '
				})
				for _, tok := range dTokens {
					tok = strings.TrimSpace(tok)
					if tok == "" || tok == "-" || strings.EqualFold(tok, "n/a") || tok == "(none)" {
						continue
					}
					if !decisionRefRe.MatchString(tok) {
						c.add(Error, "TECH_STACK.md", lineNo, "techstack-dep-decision",
							"invalid decision reference %q for dependency %q in §8.2 (expected D-xxx)", tok, name)
					} else if !decisions[tok] {
						c.add(Error, "TECH_STACK.md", lineNo, "techstack-dep-decision",
							"cross-project dependency %q references decision %s which has no row in the Decision register (TECH_STACK.md §6)", name, tok)
					}
				}
			}

			status := strings.TrimSpace(cells[6])
			if !validDepStatuses[strings.ToLower(status)] {
				c.add(Warn, "TECH_STACK.md", lineNo, "techstack-dep-status",
					"unrecognized dependency status %q in §8.2 (expected Approved, Proposed, Deprecated, Active, Draft, or Retired)", status)
			}
		}
	}
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func (c *checker) checkManifestDrift(m scaffold.Manifest) {
	modified := 0
	for _, f := range m.Files {
		if f.State == "existing" || f.SHA256 == "" {
			continue
		}
		text, ok := c.load(f.Path)
		if !ok {
			continue
		}
		var current string
		if f.Kind == "block" {
			inner, has := block.Inner(text)
			if !has {
				modified++
				continue
			}
			current = inner
		} else {
			current = text
		}
		if sumHex(current) != f.SHA256 {
			modified++
		}
	}
	if modified > 0 {
		c.add(Info, scaffold.ManifestPath, 0, "manifest-modified", "%d generated file(s) have changed since sdd generated them (expected: you edit them)", modified)
	}
}

func isDiscoveryTask(rel, id, taskTitle, topoName string, hasFindings bool) bool {
	if topoName == "discovery" || strings.HasPrefix(rel, "tasks/discovery/") {
		return true
	}
	if hasFindings && topoName != "spikes" {
		return true
	}
	lowerRel := strings.ToLower(rel)
	base := filepath.Base(lowerRel)
	if strings.HasSuffix(base, "-codebase-discovery") || strings.HasSuffix(base, "-discovery") || base == "discovery" || base == "codebase-discovery" {
		if !strings.Contains(base, "prompt-") && !strings.Contains(base, "ensemble") && !strings.Contains(base, "hardening") {
			return true
		}
	}
	lowerTitle := strings.ToLower(strings.TrimSpace(taskTitle))
	if lowerTitle == "discovery" || lowerTitle == "codebase discovery" || strings.HasPrefix(lowerTitle, "discovery ") || strings.HasPrefix(lowerTitle, "discovery(") {
		if !strings.Contains(lowerTitle, "prompt") && !strings.Contains(lowerTitle, "ensemble") && !strings.Contains(lowerTitle, "hardening") && !strings.Contains(lowerTitle, "protocol") && !strings.Contains(lowerTitle, "skill") {
			return true
		}
	}
	return false
}

func (c *checker) checkCoverageLedger(rel, id, taskStatus, taskTitle, topoName string) {
	_, hasFindings := c.load(rel + "/findings.md")
	isDiscovery := isDiscoveryTask(rel, id, taskTitle, topoName, hasFindings)

	foundLedger := false
	taskDocs := []string{"findings.md", "requirements.md", "plan.md", "validation.md"}
	for _, docName := range taskDocs {
		docRel := rel + "/" + docName
		docText, ok := c.load(docRel)
		if !ok {
			continue
		}
		if strings.Contains(docText, "Coverage Ledger") {
			foundLedger = true
			c.validateCoverageLedgerTable(docRel, docText)
		}
	}

	if isDiscovery && !foundLedger {
		normStatus := roadmap.Kind(taskStatus)
		if normStatus == "awaiting review" || normStatus == "done" {
			c.add(Error, rel, 0, "coverage-ledger", "discovery task %s is %s but does not contain a ## Coverage Ledger table", id, taskStatus)
		}
	}
}

func (c *checker) validateCoverageLedgerTable(docRel, docText string) {
	lines := strings.Split(docText, "\n")
	inLedger := false
	headerFound := false
	fileCol, linesSkippedCol, reasonCol, fullyVerifiedCol := -1, -1, -1, -1

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "#") {
			if strings.Contains(trimmed, "Coverage Ledger") {
				inLedger = true
				continue
			} else if inLedger {
				break
			}
		}

		if !inLedger {
			continue
		}

		if !strings.HasPrefix(trimmed, "|") || !strings.HasSuffix(trimmed, "|") {
			continue
		}

		rawCells := strings.Split(trimmed, "|")
		if len(rawCells) < 3 {
			continue
		}
		var cells []string
		for _, cell := range rawCells[1 : len(rawCells)-1] {
			cells = append(cells, strings.TrimSpace(cell))
		}

		// Delimiter row
		if strings.Contains(cells[0], "---") {
			continue
		}

		// Header row
		if !headerFound {
			for idx, cell := range cells {
				lower := strings.ToLower(cell)
				if strings.Contains(lower, "file") || strings.Contains(lower, "manifest") {
					fileCol = idx
				} else if strings.Contains(lower, "skipped") {
					linesSkippedCol = idx
				} else if strings.Contains(lower, "reason") {
					reasonCol = idx
				} else if strings.Contains(lower, "verified") {
					fullyVerifiedCol = idx
				}
			}
			if fileCol != -1 && (linesSkippedCol != -1 || reasonCol != -1) {
				headerFound = true
			}
			continue
		}

		fileName := ""
		if fileCol >= 0 && fileCol < len(cells) {
			fileName = cells[fileCol]
		}
		skipped := ""
		if linesSkippedCol >= 0 && linesSkippedCol < len(cells) {
			skipped = cells[linesSkippedCol]
		}
		reason := ""
		if reasonCol >= 0 && reasonCol < len(cells) {
			reason = cells[reasonCol]
		}
		verified := ""
		if fullyVerifiedCol >= 0 && fullyVerifiedCol < len(cells) {
			verified = cells[fullyVerifiedCol]
		}

		if strings.HasPrefix(fileName, "<") && strings.HasSuffix(fileName, ">") {
			c.add(Warn, docRel, lineNum, "coverage-ledger", "coverage ledger contains placeholder row %q; record real inspected files", fileName)
			continue
		}

		hasSkippedLines := skipped != "" && skipped != "0" && skipped != "-" && strings.ToLower(skipped) != "none" && strings.ToLower(skipped) != "n/a"
		hasNoReason := reason == "" || reason == "-" || strings.ToLower(reason) == "none" || strings.ToLower(reason) == "n/a" || (strings.HasPrefix(reason, "<") && strings.HasSuffix(reason, ">"))

		if hasSkippedLines && hasNoReason {
			c.add(Warn, docRel, lineNum, "coverage-ledger", "coverage ledger row %q has skipped lines (%s) without recorded justification", fileName, skipped)
		}

		isUnverified := strings.ToLower(verified) == "no" || strings.ToLower(verified) == "false"
		if isUnverified && hasNoReason {
			c.add(Warn, docRel, lineNum, "coverage-ledger", "coverage ledger row %q is marked unverified without recorded justification", fileName)
		}
	}
}

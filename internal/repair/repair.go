// Package repair provides safe, mechanical repairs for project kits:
// contract synchronization across agent files and markdown table delimiter alignment.
// All writes are previewed via diffs, confirmed by the human, and preceded by backups.
package repair

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/vikashkumar21/sdd/internal/block"
	"github.com/vikashkumar21/sdd/internal/fsutil"
	"github.com/vikashkumar21/sdd/internal/markdown"
	"github.com/vikashkumar21/sdd/internal/roadmap"
	"github.com/vikashkumar21/sdd/internal/suppress"
)

// Patch represents a planned repair for a single file.
type Patch struct {
	Path           string // relative slash-separated path
	Rule           string // rule identifier (e.g. "contract-parity", "table-format")
	Description    string // human-readable explanation
	Original       string
	Modified       string
	Diff           string // unified diff preview
	Suppressed     bool   // true if currently waived in .sdd/suppressions.json
	SuppressReason string // human waiver reason
}

// Plan contains all planned repairs.
type Plan struct {
	Patches []Patch
}

// Result describes the outcome of applying repairs.
type Result struct {
	BackupDir string   // relative path to backup directory
	Repaired  []string // list of repaired files
}

var agentFiles = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md"}

var ignoredDirs = map[string]bool{
	".git": true, ".sdd": true, "node_modules": true, "vendor": true, "target": true,
	"build": true, "dist": true, "bin": true, ".venv": true, "venv": true,
}

// PlanRepairs inspects root and computes mechanical repairs.
// When filterFiles is provided, only files matching the filter are considered.
func PlanRepairs(root string, filterFiles []string) (Plan, error) {
	filter := map[string]bool{}
	for _, f := range filterFiles {
		filter[filepath.ToSlash(filepath.Clean(f))] = true
	}
	shouldInclude := func(path string) bool {
		if len(filter) == 0 {
			return true
		}
		return filter[path]
	}

	var plan Plan

	// 1. Contract synchronization
	agentPatches, err := planContractRepairs(root, shouldInclude)
	if err != nil {
		return plan, err
	}
	plan.Patches = append(plan.Patches, agentPatches...)

	// 2. Table delimiter repairs
	tablePatches, err := planTableRepairs(root, shouldInclude)
	if err != nil {
		return plan, err
	}
	plan.Patches = append(plan.Patches, tablePatches...)

	// 3. Missing ROADMAP.md task row stubs (composes on top of any table-format patch)
	if err := planRoadmapRowRepairs(root, shouldInclude, &plan); err != nil {
		return plan, err
	}

	// 4. Check for active suppressions
	suppManifest, hasSupp, _ := suppress.Load(root)
	if hasSupp && len(suppManifest.Suppressions) > 0 {
		for i := range plan.Patches {
			p := &plan.Patches[i]
			for _, entry := range suppManifest.Suppressions {
				if entry.Matches(p.Path, p.Rule) {
					p.Suppressed = true
					p.SuppressReason = entry.Reason
					break
				}
			}
		}
	}

	return plan, nil
}

func planContractRepairs(root string, shouldInclude func(string) bool) ([]Patch, error) {
	var canonicalInner string
	var canonicalSource string

	// Find the canonical contract: prefer AGENTS.md, then CLAUDE.md, then GEMINI.md
	for _, name := range agentFiles {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		if inner, ok := block.Inner(string(data)); ok && strings.TrimSpace(inner) != "" {
			canonicalInner = inner
			canonicalSource = name
			break
		}
	}

	if canonicalInner == "" {
		return nil, nil // no managed block found anywhere; cannot synchronize
	}

	var patches []Patch
	for _, name := range agentFiles {
		if !shouldInclude(name) {
			continue
		}
		path := filepath.Join(root, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue // file does not exist
		}
		content := string(data)
		normContent := strings.ReplaceAll(content, "\r\n", "\n")

		_, innerStart, innerEnd, _, ok := block.Locate(normContent)
		if ok {
			existingInner := normContent[innerStart:innerEnd]
			if strings.TrimSpace(existingInner) != strings.TrimSpace(canonicalInner) {
				mod := normContent[:innerStart] + canonicalInner + normContent[innerEnd:]
				diff := Diff(normContent, mod, name)
				patches = append(patches, Patch{
					Path:        name,
					Rule:        "contract-parity",
					Description: fmt.Sprintf("synchronize managed contract block to match %s", canonicalSource),
					Original:    normContent,
					Modified:    mod,
					Diff:        diff,
				})
			}
		} else {
			// Append managed block
			mod := strings.TrimRight(normContent, "\n") + "\n\n" + block.Begin("1.0.0") + "\n" + canonicalInner + "\n<!-- sdd:end contract -->\n"
			diff := Diff(normContent, mod, name)
			patches = append(patches, Patch{
				Path:        name,
				Rule:        "contract-parity",
				Description: fmt.Sprintf("append managed contract block from %s", canonicalSource),
				Original:    normContent,
				Modified:    mod,
				Diff:        diff,
			})
		}
	}
	return patches, nil
}

func planTableRepairs(root string, shouldInclude func(string) bool) ([]Patch, error) {
	var patches []Patch
	var mdFiles []string

	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return nil
		}
		if d.IsDir() {
			if ignoredDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			slashRel := filepath.ToSlash(rel)
			if shouldInclude(slashRel) {
				mdFiles = append(mdFiles, slashRel)
			}
		}
		return nil
	})

	for _, rel := range mdFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		content := string(data)
		normContent := strings.ReplaceAll(content, "\r\n", "\n")

		tables := markdown.ExtractTables(normContent)
		lines := strings.Split(normContent, "\n")
		modified := false

		for _, t := range tables {
			want := t.Header.Columns
			if want <= 0 {
				continue
			}
			for _, r := range t.Rows {
				if r.IsDelim && r.Columns != want && r.LineNo > 0 && r.LineNo <= len(lines) {
					// Delimiter row mismatch: replace with correct delimiter count
					delim := "|" + strings.Repeat("---|", want)
					lines[r.LineNo-1] = delim
					modified = true
				}
			}
		}

		if modified {
			modText := strings.Join(lines, "\n")
			diff := Diff(normContent, modText, rel)
			patches = append(patches, Patch{
				Path:        rel,
				Rule:        "table-format",
				Description: "repair malformed markdown table delimiters",
				Original:    normContent,
				Modified:    modText,
				Diff:        diff,
			})
		}
	}
	return patches, nil
}

var (
	featureDirRe = regexp.MustCompile(`^(T-\d{3}(?:\.\d+)?)-([a-z0-9-]+)$`)
	taskRowRe    = regexp.MustCompile(`^\|\s*T-\d{3}(?:\.\d+)?\s*\|`)
)

type missingRoadmapTask struct {
	id   string
	slug string
}

func planRoadmapRowRepairs(root string, shouldInclude func(string) bool, plan *Plan) error {
	if !shouldInclude("ROADMAP.md") {
		return nil
	}

	existingIdx := -1
	var original, text string
	for i := range plan.Patches {
		if plan.Patches[i].Path == "ROADMAP.md" {
			existingIdx = i
			original = plan.Patches[i].Original
			text = plan.Patches[i].Modified
			break
		}
	}
	if existingIdx < 0 {
		raw, err := os.ReadFile(filepath.Join(root, "ROADMAP.md"))
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return fmt.Errorf("read ROADMAP.md: %w", err)
		}
		original = string(raw)
		text = original
	}

	existing := map[string]bool{}
	for _, t := range roadmap.Parse(text) {
		existing[strings.ToUpper(t.ID)] = true
	}

	dirs := []string{
		"tasks/features", "tasks/bugfixes", "tasks/hotfixes", "tasks/spikes",
		"features", "bugfixes", "hotfixes", "spikes",
	}
	seenMissing := map[string]bool{}
	var missing []missingRoadmapTask
	for _, dir := range dirs {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || e.Name() == "_templates" {
				continue
			}
			m := featureDirRe.FindStringSubmatch(e.Name())
			if m == nil {
				continue
			}
			id := strings.ToUpper(m[1])
			if existing[id] || seenMissing[id] {
				continue
			}
			seenMissing[id] = true
			missing = append(missing, missingRoadmapTask{id: id, slug: m[2]})
		}
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Slice(missing, func(i, j int) bool {
		return missing[i].id < missing[j].id
	})

	hasCRLF := strings.Contains(text, "\r\n")
	norm := strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(norm, "\n")

	insertIdx := -1
	colCount := 7
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(strings.ToLower(trimmed), "| id |") && i+1 < len(lines) && strings.Contains(lines[i+1], "---") {
			colCount = len(strings.Split(strings.Trim(trimmed, "|"), "|"))
			insertIdx = i + 1
			for j := i + 2; j < len(lines); j++ {
				rowTrimmed := strings.TrimSpace(lines[j])
				if !strings.HasPrefix(rowTrimmed, "|") {
					break
				}
				if taskRowRe.MatchString(rowTrimmed) {
					insertIdx = j
				}
			}
		}
	}
	if insertIdx < 0 {
		return nil
	}

	stubs := make([]string, 0, len(missing))
	for _, mt := range missing {
		stubs = append(stubs, formatRoadmapStubRow(mt.id, mt.slug, colCount))
	}

	updated := make([]string, 0, len(lines)+len(stubs))
	updated = append(updated, lines[:insertIdx+1]...)
	updated = append(updated, stubs...)
	updated = append(updated, lines[insertIdx+1:]...)

	modified := strings.Join(updated, "\n")
	if hasCRLF {
		modified = strings.ReplaceAll(modified, "\n", "\r\n")
	}
	if modified == text {
		return nil
	}

	if existingIdx >= 0 {
		plan.Patches[existingIdx].Modified = modified
		plan.Patches[existingIdx].Diff = Diff(original, modified, "ROADMAP.md")
		plan.Patches[existingIdx].Description += fmt.Sprintf("; insert %d missing task row stub(s)", len(missing))
		return nil
	}

	plan.Patches = append(plan.Patches, Patch{
		Path:        "ROADMAP.md",
		Rule:        "feature-folder",
		Description: fmt.Sprintf("Insert %d missing ROADMAP.md task row stub(s)", len(missing)),
		Original:    original,
		Modified:    modified,
		Diff:        Diff(original, modified, "ROADMAP.md"),
	})
	return nil
}

func formatRoadmapStubRow(id, slug string, cols int) string {
	words := strings.ReplaceAll(slug, "-", " ")
	if words != "" {
		words = strings.ToUpper(words[:1]) + words[1:]
	}
	switch {
	case cols >= 7:
		cells := []string{id, words, "S", "none", "TODO(human)", "none", "Not started"}
		for len(cells) < cols {
			cells = append(cells, "")
		}
		return "| " + strings.Join(cells, " | ") + " |"
	case cols == 4:
		return fmt.Sprintf("| %s | %s | S | Not started |", id, words)
	default:
		if cols < 3 {
			cols = 3
		}
		cells := make([]string, cols)
		cells[0] = id
		cells[1] = words
		for i := 2; i < cols-1; i++ {
			cells[i] = "none"
		}
		cells[cols-1] = "Not started"
		return "| " + strings.Join(cells, " | ") + " |"
	}
}

// Apply executes the approved patches in plan, backing up originals first.
// If approvedPaths is non-empty, only paths in approvedPaths are applied.
func Apply(root string, plan Plan, approvedPaths map[string]bool, now time.Time) (Result, error) {
	var res Result
	rootHandle, err := os.OpenRoot(root)
	if err != nil {
		return res, fmt.Errorf("repair: open root %s: %w", root, err)
	}
	defer func() { _ = rootHandle.Close() }()

	backupRel := filepath.ToSlash(filepath.Join(".sdd", "backup", now.UTC().Format("20060102-150405")))

	for _, p := range plan.Patches {
		if len(approvedPaths) > 0 && !approvedPaths[p.Path] {
			continue
		}
		// 1. Back up original
		backupPath := filepath.Join(backupRel, filepath.FromSlash(p.Path))
		if err := fsutil.WriteAtomicRoot(rootHandle, backupPath, []byte(p.Original), 0o644); err != nil {
			return res, fmt.Errorf("repair: backup %s: %w", p.Path, err)
		}

		// 2. Write modified
		if err := fsutil.WriteAtomicRoot(rootHandle, filepath.FromSlash(p.Path), []byte(p.Modified), 0o644); err != nil {
			return res, fmt.Errorf("repair: write %s: %w", p.Path, err)
		}

		res.Repaired = append(res.Repaired, p.Path)
		// 3. Clear suppression waiver for repaired file
		_ = suppress.RemoveFileRules(root, p.Path, p.Rule)
	}

	if len(res.Repaired) > 0 {
		res.BackupDir = backupRel
	}
	return res, nil
}

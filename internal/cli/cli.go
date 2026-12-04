// Package cli implements the sdd command line: dispatch, flag parsing,
// interactive prompts, and the init, check, feature, and prompt commands.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vikashkumar21/sdd/internal/templates"
	"github.com/vikashkumar21/sdd/internal/version"
)

// IO is everything the commands need from their environment, so tests can
// run them without touching the real terminal, clock, or home directory.
type IO struct {
	In          io.Reader
	Out, Err    io.Writer
	Interactive bool // stdin is a terminal a human is typing at
	Now         func() time.Time
	Getenv      func(string) string
	Home        func() string
	HTTPClient  *http.Client
}

func (e IO) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e IO) getenv(key string) string {
	if e.Getenv == nil {
		return ""
	}
	return e.Getenv(key)
}

func (e IO) home() string {
	if e.Home == nil {
		return ""
	}
	return e.Home()
}

const usageText = `sdd - spec-driven development kit

usage: sdd <command> [flags]

commands:
  init                       generate the spec-driven kit in this project (new or existing)
  check                      verify the kit is consistent (--json for structured output, --strict for warnings)
  status                     summarise roadmap milestones, active tasks, and gate status (--compact for passport)
  passport                   display compact project passport micro-index (--json for structured output)
  task new <T-xxx> <slug>    create a task folder (--type spike|feature|bugfix|hotfix|discovery)
  task start <T-xxx>         provision an isolated Git worktree for the task
  task clean <T-xxx>         safely remove a task's worktree with backup
  task list                  list active task worktrees (--json for structured output)
  task deconflict [tasks...] analyze plan file collisions and schedule parallel batches
  task merge <T-xxx>         qualify pre-merge matrix and merge task into target branch
  task state <cmd>           manage deterministic task state, events, and token telemetry
  task audit <T-xxx>         run outside validation audit executing validation.md commands (--json, --verbose)
  record-tokens <T-xxx>      record task token telemetry (--input/--cache/--output, or --conversation/--transcript)
  feature new <T-xxx> <slug> create tasks/features/T-xxx-<slug>/ from project templates
  bugfix new <T-xxx> <slug>  create tasks/bugfixes/T-xxx-<slug>/ with reproduction test template
  hotfix new <T-xxx> <slug>  create tasks/hotfixes/T-xxx-<slug>/ with incident patch template
  spike new <T-xxx> <slug>   create tasks/spikes/T-xxx-<slug>/ with hypotheses template
  skill new <name>           scaffold a new agentskills.io skill (skills/<name>/SKILL.md)
  skill list                 list available skills in the project (--json for structured output)
  skill export               export the SDD protocol as a native agent skill
  prompt <agent>             print a handover prompt for an agent (claude, gemini, agents; --compact for micro-context)
  prompt discovery [T-xxx]   generate a turnkey codebase discovery prompt (--ensemble for multi-agent, --json)
  prompt plan-review <T-xxx> generate a pre-GATE 1 plan review prompt (--json for structured output)
  prompt implement <T-xxx>   generate a Phase B implementation prompt (--role implementer|qa|devops, --json)
  prompt review <T-xxx>      generate a turnkey subagent review prompt (--json for structured output)
  prompt repair <T-xxx>      generate a turnkey auto-repair prompt (--max-loops <N>, --json)
  ingest                     stage external context (text, files, stdin, --ci-log) into .sdd/context/
  ci init                    generate CI workflow files for GitHub, GitLab, Bitbucket, Azure, GCP, AWS
  doc <cmd>                  manage domain flow & architecture documentation (init, flow)
  hook <cmd>                 manage git pre-commit & pre-merge-commit gates (install, status, uninstall)
  permissions                generate agent permission configs denying git state writes
  upgrade                    refresh kit files from newer templates without overwriting human edits
  adopt                      adopt an existing hand-crafted kit by generating .sdd/manifest.json
  install                    install sdd to user binary directory and configure PATH
  uninstall                  remove installed sdd binary and shell PATH configuration
  self-update                update sdd binary in place to the latest GitHub release (alias: update)
  version                    print the sdd version

Run "sdd <command> -h" for the flags of a command.
Exit codes: 0 success, 1 failure or findings, 2 usage error.
`

// Run executes one sdd command and returns the process exit code.
func Run(args []string, env IO) int {
	if len(args) == 0 {
		if handled, exitCode := maybeInteractiveInstall(env); handled {
			return exitCode
		}
		fprint(env.Err, usageText)
		return 2
	}
	switch args[0] {
	case "init":
		return runInit(args[1:], env)
	case "check":
		return runCheck(args[1:], env)
	case "status":
		return runStatus(args[1:], env)
	case "passport":
		return runPassport(args[1:], env)
	case "task":
		return runTask(args[1:], env)
	case "record-tokens":
		return runRecordTokens(args[1:], env)
	case "feature":
		return runFeature(args[1:], env)
	case "bugfix":
		return runBugfix(args[1:], env)
	case "hotfix":
		return runHotfix(args[1:], env)
	case "spike":
		return runSpike(args[1:], env)
	case "skill":
		return runSkill(args[1:], env)
	case "review":
		return runReview(args[1:], env)
	case "prompt":
		return runPrompt(args[1:], env)
	case "ingest":
		return runIngest(args[1:], env)
	case "ci":
		return runCI(args[1:], env)
	case "doc":
		return runDoc(args[1:], env)
	case "hook":
		return runHook(args[1:], env)
	case "permissions":
		return runPermissions(args[1:], env)
	case "upgrade":
		return runUpgrade(args[1:], env)
	case "adopt":
		return runAdopt(args[1:], env)
	case "install":
		return runInstall(args[1:], env)
	case "uninstall":
		return runUninstall(args[1:], env)
	case "self-update", "update":
		return runSelfUpdate(args[1:], env)
	case "version", "--version", "-v":
		fprintf(env.Out, "sdd %s (templates %s)\n", version.Version, templates.Version)
		return 0
	case "help", "-h", "--help":
		fprint(env.Out, usageText)
		return 0
	default:
		fprintf(env.Err, "sdd: unknown command %q\n\n%s", args[0], usageText)
		return 2
	}
}

func runReview(args []string, env IO) int {
	if len(args) == 0 {
		fprintln(env.Err, "usage: sdd review audit <T-xxx> [flags]\n\nrun 'sdd task audit <T-xxx>' for outside validation auditing")
		return 2
	}
	switch args[0] {
	case "audit":
		return runTaskAudit(args[1:], env)
	default:
		fprintf(env.Err, "sdd review: unknown command %q\n\nusage: sdd review audit <T-xxx> [flags]\n", args[0])
		return 2
	}
}

func fprint(w io.Writer, a ...any)                 { _, _ = fmt.Fprint(w, a...) }
func fprintf(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }
func fprintln(w io.Writer, a ...any)               { _, _ = fmt.Fprintln(w, a...) }

func newFlagSet(name string, env IO) *flag.FlagSet {
	fs := flag.NewFlagSet("sdd "+name, flag.ContinueOnError)
	fs.SetOutput(env.Err)
	return fs
}

// parseInterspersed parses flags that may appear before, between, or after
// positional arguments and returns the positional arguments.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			break
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
	return pos, nil
}

// parseExit maps a flag-parsing error to an exit code (help is success).
func parseExit(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	return 2
}

// stringList is a repeatable string flag.
type stringList []string

func (s *stringList) String() string     { return strings.Join(*s, "; ") }
func (s *stringList) Set(v string) error { *s = append(*s, v); return nil }

func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' })
}

package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/2found/2build/internal/factory"
	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/slug"
	"github.com/spf13/cobra"
)

// factoryCmd is the `bbs factory` group. Other files add their subcommands to
// it in init().
var factoryCmd = &cobra.Command{
	Use:                "factory",
	Short:              "the roles and workflows a project declares (.babysit/factory/)",
	Args:               cobra.ArbitraryArgs,
	DisableFlagParsing: true,
	RunE: func(c *cobra.Command, args []string) error {
		if len(args) == 0 || isHelp(args[0]) {
			return c.Help()
		}
		fmt.Fprintf(os.Stderr, "bbs factory: unknown command %q\n%s\n", args[0], factoryUsage)
		os.Exit(2)
		return nil
	},
}

const factoryUsage = `Usage:
  bbs factory check [--dir D] [--json]   check the factory files; exit 1 on a problem
  bbs factory show  [--dir D] [--json]   print the factory the dashboard draws
  bbs factory flow  [--dir D] [--json]   shipped work: 7 days against the 7 before
  bbs factory upkeep on|off|status|run   one costly thing fixed, by hand or weekly

The files are .babysit/factory/{factory.yaml, roles/<id>.yaml,
workflows/<id>.yaml}. Without the folder the built-in default applies.`

func init() {
	factoryCmd.Long = factoryUsage
	factoryCmd.AddCommand(
		factorySubcommand("check", "check the factory files", runFactoryCheck),
		factorySubcommand("show", "print the factory the dashboard draws", runFactoryShow),
	)
}

// factorySubcommand wraps run, which returns the exit code. Flags are parsed by
// run so nothing is kept between two executions of the shared command.
func factorySubcommand(use, short string, run func(args []string, stdout, stderr io.Writer) int) *cobra.Command {
	return &cobra.Command{
		Use:                use,
		Short:              short,
		Long:               factoryUsage,
		DisableFlagParsing: true,
		RunE: func(c *cobra.Command, args []string) error {
			if slices.ContainsFunc(args, isHelp) {
				return c.Help()
			}
			if code := run(args, os.Stdout, os.Stderr); code != 0 {
				os.Exit(code)
			}
			return nil
		},
	}
}

func isHelp(arg string) bool { return arg == "-h" || arg == "--help" }

// factoryArgs reads `[--dir D] [--json]`. repo is the checkout holding D, or D
// itself outside a repository.
func factoryArgs(args []string) (repo string, asJSON bool, err error) {
	dir := "."
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		switch {
		case args[i] == "--json":
			asJSON = true
		case name == "--dir":
			if !hasValue && i+1 < len(args) {
				i++
				value = args[i]
			}
			if value == "" {
				return "", false, fmt.Errorf("--dir needs a folder")
			}
			dir = value
		default:
			return "", false, fmt.Errorf("unexpected argument %q", args[i])
		}
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false, err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return "", false, fmt.Errorf("%s is not a folder", dir)
	}
	if top := gitOutIn(abs, "rev-parse", "--show-toplevel"); top != "" {
		abs = filepath.FromSlash(top)
	}
	// Factory files git ignores exist only in the primary checkout, and the
	// floor reads those: a linked worktree without its own answers with them.
	if primary, _ := git.PrimaryWorktreeIn(abs); primary != "" && !isDir(filepath.Join(abs, factory.Folder)) && isDir(filepath.Join(primary, factory.Folder)) {
		abs = primary
	}
	return abs, asJSON, nil
}

func runFactoryCheck(args []string, stdout, stderr io.Writer) int {
	repo, asJSON, err := factoryArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "bbs factory check: %v\n%s\n", err, factoryUsage)
		return 2
	}
	f, problems := factory.Load(repo)
	problems = append(problems, factory.Check(f)...)
	source := f.Dir
	if source == "" {
		source = "built-in"
	} else if factoryIgnored(repo) {
		fmt.Fprintf(stderr, "note: git ignores %s, so these files stay on this machine\n", factory.Folder)
	}
	if asJSON {
		writeFactoryJSON(stdout, map[string]any{"ok": len(problems) == 0, "source": source, "problems": append([]factory.Problem{}, problems...)})
	} else if len(problems) == 0 {
		fmt.Fprintf(stdout, "ok: %s\n", source)
	} else {
		for _, p := range problems {
			fmt.Fprintln(stdout, factoryProblemLine(p))
		}
	}
	if len(problems) > 0 {
		return 1
	}
	return 0
}

// factoryProblemLine is `<file>:<line> stage <id>: <text>`, leaving out what
// the problem has not.
func factoryProblemLine(p factory.Problem) string {
	at := p.File
	if p.Line > 0 {
		at = fmt.Sprintf("%s:%d", p.File, p.Line)
	}
	switch {
	case p.Stage != "":
		at += " stage " + p.Stage
	case p.Role != "":
		at += " role " + p.Role
	}
	return at + ": " + p.Text
}

// factoryIgnored reports whether git ignores any of the project's factory files.
func factoryIgnored(repo string) bool {
	args := []string{"check-ignore", "--", factory.Folder}
	for _, pattern := range []string{"*.yaml", "*/*.yaml"} {
		found, _ := filepath.Glob(filepath.Join(repo, factory.Folder, pattern))
		for _, file := range found {
			if rel, err := filepath.Rel(repo, file); err == nil {
				args = append(args, filepath.ToSlash(rel))
			}
		}
	}
	// With files present, ask about them alone: a force-added folder is shared.
	if len(args) > 3 {
		args = slices.Delete(args, 2, 3)
	}
	out, err := git.Run(repo, args...)
	return err == nil && len(out) > 0
}

func runFactoryShow(args []string, stdout, stderr io.Writer) int {
	repo, asJSON, err := factoryArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "bbs factory show: %v\n%s\n", err, factoryUsage)
		return 2
	}
	var cache factory.Cache
	f, problems, fallback := cache.Get(repo)
	view := f.View(problems, fallback, time.Now())
	name := f.Name
	if name.En == "" {
		name.En = filepath.Base(repo)
		if info, err := slug.ResolveIn(repo); err == nil {
			name.En = info.Slug
		}
		view["name"] = name
	}
	if len(problems) > 0 {
		fmt.Fprintf(stderr, "note: the project's files have %d problem(s), so this is the built-in default; see bbs factory check\n", len(problems))
	}
	if asJSON {
		writeFactoryJSON(stdout, view)
		return 0
	}
	source := "built-in"
	if f.Dir != "" {
		source = f.Dir
	}
	fmt.Fprintf(stdout, "%s (%s)\n\nstages:\n", name, source)
	floor := f.Floor()
	for _, s := range floor.Stages {
		var to []string
		for _, e := range s.To {
			to = append(to, e.To)
		}
		fmt.Fprintf(stdout, "  %-10s %-8s -> %s\n", s.ID, orDefault(s.Worker, "-"), strings.Join(to, ", "))
	}
	fmt.Fprintln(stdout, "\ngates:")
	for _, g := range floor.Gates {
		fmt.Fprintf(stdout, "  %-10s after %s: %s\n", g.ID, g.After, g.Label)
	}
	fmt.Fprintln(stdout, "\nroles:")
	for _, r := range f.Roles {
		reviews := ""
		if r.Reviews {
			reviews = "  reviews"
		}
		fmt.Fprintf(stdout, "  %-10s edits %s%s\n", r.ID, orDefault(strings.Join(r.Edits, " "), "nothing"), reviews)
	}
	return 0
}

func writeFactoryJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

package cmd

// `bbs delivery` is the repository's own word on how its code travels: the
// `delivery` block of RELEASE.md (internal/delivery). Everything here that
// needs a branch, a pull request or a check asks deliveryIn.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/delivery"
	"github.com/spf13/cobra"
)

const deliveryUsage = `Usage:
  bbs delivery show [--json]     the settings in force here, defaults filled in, and where they were read
  bbs delivery check [<file>]    validate the block in the working tree's RELEASE.md
  bbs delivery init [flags]      write the block into RELEASE.md from the flags, else from the repository
  bbs delivery land [flags]      get this branch into base the way the repository says

init:  --flow develop|trunk|staging|review  --base <b>  --production <b>  --pr true|false
       --land auto|ask  --check '<command>' (repeat)  --by ci|local
       --when each|daily|weekly|manual  --on <day>  --at <hh:mm>  --tag <prefix>
       --version semver|date  --environment <id>=<branch>[=<url>] (repeat)
land:  --title <text>  --body-file <file>  --wait <dur> (default 9m; keep it below your tool's limit)

land takes base in, runs the checks, pushes the branch and opens its pull request.
It merges it once everything passed (land: auto), or leaves it to a person (ask).
Once merged, the worktree it ran in and its local branch are removed; the main
checkout stays. It never force-pushes, deletes a branch on GitHub or releases.
Exit: 0 landed or left to a person, 1 something to fix or decide, 2 usage,
3 still waiting: run it again.
`

// deliveryState is what the repository says plus what this machine knows.
type deliveryState struct {
	delivery.Found
	// Settings in force, defaults filled in; empty without a block.
	Use delivery.Settings
	// Base is the branch work lands on, and From what named it.
	Base, From string
	// Pull: finished work goes through a pull request here.
	Pull bool
}

func deliveryIn(dir string) deliveryState {
	override := os.Getenv("BBS_BASE_BRANCH")
	d := deliveryState{Found: delivery.Read(dir, override)}
	d.Base, d.From = baseWithoutBlock(dir)
	if d.Settings == nil {
		return d
	}
	if b := d.Settings.BaseBranch(); b != "" && override == "" {
		d.Base, d.From = b, delivery.File
	}
	d.Use = d.Settings.WithDefaults(d.Base)
	d.Use.Base = d.Base
	if d.Use.TwoBranches() && d.Base == d.Use.Production {
		// A person pointed the base at the live branch: nothing merges there
		// by itself.
		d.Use.Land = delivery.LandAsk
	}
	d.Pull = *d.Use.PR && onGitHub(dir)
	return d
}

// baseWithoutBlock is the base branch of a repository that does not name one
// in RELEASE.md: BBS_BASE_BRANCH → global config → origin/HEAD → "main". The
// global config speaks for every repository of this machine, so it stands
// below what a repository says itself.
func baseWithoutBlock(dir string) (base, from string) {
	if v := os.Getenv("BBS_BASE_BRANCH"); v != "" {
		return v, "BBS_BASE_BRANCH"
	}
	if v, ok := config.Get("base_branch"); ok && v != "" {
		return v, "bbs config"
	}
	if gitOKIn(dir, "rev-parse", "--verify", "-q", "origin/HEAD") {
		if h := strings.TrimPrefix(gitOutIn(dir, "rev-parse", "--abbrev-ref", "origin/HEAD"), "origin/"); h != "" {
			return h, "origin/HEAD"
		}
	}
	return "main", "default"
}

var saidInvalid sync.Once

// baseBranchIn resolves the base branch for the repo at dir ("" = process cwd):
// BBS_BASE_BRANCH → RELEASE.md → global config → origin/HEAD → "main". An
// invalid block is said once; the commands that move work refuse it.
func baseBranchIn(dir string) string {
	if v := os.Getenv("BBS_BASE_BRANCH"); v != "" {
		return v
	}
	d := deliveryIn(dir)
	if d.Err != nil {
		saidInvalid.Do(func() { fmt.Fprintf(os.Stderr, "%v; using base %s until it is fixed\n", d.Err, d.Base) })
	}
	return d.Base
}

// pullBaseRef is the ref that holds landed work where it lands through pull
// requests: what GitHub has. "" where work lands on the local base branch.
func pullBaseRef(dir string) string {
	d := deliveryIn(dir)
	if !d.Pull {
		return ""
	}
	return "refs/remotes/origin/" + d.Base
}

var githubRemote = regexp.MustCompile(`(?i)^(?:git@github\.com:|(?:https|ssh)://(?:[^@/]+@)?github\.com(?::[0-9]+)?/)[^/]+/[^/]+?/?$`)

// onGitHub: origin is a repository on github.com, by the address as it is
// written or as git rewrites it.
func onGitHub(dir string) bool {
	return githubRemote.MatchString(gitOutIn(dir, "config", "--get", "remote.origin.url")) ||
		githubRemote.MatchString(gitOutIn(dir, "remote", "get-url", "origin"))
}

func newDeliveryCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "delivery",
		Short:              "how this repository's code lands and is released (RELEASE.md)",
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			code, err := runDelivery(args)
			if err != nil {
				fmt.Fprintln(os.Stderr, "delivery: "+strings.TrimPrefix(err.Error(), "delivery: "))
			}
			if code != 0 {
				os.Exit(code)
			}
			return nil
		},
	}
}

func runDelivery(args []string) (int, error) {
	verb := arg0(args, "")
	if verb == "" || verb == "-h" || verb == "--help" || verb == "help" {
		fmt.Print(deliveryUsage)
		return 0, nil
	}
	flags, rest, err := deliveryFlags(args[1:])
	if err != nil {
		return 2, err
	}
	if len(rest) > 0 && (verb != "check" || len(rest) > 1) {
		return 2, fmt.Errorf("unexpected argument %q\n%s", rest[0], deliveryUsage)
	}
	if verb == "check" && len(rest) == 1 {
		return deliveryCheck(rest[0])
	}
	top := gitOut("rev-parse", "--show-toplevel")
	if top == "" {
		return 2, fmt.Errorf("not in a git repository")
	}
	switch verb {
	case "show":
		return deliveryShow(top, flags["json"] != nil)
	case "check":
		return deliveryCheck(filepath.Join(top, delivery.File))
	case "init":
		return deliveryInit(top, flags)
	case "land":
		wait := 9 * time.Minute
		if v := flags["wait"]; v != nil {
			if wait, err = time.ParseDuration(v[0]); err != nil || wait <= 0 {
				return 2, fmt.Errorf("--wait needs a duration such as 9m")
			}
		}
		return deliveryLand(top, last(flags["title"]), last(flags["body-file"]), wait)
	}
	return 2, fmt.Errorf("unknown command %q\n%s", verb, deliveryUsage)
}

func last(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return v[len(v)-1]
}

var deliveryFlagNames = map[string]bool{
	"flow": true, "base": true, "production": true, "pr": true, "land": true, "check": true, "by": true, "when": true, "on": true,
	"at": true, "tag": true, "version": true, "environment": true, "title": true, "body-file": true, "wait": true,
}

func deliveryFlags(args []string) (map[string][]string, []string, error) {
	out := map[string][]string{}
	var rest []string
	for i := 0; i < len(args); i++ {
		name, value, joined := strings.Cut(strings.TrimPrefix(args[i], "--"), "=")
		switch {
		case !strings.HasPrefix(args[i], "--"):
			rest = append(rest, args[i])
			continue
		case name == "json" && !joined:
			out[name] = []string{"1"}
			continue
		case !deliveryFlagNames[name]:
			return nil, nil, fmt.Errorf("unknown flag %s\n%s", args[i], deliveryUsage)
		case !joined:
			if i++; i >= len(args) {
				return nil, nil, fmt.Errorf("--%s needs a value", name)
			}
			value = args[i]
		}
		out[name] = append(out[name], value)
	}
	return out, rest, nil
}

// notes are what a reader of the settings would otherwise learn too late.
func (d deliveryState) notes(top string) []string {
	var out []string
	b, err := os.ReadFile(filepath.Join(top, delivery.File))
	here, hereErr := delivery.Parse(string(b))
	switch {
	case err != nil || d.Err != nil && hereErr != nil:
	case hereErr != nil:
		out = append(out, "the working tree has another block, and it is not valid: "+hereErr.Error())
	case here != nil && (d.Settings == nil || here.String() != d.Settings.String()):
		out = append(out, "the working tree's "+delivery.File+" has another block: it counts once it is on "+orDefault(here.BaseBranch(), d.Base))
	}
	if d.Settings == nil {
		return out
	}
	for _, b := range []string{d.Base, d.Use.Production} {
		if !gitOKIn(top, "rev-parse", "-q", "--verify", "refs/remotes/origin/"+b) && !gitOKIn(top, "rev-parse", "-q", "--verify", "refs/heads/"+b) {
			out = append(out, "there is no branch "+b+" yet")
		}
	}
	if *d.Use.PR && !d.Pull {
		out = append(out, "origin is not on GitHub: work lands on the local "+d.Base+", with no pull request")
	}
	return out
}

func deliveryShow(top string, asJSON bool) (int, error) {
	d := deliveryIn(top)
	where := strings.TrimPrefix(strings.TrimPrefix(d.Ref, "refs/remotes/"), "refs/heads/")
	notes := d.notes(top)
	if asJSON {
		out := map[string]any{"found": d.Settings != nil, "base": d.Base, "base_from": d.From, "pull_request": d.Pull, "notes": append([]string{}, notes...)}
		if d.Ref != "" {
			out["source"] = map[string]string{"ref": d.Ref, "commit": d.Commit}
		}
		if d.Settings != nil {
			out["settings"] = d.Use
		}
		if d.Err != nil {
			out["error"] = d.Err.Error()
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		fmt.Println(string(b))
	}
	switch {
	case d.Err != nil:
		return 1, d.Err
	case asJSON:
		return 0, nil
	case d.Settings == nil:
		fmt.Printf("# no delivery block in %s; base %s (%s)\n", delivery.File, d.Base, d.From)
	default:
		fmt.Printf("# %s of %s at %s; base %s (%s)\n%s", delivery.File, where, short(d.Commit), d.Base, d.From, d.Use)
	}
	for _, n := range notes {
		fmt.Println("# " + n)
	}
	return 0, nil
}

func deliveryCheck(file string) (int, error) {
	b, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return 1, err
	}
	s, perr := delivery.Parse(string(b))
	switch {
	case perr != nil:
		return 1, fmt.Errorf("%s: %w", filepath.Base(file), perr)
	case s == nil:
		fmt.Println("no delivery block in " + file)
	default:
		fmt.Println("OK " + file)
	}
	return 0, nil
}

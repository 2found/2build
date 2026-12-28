package cmd

// `bbs factory upkeep`, and projects.<slug>.upkeep in the snapshot.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/slug"
)

const upkeepUsage = `Usage:
  bbs factory upkeep on [--agent claude|omp|codex] [--dir D]
  bbs factory upkeep off [--dir D]
  bbs factory upkeep status [--json] [--dir D]
  bbs factory upkeep run [--agent A] [--dir D]

One round of upkeep looks for one costly thing (a flaky or slow test, dead code,
an instruction that no longer holds), fixes it and leaves the fix uncommitted in
a worktree of its own. ` + "`on`" + ` schedules it for this repository, Mondays at 09:00;
nothing is scheduled until then. ` + "`run`" + ` does one round now. While the ticket of
the last round is open, no new one starts.`

func init() {
	c := factorySubcommand("upkeep", "one costly thing fixed, by hand or weekly", runFactoryUpkeep)
	c.Long = upkeepUsage
	factoryCmd.AddCommand(c)
}

type upkeepArgs struct {
	verb, repo, agent string
	json, scheduled   bool
}

func parseUpkeepArgs(args []string) (upkeepArgs, error) {
	var a upkeepArgs
	dir := "."
	for i := 0; i < len(args); i++ {
		name, value, hasValue := strings.Cut(args[i], "=")
		switch {
		case name == "--dir" || name == "--agent":
			if !hasValue && i+1 < len(args) {
				i++
				value = args[i]
			}
			if value == "" {
				return a, fmt.Errorf("%s needs a value", name)
			}
			if name == "--dir" {
				dir = value
			} else {
				a.agent = value
			}
		case args[i] == "--json":
			a.json = true
		case args[i] == "--scheduled":
			a.scheduled = true
		case a.verb == "" && !strings.HasPrefix(args[i], "-"):
			a.verb = args[i]
		default:
			return a, fmt.Errorf("unexpected argument %q", args[i])
		}
	}
	switch a.verb {
	case "on", "off", "status", "run":
	default:
		return a, fmt.Errorf("say on, off, status or run")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return a, err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return a, fmt.Errorf("%s is not a folder", dir)
	}
	a.repo = upkeepRepo(abs)
	return a, nil
}

func runFactoryUpkeep(args []string, stdout, stderr io.Writer) int {
	a, err := parseUpkeepArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "bbs factory upkeep: %v\n%s\n", err, upkeepUsage)
		return 2
	}
	switch a.verb {
	case "on":
		err = upkeepOnCLI(a, stdout)
	case "off":
		err = upkeepOffCLI(a, stdout)
	case "status":
		err = upkeepStatusCLI(a, stdout)
	case "run":
		if a.agent == "" {
			a.agent, _ = upkeepUnitAt(a.repo).settings()
		}
		err = upkeepRun(a.repo, a.agent, stdout)
		// A scheduled run has nobody to tell: one log line, and success.
		if err != nil && a.scheduled {
			fmt.Fprintf(stdout, "%s upkeep: %v\n", isoNow(), err)
			return 0
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "bbs factory upkeep %s: %v\n", a.verb, err)
		return 1
	}
	return 0
}

// upkeepProject is the project slug of a repository.
func upkeepProject(repo string) (string, error) {
	info, err := slug.ResolveIn(repo)
	if err != nil {
		return "", fmt.Errorf("%s is not a git repository", repo)
	}
	return info.Slug, nil
}

// upkeepAgent is the named agent, or the one this process runs under, checked:
// it can work unattended and it is on PATH.
func upkeepAgent(name string) (agent.Profile, error) {
	if name == "" {
		if d := agent.Detect(); d.Agent != "unknown" {
			name = d.Agent
		} else {
			name = agent.Default
		}
	}
	p, err := agent.ByName(name)
	if err != nil {
		return p, err
	}
	if len(p.Headless) == 0 {
		return p, fmt.Errorf("%s cannot run upkeep unattended: %s. Use claude, omp or codex", p.Name, p.NoHeadless)
	}
	return p, p.Preflight()
}

// upkeepOn schedules the weekly round for repo and returns the agent it uses.
func upkeepOn(repo, agentName string) (string, error) {
	u := upkeepUnitAt(repo)
	if u.kind == "" {
		return "", fmt.Errorf("%s", upkeepUnsupported)
	}
	p, err := upkeepAgent(agentName)
	if err != nil {
		return "", err
	}
	project, err := upkeepProject(repo)
	if err != nil {
		return "", err
	}
	if !gitOKIn(repo, "rev-parse", "--verify", "--quiet", "HEAD") {
		return "", fmt.Errorf("%s has no commit yet, so no worktree can be cut from it", repo)
	}
	bin, env, log := supervisorBin(), supervisorEnv(), upkeepLog(project)
	values := []string{bin, repo, log}
	for _, v := range env {
		values = append(values, v)
	}
	if err := upkeepPrintable(values...); err != nil {
		return "", err
	}
	// launchd creates the log file, not its folder.
	if err := os.MkdirAll(watchDir(), 0o755); err != nil {
		return "", err
	}
	return p.Name, u.install(u.files(bin, p.Name, repo, log, env))
}

func upkeepOnCLI(a upkeepArgs, stdout io.Writer) error {
	name, err := upkeepOn(a.repo, a.agent)
	if err != nil {
		return err
	}
	missed := "A run missed while the machine slept starts when it wakes; one missed while it was powered off is skipped."
	if upkeepGOOS == "linux" {
		missed = "A run missed while the machine slept or was off starts when your user session is back."
	}
	fmt.Fprintf(stdout, "Upkeep is on for %s: %s, with %s. Next: %s.\n"+
		"The agent works alone and is not asked for permission; its fix stays uncommitted in a worktree of its own.\n%s\nTurn it off: bbs factory upkeep off --dir %s\n",
		a.repo, upkeepSchedule, name, upkeepNext(time.Now()).Format("2006-01-02 15:04"), missed, shellQuote(a.repo))
	return nil
}

func upkeepOffCLI(a upkeepArgs, stdout io.Writer) error {
	u := upkeepUnitAt(a.repo)
	was := u.installed()
	if err := u.uninstall(); err != nil {
		return err
	}
	if was {
		fmt.Fprintf(stdout, "Upkeep is off for %s.\n", a.repo)
	} else {
		fmt.Fprintf(stdout, "Upkeep was already off for %s.\n", a.repo)
	}
	return nil
}

// upkeepOptions reads tickets the way the dashboard does.
func upkeepOptions(stateDir string) dashboard.Options {
	return dashboard.Options{StateDir: stateDir, Warn: dashErr}
}

func upkeepStatusCLI(a upkeepArgs, stdout io.Writer) error {
	project, err := upkeepProject(a.repo)
	if err != nil {
		return err
	}
	_, fixes := dashboard.ProjectUpkeep(upkeepOptions(identity.BabysitHome()), project)
	block := upkeepBlock(project, a.repo, fixes)
	u := upkeepUnitAt(a.repo)
	agentName, _ := u.settings()
	if a.json {
		block["project"], block["repo"], block["log"] = project, a.repo, upkeepLog(project)
		block["agent"], block["units"] = nilIfEmpty(agentName), []string{}
		if u.installed() {
			block["units"] = u.paths
		}
		writeFactoryJSON(stdout, block)
		return nil
	}
	state, running := "off", "no"
	if block["on"] == true {
		state = fmt.Sprintf("on, %s, with %s; next %v", upkeepSchedule, agentName, block["next"])
	}
	if block["running"] == true {
		running = "yes"
	}
	fmt.Fprintf(stdout, "upkeep:  %s\nrepo:    %s\nrunning: %s\n", state, a.repo, running)
	if len(fixes) > 0 {
		fmt.Fprintf(stdout, "last:    %s %s (%s, %s)\n", fixes[0].Ticket, fixes[0].Title, fixes[0].Status, fixes[0].At)
	}
	if note, ok := block["note"].(string); ok {
		fmt.Fprintf(stdout, "note:    %s\n", note)
	}
	fmt.Fprintf(stdout, "log:     %s\n", upkeepLog(project))
	return nil
}

// upkeepBlock is projects.<slug>.upkeep, nil for a project whose folder is not
// known. It reads the unit's files and the lock: no process and no ticket walk
// of its own, since the poll asks for every project.
func upkeepBlock(project, repoDir string, fixes []dashboard.UpkeepFix) map[string]any {
	if repoDir == "" {
		return nil
	}
	u := upkeepUnitAt(upkeepRepo(repoDir))
	on, running := u.installed(), upkeepRunning(project)
	block := map[string]any{
		"on": on, "schedule": upkeepSchedule, "next": nil,
		"running": running, "last": nil, "note": nil,
	}
	if len(fixes) > 0 {
		block["last"] = fixes[0]
	}
	if on {
		block["next"] = upkeepNext(time.Now()).Format(time.RFC3339)
	}
	if note := upkeepNote(u, on, running, project, fixes); note != "" {
		block["note"] = note
	}
	return block
}

// upkeepNote says why the next round will not run, or why the last one left
// nothing.
func upkeepNote(u upkeepUnit, on, running bool, project string, fixes []dashboard.UpkeepFix) string {
	if u.kind == "" {
		return upkeepUnsupported
	}
	if on {
		name, path := u.settings()
		if p, err := agent.ByName(name); err == nil && !onPath(p.Bin, path) {
			return fmt.Sprintf("%s is not on the PATH of the weekly run; turn upkeep off and on again", p.Bin)
		}
	}
	if running {
		return ""
	}
	for _, f := range fixes {
		if f.Open {
			return fmt.Sprintf("The last fix is waiting for you (%s). Finish or cancel that ticket to let the next run start", f.Ticket)
		}
	}
	if len(fixes) > 0 && fixes[0].Status == "cancelled" {
		// A round started from a terminal wrote there instead.
		if log := upkeepLog(project); fileExists(log) {
			return "The last round left nothing to keep; its log is " + log
		}
		return "The last round left nothing to keep"
	}
	return ""
}

// onPath is exec.LookPath against a PATH that is not this process's.
func onPath(bin, path string) bool {
	for _, dir := range filepath.SplitList(path) {
		if info, err := os.Stat(filepath.Join(dir, bin)); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return true
		}
	}
	return false
}

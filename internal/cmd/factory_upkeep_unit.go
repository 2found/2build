package cmd

// The weekly upkeep's unit: a launchd agent, or a systemd user service and
// timer. The files exist only while the owner has upkeep on, so their existence
// is the on/off state. Only `on` and the dashboard's switch write them.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/2found/2build/internal/identity"
)

const (
	upkeepLabelPrefix = "dev.2found.bbs.upkeep"
	upkeepSchedule    = "Mondays 09:00"
	upkeepUnsupported = "Weekly upkeep needs macOS or Linux"
)

// upkeepGOOS picks the kind of unit; tests set it.
var upkeepGOOS = runtime.GOOS

// upkeepSchedulerOff says to write the unit files and never call launchctl or
// systemctl.
var upkeepSchedulerOff = func() bool {
	return testing.Testing() || strings.EqualFold(os.Getenv("BBS_UPKEEP_SCHEDULER"), "off")
}

type upkeepUnit struct {
	kind  string // launchd | systemd; "" where there is neither
	label string
	// paths is the plist, or the service followed by the timer. The last one
	// carries the schedule.
	paths []string
}

// upkeepRepo is the repository's own checkout for any folder of it, so one
// repository has one unit and a unit never names a worktree that will be
// removed. It reads files only: the dashboard asks on every poll.
func upkeepRepo(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	for d := dir; ; d = filepath.Dir(d) {
		dotGit := filepath.Join(d, ".git")
		info, err := os.Lstat(dotGit)
		if err != nil {
			if filepath.Dir(d) == d {
				return dir
			}
			continue
		}
		if info.IsDir() {
			return d
		}
		// A linked worktree: `.git` names its git dir, whose `commondir`
		// names the shared one. A submodule has no `commondir`.
		b, _ := os.ReadFile(dotGit)
		gitDir := strings.TrimSpace(strings.TrimPrefix(string(b), "gitdir:"))
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(d, gitDir)
		}
		c, err := os.ReadFile(filepath.Join(gitDir, "commondir"))
		if err != nil {
			return d
		}
		common := strings.TrimSpace(string(c))
		if !filepath.IsAbs(common) {
			common = filepath.Join(gitDir, common)
		}
		if filepath.Base(common) != ".git" {
			return d
		}
		return filepath.Dir(common)
	}
}

// upkeepUnitAt names the unit of one repository under this BABYSIT_HOME.
// BBS_UNIT_HOME moves the files out of the user's home.
func upkeepUnitAt(repo string) upkeepUnit {
	home := os.Getenv("BBS_UNIT_HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return upkeepUnit{}
		}
		home = h
	}
	sum := sha256.Sum256([]byte(identity.BabysitHome() + "\x00" + repo))
	u := upkeepUnit{label: upkeepLabelPrefix + "." + hex.EncodeToString(sum[:4])}
	switch upkeepGOOS {
	case "darwin":
		u.kind = "launchd"
		u.paths = []string{filepath.Join(home, "Library", "LaunchAgents", u.label+".plist")}
	case "linux":
		u.kind = "systemd"
		base := filepath.Join(home, ".config", "systemd", "user", u.label)
		u.paths = []string{base + ".service", base + ".timer"}
	}
	return u
}

func (u upkeepUnit) installed() bool { return u.kind != "" && fileExists(u.paths[len(u.paths)-1]) }

func upkeepLog(project string) string { return filepath.Join(watchDir(), "upkeep-"+project+".log") }

// files is the unit's content. The script does nothing when bbs is gone or
// older than upkeep, so neither leaves a failing job behind. exec makes bbs the
// scheduler's own child: the stop signal has to reach it, because it alone
// takes the agent down.
func (u upkeepUnit) files(bin, agentName, repo, log string, env map[string]string) []unitFile {
	script := fmt.Sprintf("[ -x %[1]s ] || exit 0; %[1]s factory upkeep status --dir %[3]s >/dev/null 2>&1 || exit 0; exec %[1]s factory upkeep run --scheduled --agent %[2]s --dir %[3]s",
		shellQuote(bin), agentName, shellQuote(repo))
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	switch u.kind {
	case "launchd":
		x := html.EscapeString
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>` + u.label + `</string>
  <key>ProgramArguments</key>
  <array><string>/bin/sh</string><string>-c</string><string>` + x(script) + `</string></array>
  <key>ExitTimeOut</key><integer>30</integer>
  <key>StartCalendarInterval</key>
  <dict><key>Weekday</key><integer>1</integer><key>Hour</key><integer>9</integer><key>Minute</key><integer>0</integer></dict>
  <key>RunAtLoad</key><false/>
  <key>StandardOutPath</key><string>` + x(log) + `</string>
  <key>StandardErrorPath</key><string>` + x(log) + `</string>
  <key>EnvironmentVariables</key>
  <dict>
`)
		for _, k := range keys {
			fmt.Fprintf(&b, "    <key>%s</key><string>%s</string>\n", x(k), x(env[k]))
		}
		b.WriteString("  </dict>\n</dict>\n</plist>\n")
		return []unitFile{{u.paths[0], b.String()}}
	case "systemd":
		// systemd expands %-specifiers everywhere, and $VARIABLES in ExecStart.
		p := func(s string) string { return strings.ReplaceAll(s, "%", "%%") }
		b.WriteString("[Unit]\nDescription=bbs weekly upkeep (" + p(repo) + ")\n\n[Service]\nType=oneshot\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "Environment=%s\n", strconv.Quote(p(k+"="+env[k])))
		}
		fmt.Fprintf(&b, "ExecStart=/bin/sh -c %s\n", strconv.Quote(strings.ReplaceAll(p(script), "$", "$$")))
		fmt.Fprintf(&b, "StandardOutput=append:%s\nStandardError=append:%s\n", p(log), p(log))
		timer := "[Unit]\nDescription=bbs weekly upkeep (" + p(repo) + ")\n\n" +
			"[Timer]\nOnCalendar=Mon 09:00\nPersistent=true\n\n[Install]\nWantedBy=timers.target\n"
		return []unitFile{{u.paths[0], b.String()}, {u.paths[1], timer}}
	}
	return nil
}

// upkeepPrintable refuses a value no unit file can carry.
func upkeepPrintable(values ...string) error {
	for _, v := range values {
		if strings.ContainsFunc(v, unicode.IsControl) {
			return fmt.Errorf("%q holds a control character, so it cannot go into a unit file", v)
		}
	}
	return nil
}

// install writes the unit and hands it to the scheduler. A unit the scheduler
// refuses is removed again, so that "on" never means "will not run".
func (u upkeepUnit) install(files []unitFile) error {
	changed, err := writeUnitFiles(files...)
	if err != nil || upkeepSchedulerOff() {
		return err
	}
	switch u.kind {
	case "launchd":
		out, loadErr := launchdLoad(u.label, u.paths[0], changed)
		// bootstrap also fails on a unit that is already loaded, and right
		// after a bootout: ask launchd what it holds.
		loaded := func() bool {
			_, err := supervisorRun("launchctl", "print", launchdDomain()+"/"+u.label)
			return err == nil
		}
		if !loaded() {
			time.Sleep(500 * time.Millisecond)
			out, loadErr = launchdLoad(u.label, u.paths[0], false)
			if !loaded() {
				_ = u.uninstall()
				return fmt.Errorf("launchctl could not load the weekly run: %v %s", loadErr, strings.TrimSpace(out))
			}
		}
	case "systemd":
		timer := u.label + ".timer"
		err := systemdStart(timer, changed)
		if err == nil {
			var out string
			if out, err = supervisorRun("systemctl", "--user", "enable", timer); err != nil {
				err = fmt.Errorf("systemctl enable: %v %s", err, strings.TrimSpace(out))
			}
		}
		if err != nil {
			_ = u.uninstall()
			return err
		}
	}
	return nil
}

func (u upkeepUnit) uninstall() error {
	if u.kind == "" {
		return nil
	}
	scheduler := !upkeepSchedulerOff()
	if scheduler {
		switch u.kind {
		case "launchd":
			launchdUnload(u.label)
		case "systemd":
			// The timer alone would leave a running round going, and its stamp
			// would start one the moment upkeep is turned on again.
			systemdDisable(u.label + ".timer")
			_, _ = supervisorRun("systemctl", "--user", "stop", u.label+".service")
			_, _ = supervisorRun("systemctl", "--user", "clean", "--what=state", u.label+".timer")
		}
	}
	if err := removeUnitFiles(u.paths...); err != nil {
		return err
	}
	if scheduler && u.kind == "systemd" {
		_, _ = supervisorRun("systemctl", "--user", "daemon-reload")
	}
	return nil
}

var (
	upkeepUnitAgent = regexp.MustCompile(`factory upkeep run --scheduled --agent ([a-z]+) `)
	upkeepPlistPATH = regexp.MustCompile(`<key>PATH</key><string>([^<]*)</string>`)
)

// settings reads back the agent and the PATH the installed unit runs with.
func (u upkeepUnit) settings() (agentName, path string) {
	if u.kind == "" {
		return "", ""
	}
	b, err := os.ReadFile(u.paths[0])
	if err != nil {
		return "", ""
	}
	body := string(b)
	if m := upkeepUnitAgent.FindStringSubmatch(body); m != nil {
		agentName = m[1]
	}
	if u.kind == "launchd" {
		if m := upkeepPlistPATH.FindStringSubmatch(body); m != nil {
			path = html.UnescapeString(m[1])
		}
		return agentName, path
	}
	for _, line := range strings.Split(body, "\n") {
		if v, ok := strings.CutPrefix(line, "Environment="); ok {
			if kv, err := strconv.Unquote(v); err == nil {
				if p, ok := strings.CutPrefix(kv, "PATH="); ok {
					path = strings.ReplaceAll(p, "%%", "%")
				}
			}
		}
	}
	return agentName, path
}

// upkeepNext is the next Monday 09:00 after now, in now's zone.
func upkeepNext(now time.Time) time.Time {
	y, m, d := now.Date()
	at := time.Date(y, m, d, 9, 0, 0, 0, now.Location())
	for at.Weekday() != time.Monday || !at.After(now) {
		at = at.AddDate(0, 0, 1)
	}
	return at
}

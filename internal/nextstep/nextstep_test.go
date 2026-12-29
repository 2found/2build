package nextstep

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

const backlog = "# Backlog\n\n- [x] **Sign in** (R1)\n  Paste: `/bbs:autopilot \"Sign in — R1\"`\n- [ ] **Book a visit** (R2)\n  Paste: `/bbs:autopilot \"Book a visit — R2 in docs/REQUIREMENT.md\"`\n- [ ] Move a visit\n"

func TestOfFollowsTheProduct(t *testing.T) {
	const req, ok, skip = "docs/REQUIREMENT.md", "R1 book\n\nPrototype approved: 2026-12-29\n", "Market round: skipped, 2026-12-29\n"
	for name, c := range map[string]struct {
		files map[string]string
		step  string
		input string
	}{
		"an empty folder":                      {nil, Prototype, ""},
		"notes only":                           {map[string]string{"notes.md": "x"}, Prototype, ""},
		"a requirement, no yes to a prototype": {map[string]string{req: "R1 book", "prototype/package.json": "{}"}, Prototype, ""},
		"approved, nobody saw it":              {map[string]string{req: ok}, Market, ""},
		"approved, straight to the build":      {map[string]string{req: ok + skip}, Setup, ""},
		"a round with no decision":             {map[string]string{req: ok, "docs/MARKET.md": "## Round 1\nPublished: no"}, Market, ""},
		"an older file without round headings": {map[string]string{req: ok, "docs/MARKET.md": "Decision rule: 20 of 200"}, Market, ""},
		"decided to change":                    {map[string]string{req: ok, "docs/MARKET.md": "## Round 1\nDecision: change, 2026-12-29"}, Market, ""},
		"decided to build":                     {map[string]string{req: ok, "docs/MARKET.md": "## Round 1\n- **Decision:** build, 2026-12-29"}, Setup, ""},
		"decided to stop":                      {map[string]string{req: ok, "docs/MARKET.md": "## Round 1\nDecision: stop, 2026-12-29"}, Stopped, ""},
		"a new round after a stop":             {map[string]string{req: ok, "docs/MARKET.md": "## Round 1\nDecision: stop\n## Round 2\n"}, Market, ""},
		"services half set up":                 {map[string]string{req: ok + skip, "docs/architecture.md": "x"}, Setup, ""},
		"services set up, no list yet":         {map[string]string{req: ok + skip, "api/package.json": "{}"}, Setup, ""},
		"an open item":                         {map[string]string{req: ok + skip, "api/package.json": "{}", "docs/BACKLOG.md": backlog}, Build, "Book a visit — R2 in docs/REQUIREMENT.md (an item of docs/BACKLOG.md)"},
		"an open item without a paste line":    {map[string]string{req: ok + skip, "docs/BACKLOG.md": "- [ ] Move a visit\n"}, Build, "Move a visit (an item of docs/BACKLOG.md)"},
		"every item built, no version yet":     {map[string]string{req: ok + skip, "docs/BACKLOG.md": "- [x] **Sign in**\n"}, Release, ""},
		"a release is not a build":             {map[string]string{req: ok + skip, "docs/BACKLOG.md": "- [ ] **First release**\n  Paste: `/bbs:release --dry-run`\n- [ ] **Next**\n  Paste: `/bbs:autopilot \"Next\"`\n"}, Release, ""},
		"a person's item is passed over":       {map[string]string{req: ok + skip, "docs/BACKLOG.md": "- [ ] **Store the key**\n  Founder: put it on the server\n- [ ] **Next**\n  Paste: `$bbs:autopilot \"Next\"`\n"}, Build, "Next (an item of docs/BACKLOG.md)"},
		"only a person's items are left":       {map[string]string{req: ok + skip, "docs/BACKLOG.md": "- [ ] **Store the key**\n- [ ] **Look**\n  Paste: `/bbs:perf-audit`\n"}, Listen, ""},
		"build it, after a round was opened":   {map[string]string{req: ok + skip, "docs/MARKET.md": "## Round 1\nPublished: no"}, Setup, ""},
		"a stop on a live product":             {map[string]string{req: ok, "api/go.mod": "module x", "docs/MARKET.md": "## Round 2\nDecision: stop, 2026-12-29", "docs/BACKLOG.md": "- [ ] Next\n"}, Build, "Next (an item of docs/BACKLOG.md)"},
		"a page without a manifest":            {map[string]string{"index.html": "x"}, Unplanned, ""},
		"notes, a sketch and a prototype":      {map[string]string{"README.md": "x", "sketch.png": "x", "prototype/index.html": "x"}, Prototype, ""},
		"somebody's own project":               {map[string]string{"go.mod": "module x"}, Unplanned, ""},
		"an iOS app":                           {map[string]string{"ios/App.xcodeproj/project.pbxproj": "x"}, Unplanned, ""},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, c.files)
			got := Of(dir)
			if got.Step != c.step || got.Input != c.input || got.Why == "" {
				t.Errorf("got %+v, want %s %q", got, c.step, c.input)
			}
		})
	}
}

func TestAReleaseEndsTheList(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module x", "docs/BACKLOG.md": "- [x] **Sign in**\n"})
	git := func(args ...string) {
		t.Helper()
		args = append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-qm", "sign in")
	if got := Of(dir); got.Step != Release || got.Done != 1 {
		t.Errorf("before a version: %+v", got)
	}
	git("tag", "shop-v0.1.0")
	if got := Of(dir); got.Step != Listen {
		t.Errorf("at the version: %+v", got)
	}
	write(t, dir, map[string]string{"README.md": "words"})
	git("add", "-A")
	git("commit", "-qm", "words only")
	if got := Of(dir); got.Step != Listen {
		t.Errorf("after a change of words: %+v", got)
	}
	write(t, dir, map[string]string{"main.go": "package main"})
	git("add", "-A")
	git("commit", "-qm", "fix")
	if got := Of(dir); got.Step != Release {
		t.Errorf("after a commit: %+v", got)
	}
}

func TestItemsReadWhatEachRuns(t *testing.T) {
	items := Items("- [ ] **First release**\n  Paste: `/bbs:release --dry-run`\n- [ ] **Next**\n  Paste: `/bbs:autopilot \"Next\"`\n")
	if len(items) != 2 || items[0].Skill != "release" || items[0].Paste != "" || items[1].Paste != "Next" {
		t.Fatalf("items = %+v", items)
	}
	dir := t.TempDir()
	if got := Request(dir); got != "" {
		t.Errorf("request of an empty folder = %q", got)
	}
}

func TestReadyItemsWaitForNothing(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"go.mod": "module x", "docs/BACKLOG.md": `
- [x] **Sign in**
- [ ] **Store the key**
- [ ] **Book a visit**
  Paste: ` + "`/bbs:autopilot \"Book a visit\"`" + `
- [ ] **Move a visit**
  Paste: ` + "`/bbs:autopilot \"Move a visit\"`" + `
- [ ] **Dark mode**
  Paste: ` + "`/bbs:autopilot \"Dark mode\"`" + `
  After: nothing
- [ ] **Profile**
  After: sign in
  Paste: ` + "`/bbs:autopilot \"Profile\"`" + `
- [ ] **Share a visit**
  Paste: ` + "`/bbs:autopilot \"Share a visit\"`" + `
  After: Sign in; Book a visit
- [ ] **Second release**
  Paste: ` + "`/bbs:release`" + `
- [ ] **Later**
  Paste: ` + "`/bbs:autopilot \"Later\"`" + `
  After: nothing
`})
	got, titles := Of(dir), []string{}
	for _, a := range got.Ready {
		titles = append(titles, a.Title)
	}
	if want := []string{"Book a visit", "Dark mode", "Profile"}; !slices.Equal(titles, want) || got.Ready[0].Input != got.Input {
		t.Errorf("ready = %q (%q first), want %q", titles, got.Input, want)
	}
}

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

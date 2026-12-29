// Package nextstep works out what a product needs next from its files alone,
// so a person, an agent and a factory that keeps no state all get one answer.
// The path is the one of 2found.dev/start: prototype, market, build, release,
// then what its users say.
package nextstep

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/2found/2build/internal/git"
)

// Steps, in the order a product takes them.
const (
	Prototype = "prototype" // from an idea to something to click
	Market    = "market"    // show it, or decide from what people did
	Setup     = "setup"     // from the approved prototype to services and a backlog
	Build     = "build"     // the first open backlog item
	Release   = "release"   // finished items wait for their release
	Listen    = "listen"    // all of it is live: what users say comes next
	Stopped   = "stopped"   // the last market round said stop
	Unplanned = "unplanned" // a project that is not on this path
)

// Step is the answer.
type Step struct {
	Step string `json:"step"`
	// Workflow and Input are what autopilot runs; both empty when it is not
	// autopilot's turn.
	Workflow string `json:"workflow,omitempty"`
	Input    string `json:"input,omitempty"`
	Why      string `json:"why"`
	Open     int    `json:"open"` // backlog items not done
	Done     int    `json:"done"`
	// Ready are the items agents can build now, each on its own, the one of
	// Input first.
	Ready []Ask `json:"ready,omitempty"`
	// Unreleased: something changed since the last version. Of leaves it out:
	// it asks git, and only whoever runs a product without a person needs it.
	Unreleased bool `json:"unreleased"`
}

// Ask is one item to build.
type Ask struct {
	Title string `json:"title"`
	Input string `json:"input"`
}

// Item is one line of docs/BACKLOG.md.
type Item struct {
	Done  bool
	Title string
	Skill string // what its Paste line runs; "" without one
	Paste string // the request that line gives
	// After names the items that come before it. Without the line that is every
	// item above; "nothing" is none.
	After []string
}

var (
	itemLine  = regexp.MustCompile(`^\s*[-*] \[([ xX])\] (.+)$`)
	pasteLine = regexp.MustCompile("^\\s*Paste: `[/$](?:bbs:)?([a-z-]+)(?: \"(.+)\")?")
	afterLine = regexp.MustCompile(`(?i)^\s*After: (.+)$`)
	bold      = regexp.MustCompile(`\*\*(.+?)\*\*`)
	roundLine = regexp.MustCompile(`(?mi)^#+ round\b`)
	decision  = regexp.MustCompile(`(?mi)^[-*\s]*\**decision\**:\**\s*(build|change|stop)\b`)
	approved  = regexp.MustCompile(`(?mi)^[-*\s]*\**prototype approved\**:`)
	skipped   = regexp.MustCompile(`(?mi)^[-*\s]*\**market round\**:\**\s*skipped\b`)
)

// Request is what to ask for next in dir, "" when that is not a build. It is
// cheap for a project without an open item: a page may ask at every refresh.
func Request(dir string) string {
	if first, _ := open(Items(read(dir, backlogFile))); first == nil {
		return ""
	}
	return Of(dir).Input
}

const backlogFile = "docs/BACKLOG.md"

// Of reads the product in dir.
func Of(dir string) Step {
	requirement := read(dir, "docs/REQUIREMENT.md")
	market := read(dir, "docs/MARKET.md")
	backlog := read(dir, backlogFile)
	service, other := holds(dir)

	switch {
	case requirement == "" && backlog == "" && market == "":
		if service || other {
			return Step{Step: Unplanned, Why: "This project has no list of what to build. Say what you want."}
		}
		return Step{Step: Prototype, Workflow: "new", Why: "There is no product here yet: start from an idea."}
	case !service && !approved.MatchString(requirement):
		return Step{Step: Prototype, Workflow: "new", Why: "The prototype is not approved yet."}
	}
	// "Build it" from the owner outranks a round that was opened.
	if !skipped.MatchString(requirement) {
		all := decision.FindAllStringSubmatch(market, -1)
		last := ""
		if len(all) > 0 {
			last = strings.ToLower(all[len(all)-1][1])
		}
		rounds := len(roundLine.FindAllString(market, -1))
		if market != "" {
			rounds = max(rounds, 1)
		}
		switch {
		case rounds == 0 && !service:
			return Step{Step: Market, Workflow: "market", Why: "The prototype is approved and nobody outside has seen it."}
		case rounds > len(all) || last == "change":
			return Step{Step: Market, Workflow: "market", Why: "A market round is open: it has no decision to build yet."}
		case last == "stop" && !service: // of a live product it stops one idea, not the product
			return Step{Step: Stopped, Why: "The last market round ended in stop: a new idea starts in a new folder."}
		}
	}
	if backlog == "" {
		if service && !approved.MatchString(requirement) {
			return Step{Step: Unplanned, Why: "This project has no " + backlogFile + ". Say what you want."}
		}
		return Step{Step: Setup, Workflow: "new", Why: "Building was chosen: set up the services and the list of features."}
	}

	s := Step{}
	items := Items(backlog)
	for _, item := range items {
		if item.Done {
			s.Done++
		} else {
			s.Open++
		}
	}
	first, yours := open(items)
	if (first == nil && s.Done > 0 || first != nil && first.Skill == "release") && Unreleased(dir) {
		s.Step, s.Why = Release, "What is built so far is not released."
		return s
	}
	for first != nil && first.Skill == "release" { // done, whatever its box says
		first.Done = true
		first, yours = open(items)
	}
	if first != nil {
		s.Step, s.Workflow, s.Input, s.Ready = Build, "builder", first.ask(), ready(items, first)
		s.Why = "Next on the list: " + first.Title
		return s
	}
	s.Step, s.Why = Listen, "Nothing on the list is left to build: take what users ask for next, or show it to a new group of people."
	if yours > 0 {
		s.Why += fmt.Sprintf(" Left on the list for a person: %d.", yours)
	}
	return s
}

// open is the first item an agent can take, and how many wait for a person:
// those without a Paste line, unless no item of the list has one.
func open(items []Item) (first *Item, yours int) {
	pasted := slices.ContainsFunc(items, func(i Item) bool { return i.Skill != "" })
	for i := range items {
		switch item := &items[i]; {
		case item.Done:
		case pasted && item.Skill != "autopilot" && item.Skill != "release":
			yours++
		case first == nil:
			first = item
		}
	}
	return first, yours
}

// ask is the request that builds i, and says where it is ticked.
func (i Item) ask() string {
	input := cmp.Or(i.Paste, i.Title)
	if !strings.Contains(input, backlogFile) {
		input += " (an item of " + backlogFile + ")"
	}
	return input
}

// ready are first and the items after it that wait for nothing still open. An
// open release ends the list: what is below it belongs to the next one.
func ready(items []Item, first *Item) (out []Ask) {
	pasted := slices.ContainsFunc(items, func(i Item) bool { return i.Skill != "" })
	isOpen := func(title string) bool {
		return !strings.EqualFold(title, "nothing") && !slices.ContainsFunc(items, func(i Item) bool { return i.Done && strings.EqualFold(i.Title, title) })
	}
	for i := range items {
		item := &items[i]
		if item.Skill == "release" && !item.Done {
			break
		}
		if item.Done || pasted && item.Skill != "autopilot" {
			continue
		}
		if item == first || len(item.After) > 0 && !slices.ContainsFunc(item.After, isOpen) {
			out = append(out, Ask{Title: item.Title, Input: item.ask()})
		}
	}
	return out
}

// Items are the lines of a backlog, in order.
func Items(backlog string) (out []Item) {
	for line := range strings.Lines(backlog) {
		line = strings.TrimRight(line, "\r\n")
		if m := itemLine.FindStringSubmatch(line); m != nil {
			title := m[2]
			if b := bold.FindStringSubmatch(title); b != nil {
				title = b[1]
			}
			out = append(out, Item{Done: m[1] != " ", Title: strings.TrimSpace(title)})
		} else if m := pasteLine.FindStringSubmatch(line); m != nil && len(out) > 0 {
			out[len(out)-1].Skill, out[len(out)-1].Paste = m[1], m[2]
		} else if m := afterLine.FindStringSubmatch(line); m != nil && len(out) > 0 {
			for name := range strings.SplitSeq(m[1], ";") {
				out[len(out)-1].After = append(out[len(out)-1].After, strings.TrimSpace(name))
			}
		}
	}
	return out
}

func read(dir, name string) string {
	raw, _ := os.ReadFile(filepath.Join(dir, name))
	return strings.TrimSpace(string(raw))
}

// manifests name a folder that holds a program.
var manifests = []string{"package.json", "go.mod", "pyproject.toml", "requirements.txt", "Cargo.toml", "Package.swift", "pom.xml", "build.gradle", "build.gradle.kts", "Gemfile", "composer.json", "pubspec.yaml", "mix.exs"}

// notService are folders that hold no service whatever is in them.
var notService = []string{"prototype", "marketing", "docs", "node_modules", "vendor"}

// notes are what a folder may hold before there is a project in it.
var notes = []string{"", ".md", ".txt", ".pdf", ".doc", ".docx", ".rtf", ".png", ".jpg", ".jpeg", ".webp", ".heic"}

// holds looks at most two folders down for a program, and for anything else
// that is not a note.
func holds(dir string) (service, other bool) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fs.SkipDir
		}
		rel, _ := filepath.Rel(dir, path)
		switch name := d.Name(); {
		case rel == ".":
		case slices.Contains(manifests, name) || strings.HasSuffix(name, ".xcodeproj"):
			service = true
			return fs.SkipAll
		case strings.HasPrefix(name, "."):
			if d.IsDir() {
				return fs.SkipDir
			}
		case d.IsDir():
			if slices.Contains(notService, name) || strings.Count(rel, string(filepath.Separator)) > 1 {
				return fs.SkipDir
			}
		case !slices.Contains(notes, strings.ToLower(filepath.Ext(name))) || name == "Makefile" || name == "Dockerfile":
			other = true
		}
		return nil
	})
	return service, other
}

// Unreleased reports a change to the product after its last version tag
// (v1.2.0, or web-v1.2.0 for one of several), or no such tag.
func Unreleased(dir string) bool {
	tag, err := git.Run(dir, "describe", "--tags", "--abbrev=0", "--match", "*v[0-9]*")
	if err != nil {
		return true
	}
	changed, err := git.Run(dir, "diff", "--name-only", strings.TrimSpace(string(tag)), "HEAD", "--", ".", ":(exclude)docs", ":(exclude,glob)**/*.md")
	return err != nil || len(strings.TrimSpace(string(changed))) > 0
}

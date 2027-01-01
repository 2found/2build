package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/2found/2build/internal/delivery"
)

// deliveryInit writes the block: what the file has, else what the repository
// shows, with the flags on top. It changes the working tree only.
func deliveryInit(top string, flags map[string][]string) (int, error) {
	path := filepath.Join(top, delivery.File)
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return 1, err
	}
	doc := string(b)
	s, err := delivery.Parse(doc)
	if err != nil {
		return 1, fmt.Errorf("%s: %w; fix it by hand first", delivery.File, err)
	}
	var notes []string
	if s == nil {
		var guess delivery.Settings
		guess, notes = deliveryGuess(top, last(flags["flow"]))
		s = &guess
	} else if len(flags) == 0 {
		fmt.Println(delivery.File + " has a delivery block already; pass flags to change it")
		return 0, nil
	}
	if err := deliverySet(s, flags); err != nil {
		return 2, err
	}
	if doc == "" {
		doc = "# Release\n\nThe settings above are read by programs; `bbs delivery show` prints them with their defaults.\n"
	}
	out, err := delivery.Write(doc, *s)
	if err != nil {
		return 2, err
	}
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		return 1, err
	}
	fmt.Print(s.String())
	for _, n := range notes {
		fmt.Println("# " + n)
	}
	base := s.BaseBranch()
	if base == "" {
		base, _ = baseWithoutBlock(top)
	}
	fmt.Printf("# written to %s; it counts once it is committed on %s\n", path, base)
	return 0, nil
}

func deliverySet(s *delivery.Settings, flags map[string][]string) error {
	for name, to := range map[string]*string{
		"flow": &s.Flow, "base": &s.Base, "production": &s.Production, "land": &s.Land,
		"by": &s.Release.By, "when": &s.Release.When, "on": &s.Release.On, "at": &s.Release.At, "tag": &s.Release.Tag, "version": &s.Release.Version,
	} {
		if v, ok := flags[name]; ok {
			*to = last(v)
		}
	}
	if v, ok := flags["pr"]; ok {
		yes := last(v) == "true"
		if !yes && last(v) != "false" {
			return fmt.Errorf("--pr is true or false")
		}
		s.PR = &yes
	}
	if v, ok := flags["check"]; ok {
		s.Check = v
	}
	if v, ok := flags["environment"]; ok {
		s.Environments = nil
		for _, e := range v {
			f := strings.SplitN(e, "=", 3)
			if len(f) < 2 {
				return fmt.Errorf("--environment is <id>=<branch>[=<url>]")
			}
			s.Environments = append(s.Environments, delivery.Environment{ID: f[0], Branch: f[1], URL: strings.Join(f[2:], "")})
		}
	}
	return nil
}

var (
	tagVersion   = regexp.MustCompile(`^(.*?)[0-9]+\.[0-9]+`)
	tagDate      = regexp.MustCompile(`^20[0-9]{2}[.-][0-9]{1,2}`)
	releasesOnCI = regexp.MustCompile(`(?m)^\s+tags:|gh release create|goreleaser|npm publish|deploy`)
)

// deliveryGuess reads what a repository shows: its branches, its workflows and
// its last tag. A release stays manual until the owner says otherwise.
func deliveryGuess(top, flow string) (delivery.Settings, []string) {
	has := func(b string) bool {
		return gitOKIn(top, "rev-parse", "-q", "--verify", "refs/remotes/origin/"+b) || gitOKIn(top, "rev-parse", "-q", "--verify", "refs/heads/"+b)
	}
	base, _ := baseWithoutBlock(top)
	live := base
	for _, b := range []string{"main", "master"} {
		if has(b) {
			live = b
			break
		}
	}
	var notes []string
	if flow == "" {
		flow = delivery.FlowTrunk
		if has("develop") || base != live {
			flow = delivery.FlowDevelop
		}
		notes = append(notes, "flow "+flow+" is a guess from the branches: change it with --flow")
	}
	s := delivery.Settings{Flow: flow, Base: live, Production: live, Release: delivery.Release{By: "local", When: "manual"}}
	if s.TwoBranches() {
		s.Base = "develop"
		if base != live {
			s.Base = base
		}
	}
	files, _ := filepath.Glob(filepath.Join(top, ".github", "workflows", "*.y*ml"))
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil && releasesOnCI.Match(b) {
			s.Release.By = "ci"
			break
		}
	}
	if tag := gitOutIn(top, "describe", "--tags", "--abbrev=0", "HEAD"); tag != "" {
		if m := tagVersion.FindStringSubmatch(tag); m != nil && m[1] != "" {
			s.Release.Tag = m[1]
			if tagDate.MatchString(strings.TrimPrefix(tag, m[1])) {
				s.Release.Version = "date"
			}
		} else {
			notes = append(notes, "the last tag is "+tag+", with no prefix: a release from now on is tagged v<version>")
		}
	}
	return s, append(notes, "no check is set: add the commands that must pass before work lands with --check")
}

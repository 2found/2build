// Package delivery reads how the code of a repository travels: the block
// `delivery:` in the front matter of its RELEASE.md. Soot's factory reads the
// same block, so a job there and an agent outside follow one file. Names,
// values, defaults and refusals are those of 2agent's
// internal/core/config/code_flow.go. The contract is written down in
// .claude/skills/references/delivery-settings.md.
package delivery

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// File is where the block lives, at the root of the repository.
const File = "RELEASE.md"

// Settings.Flow.
const (
	FlowDevelop = "develop" // pull requests into develop, released to main
	FlowTrunk   = "trunk"   // pull requests into main that merge by themselves
	FlowStaging = "staging" // as develop, with a branch to try a release on
	FlowReview  = "review"  // pull requests into main that a person merges
)

// Settings.Land.
const (
	LandAuto = "auto" // finished, checked work merges by itself
	LandAsk  = "ask"  // a person lets it in
)

const (
	branchMain      = "main"
	branchDevelop   = "develop"
	branchStaging   = "staging"
	maxChecks       = 10
	maxCommand      = 2000
	maxEnvironments = 8
)

// Settings is the block. A flow is a name for a set of defaults: a field that
// is set wins over it.
type Settings struct {
	Flow         string        `json:"flow,omitempty"`
	Base         string        `json:"base,omitempty"`
	Production   string        `json:"production,omitempty"`
	PR           *bool         `json:"pr,omitempty"`
	Land         string        `json:"land,omitempty"`
	Check        []string      `json:"check,omitempty"`
	Release      Release       `json:"release"`
	Environments []Environment `json:"environments,omitempty"`
}

// Release says how a release goes out. When is when one is proposed: nothing
// here is permission to release.
type Release struct {
	By      string `json:"by,omitempty"`
	When    string `json:"when,omitempty"`
	On      string `json:"on,omitempty"`
	At      string `json:"at,omitempty"`
	Tag     string `json:"tag,omitempty"`
	Version string `json:"version,omitempty"`
}

// Environment is one place the code runs.
type Environment struct {
	ID     string `json:"id"`
	Branch string `json:"branch"`
	URL    string `json:"url,omitempty"`
}

var (
	flows    = []string{FlowDevelop, FlowTrunk, FlowStaging, FlowReview}
	lands    = []string{LandAuto, LandAsk}
	bys      = []string{"ci", "local"}
	whens    = []string{"each", "daily", "weekly", "manual"}
	days     = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}
	versions = []string{"semver", "date"}

	branchRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,127}$`)
	idRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	atRe     = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	tagRe    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,31}$`)
)

// HasFlow: the block says how code travels, by a flow or by pr alone. Without
// either, branches it does not name are found as before there was a block.
func (s Settings) HasFlow() bool { return s.Flow != "" || s.PR != nil }

// TwoBranches: work and what is live are kept on branches of their own.
func (s Settings) TwoBranches() bool { return s.Flow == FlowDevelop || s.Flow == FlowStaging }

// BaseBranch is the branch work starts from and lands on, or "" when the block
// leaves it to what the repository had before.
func (s Settings) BaseBranch() string {
	switch {
	case s.Base != "":
		return s.Base
	case s.TwoBranches():
		return branchDevelop
	case s.Flow != "" && s.Production != "":
		return s.Production
	case s.Flow != "":
		return branchMain
	}
	return ""
}

// ProductionBranch is the branch that is live, or "" as BaseBranch.
func (s Settings) ProductionBranch() string {
	switch {
	case s.Production != "":
		return s.Production
	case s.TwoBranches():
		return branchMain
	}
	return s.BaseBranch()
}

// ThroughPR: finished work goes through a pull request, where the repository
// is on GitHub.
func (s Settings) ThroughPR() bool {
	if s.PR != nil {
		return *s.PR
	}
	return s.Flow != ""
}

// LandMode is who lets finished work in.
func (s Settings) LandMode() string {
	switch {
	case s.Land != "":
		return s.Land
	case s.Flow == FlowReview:
		return LandAsk
	}
	return LandAuto
}

// Runs are Environments, or those the flow brings.
func (s Settings) Runs() []Environment {
	if len(s.Environments) > 0 || s.Flow == "" {
		return s.Environments
	}
	out := []Environment{}
	if s.TwoBranches() {
		out = append(out, Environment{ID: "dev", Branch: s.BaseBranch()})
	}
	if s.Flow == FlowStaging {
		out = append(out, Environment{ID: "staging", Branch: branchStaging})
	}
	return append(out, Environment{ID: "production", Branch: s.ProductionBranch()})
}

// WithDefaults is the block with every default filled in. base is the branch a
// block that names none works on.
func (s Settings) WithDefaults(base string) Settings {
	out := s
	pr := s.ThroughPR()
	out.PR, out.Land, out.Environments = &pr, s.LandMode(), s.Runs()
	if out.Base = s.BaseBranch(); out.Base == "" {
		out.Base = base
	}
	if out.Production = s.ProductionBranch(); out.Production == "" {
		out.Production = out.Base
	}
	for _, f := range []struct {
		field *string
		value string
	}{{&out.Release.By, "ci"}, {&out.Release.When, "daily"}, {&out.Release.Tag, "v"}, {&out.Release.Version, "semver"}} {
		if *f.field == "" {
			*f.field = f.value
		}
	}
	return out
}

func validBranch(name string) bool {
	return branchRe.MatchString(name) && !strings.Contains(name, "..") && !strings.HasSuffix(name, "/") && !strings.HasSuffix(name, ".lock")
}

func hasControl(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f })
}

// refuse names the field at fault.
func refuse(field, format string, args ...any) error {
	return fmt.Errorf("delivery."+field+" "+format, args...)
}

// Validate reports the first value that cannot stand.
func (s Settings) Validate() error {
	for _, f := range []struct {
		name, value string
		of          []string
	}{{"flow", s.Flow, flows}, {"land", s.Land, lands}, {"release.by", s.Release.By, bys}, {"release.when", s.Release.When, whens}, {"release.on", s.Release.On, days}, {"release.version", s.Release.Version, versions}} {
		if f.value != "" && !slices.Contains(f.of, f.value) {
			return refuse(f.name, "%q is not one of %s", f.value, strings.Join(f.of, ", "))
		}
	}
	for _, f := range []struct{ name, value string }{{"base", s.Base}, {"production", s.Production}} {
		if f.value != "" && !validBranch(f.value) {
			return refuse(f.name, "%q is not a branch name", f.value)
		}
	}
	if s.TwoBranches() && s.BaseBranch() == s.ProductionBranch() {
		return refuse("base", "and delivery.production are both %q, and flow %s keeps work and what is live apart: name two branches, or use flow %s or %s", s.BaseBranch(), s.Flow, FlowTrunk, FlowReview)
	}
	if len(s.Check) > maxChecks {
		return refuse("check", "has %d commands; at most %d", len(s.Check), maxChecks)
	}
	for i, line := range s.Check {
		if strings.TrimSpace(line) != line || line == "" || len(line) > maxCommand || hasControl(line) {
			return refuse(fmt.Sprintf("check[%d]", i), "must be one line of at most %d characters, with no space around it", maxCommand)
		}
	}
	if err := s.Release.validate(); err != nil {
		return err
	}
	return s.validateEnvironments()
}

func (r Release) validate() error {
	weekly := r.When == "weekly"
	switch {
	case r.At != "" && !atRe.MatchString(r.At):
		return refuse("release.at", "%q is not a time such as \"09:30\"", r.At)
	case weekly && r.On == "":
		return refuse("release.on", "is missing: a weekly release needs its day, such as mon")
	case weekly && r.At == "":
		return refuse("release.at", "is missing: a weekly release needs its time, such as \"09:30\"")
	case !weekly && r.On != "":
		return refuse("release.on", "is the day of a weekly release: set delivery.release.when to weekly, or remove it")
	case !weekly && r.At != "":
		return refuse("release.at", "is the time of a weekly release: set delivery.release.when to weekly, or remove it")
	case r.Tag != "" && (!tagRe.MatchString(r.Tag) || strings.Contains(r.Tag, "..")):
		return refuse("release.tag", "%q cannot begin a git tag", r.Tag)
	}
	return nil
}

func (s Settings) validateEnvironments() error {
	if len(s.Environments) > maxEnvironments {
		return refuse("environments", "has %d entries; at most %d", len(s.Environments), maxEnvironments)
	}
	seen := map[string]bool{}
	for i, e := range s.Environments {
		at := fmt.Sprintf("environments[%d].", i)
		switch u, err := url.Parse(e.URL); {
		case !idRe.MatchString(e.ID):
			return refuse(at+"id", "%q must match %s", e.ID, idRe)
		case seen[e.ID]:
			return refuse(at+"id", "%q is there twice", e.ID)
		case !validBranch(e.Branch):
			return refuse(at+"branch", "%q is not a branch name", e.Branch)
		case e.URL != "" && (err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.User != nil || hasControl(e.URL) || len(e.URL) > 1024):
			return refuse(at+"url", "must be an http or https address without a user name or password")
		}
		seen[e.ID] = true
	}
	return nil
}

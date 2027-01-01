package delivery

import (
	"fmt"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// Write puts the block into doc, in place of the one it has, and leaves every
// other byte of the prose and every other key as it is.
func Write(doc string, s Settings) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	head, body, closed := frontMatter(doc)
	if !closed {
		head, body = "", strings.TrimPrefix(doc, "\ufeff")
		if body != "" && !strings.HasPrefix(body, "\n") {
			body = "\n" + body
		}
	}
	var keep, maybe []string
	in := false
	for _, line := range strings.SplitAfter(head, "\n") {
		switch {
		case deliveryKey.MatchString(line):
			in, maybe = true, nil
			continue
		case in && (strings.TrimSpace(line) == "" || line[0] == '#'):
			maybe = append(maybe, line) // of the block, unless another key follows
			continue
		case in && (line[0] == ' ' || line[0] == '\t' || line[0] == '-'):
			maybe = nil
			continue
		case in:
			in, keep = false, append(keep, maybe...)
		}
		keep = append(keep, line)
	}
	out := "---\n" + s.String() + strings.Join(keep, "") + "---\n" + body
	if back, err := Parse(out); err != nil || back == nil || back.String() != s.String() {
		return "", fmt.Errorf("the front matter of %s is laid out in a way this cannot edit: change its delivery block by hand", File)
	}
	return out, nil
}

// String is the settings as YAML, in the order of the contract.
func (s Settings) String() string {
	var b strings.Builder
	line := func(indent, key, value string) {
		if value != "" {
			fmt.Fprintf(&b, "%s%s: %s\n", indent, key, quoted(value))
		}
	}
	b.WriteString("delivery:\n")
	line("  ", "flow", s.Flow)
	line("  ", "base", s.Base)
	line("  ", "production", s.Production)
	if s.PR != nil {
		fmt.Fprintf(&b, "  pr: %t\n", *s.PR)
	}
	line("  ", "land", s.Land)
	if len(s.Check) > 0 {
		b.WriteString("  check:\n")
		for _, c := range s.Check {
			b.WriteString("    - " + quoted(c) + "\n")
		}
	}
	if r := s.Release; !reflect.DeepEqual(r, Release{}) {
		b.WriteString("  release:\n")
		for _, f := range [][2]string{{"by", r.By}, {"when", r.When}, {"on", r.On}, {"at", r.At}, {"tag", r.Tag}, {"version", r.Version}} {
			line("    ", f[0], f[1])
		}
		if len(r.Parts) > 0 {
			b.WriteString("    parts:\n")
		}
		for _, p := range r.Parts {
			fmt.Fprintf(&b, "      - id: %s\n", quoted(p.ID))
			line("        ", "tag", p.Tag)
			b.WriteString("        paths:\n")
			for _, dir := range p.Paths {
				b.WriteString("          - " + quoted(dir) + "\n")
			}
		}
	}
	if len(s.Environments) > 0 {
		b.WriteString("  environments:\n")
		for _, e := range s.Environments {
			fmt.Fprintf(&b, "    - id: %s\n", quoted(e.ID))
			line("      ", "branch", e.Branch)
			line("      ", "url", e.URL)
		}
	}
	if b.Len() == len("delivery:\n") {
		return "delivery: {}\n"
	}
	return b.String()
}

// quoted is value as a YAML scalar that reads back as the same text.
func quoted(value string) string {
	out, err := yaml.Marshal(value)
	if err != nil || strings.Count(string(out), "\n") > 1 {
		return fmt.Sprintf("%q", value)
	}
	return strings.TrimSuffix(string(out), "\n")
}

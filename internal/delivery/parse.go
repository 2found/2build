package delivery

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var deliveryKey = regexp.MustCompile(`(?m)^["']?delivery["']?[ \t]*:`)

// frontMatter splits a document into the text between its first line `---` and
// the next one, and what follows. closed is false when there is no such block:
// Markdown may also begin with a rule.
func frontMatter(doc string) (head, body string, closed bool) {
	doc = strings.TrimPrefix(doc, "\ufeff")
	first, rest, ok := strings.Cut(doc, "\n")
	if !ok || strings.TrimRight(first, " \t\r") != "---" {
		return "", doc, false
	}
	for at := 0; at < len(rest); {
		line, _, more := strings.Cut(rest[at:], "\n")
		next := at + len(line)
		if more {
			next++
		}
		if strings.TrimRight(line, " \t\r") == "---" {
			return rest[:at], rest[next:], true
		}
		at = next
	}
	return rest, "", false
}

// Parse reads the block out of a RELEASE.md. It returns nil when there is none,
// and an error that names the field when one cannot stand.
func Parse(doc string) (*Settings, error) {
	head, _, closed := frontMatter(doc)
	if head == "" || !deliveryKey.MatchString(head) {
		return nil, nil
	}
	if !closed {
		return nil, errors.New("delivery: the front matter has no closing --- line")
	}
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(head), &root); err != nil {
		return nil, fmt.Errorf("delivery: the front matter is not YAML: %w", err)
	}
	if len(root.Content) != 1 || root.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("delivery: the front matter is not a list of keys")
	}
	var block *yaml.Node
	for top, i := root.Content[0], 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value != "delivery" {
			continue
		}
		if block != nil {
			return nil, errors.New("delivery is there twice")
		}
		block = top.Content[i+1]
	}
	if block == nil {
		return nil, nil
	}
	if block.Kind == yaml.MappingNode && len(block.Content) == 0 {
		return nil, errors.New("delivery says nothing: give it a flow, or remove it")
	}
	var s Settings
	if err := s.read(block); err != nil {
		return nil, err
	}
	return &s, s.Validate()
}

type reader func(path string, n *yaml.Node) error

func (s *Settings) read(block *yaml.Node) error {
	r := &s.Release
	return fields("delivery", block, map[string]reader{
		"flow": text(&s.Flow), "base": text(&s.Base), "production": text(&s.Production), "land": text(&s.Land),
		"pr": func(path string, n *yaml.Node) error {
			var yes bool // YAML's own words for it: also yes and no
			if n.Tag == "!!null" || n.Decode(&yes) != nil {
				return fmt.Errorf("%s must be true or false", path)
			}
			s.PR = &yes
			return nil
		},
		"check": list(func(path string, n *yaml.Node) error {
			s.Check = append(s.Check, "")
			return text(&s.Check[len(s.Check)-1])(path, n)
		}),
		"release": func(path string, n *yaml.Node) error {
			return fields(path, n, map[string]reader{
				"by": text(&r.By), "when": text(&r.When), "on": text(&r.On), "at": text(&r.At), "tag": text(&r.Tag), "version": text(&r.Version),
				"parts": list(func(path string, n *yaml.Node) error {
					r.Parts = append(r.Parts, Part{})
					p := &r.Parts[len(r.Parts)-1]
					return fields(path, n, map[string]reader{"id": text(&p.ID), "tag": text(&p.Tag), "paths": list(func(path string, n *yaml.Node) error {
						p.Paths = append(p.Paths, "")
						return text(&p.Paths[len(p.Paths)-1])(path, n)
					})})
				}),
			})
		},
		"environments": list(func(path string, n *yaml.Node) error {
			s.Environments = append(s.Environments, Environment{})
			e := &s.Environments[len(s.Environments)-1]
			return fields(path, n, map[string]reader{"id": text(&e.ID), "branch": text(&e.Branch), "url": text(&e.URL)})
		}),
	})
}

// fields reads a mapping whose keys are all known and there once.
func fields(path string, n *yaml.Node, known map[string]reader) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("%s must be a list of keys", path)
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		key := n.Content[i].Value
		at := path + "." + key
		read, ok := known[key]
		switch {
		case !ok:
			return fmt.Errorf("%s is not a known setting", at)
		case seen[key]:
			return fmt.Errorf("%s is there twice", at)
		}
		seen[key] = true
		if err := read(at, n.Content[i+1]); err != nil {
			return err
		}
	}
	return nil
}

func list(item reader) reader {
	return func(path string, n *yaml.Node) error {
		if n.Kind != yaml.SequenceNode {
			return fmt.Errorf("%s must be a list", path)
		}
		for i, c := range n.Content {
			if err := item(fmt.Sprintf("%s[%d]", path, i), c); err != nil {
				return err
			}
		}
		return nil
	}
}

// text takes a value as it is written, so a branch 1.0 stays "1.0". Empty,
// true and false are refused: they are what a forgotten value or a missing
// quote looks like.
func text(to *string) reader {
	return func(path string, n *yaml.Node) error {
		switch {
		case n.Kind != yaml.ScalarNode:
			return fmt.Errorf("%s must be one value", path)
		case n.Tag == "!!null" || n.Value == "":
			return fmt.Errorf("%s is empty: give it a value, or remove it", path)
		case n.Tag == "!!bool":
			return fmt.Errorf("%s is %s, which YAML reads as a yes or no: put it in quotes", path, n.Value)
		}
		*to = n.Value
		return nil
	}
}

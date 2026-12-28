package orca

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Agent is one session Orca runs: a CLI in a terminal, or a chat (no Handle).
type Agent struct {
	Handle string // "" for a chat
	Title  string
	State  string // working | blocked | waiting | done
	Name   string // claude, codex…
	Dir    string
}

// NeedsPerson reports an agent that stopped to ask. Which of the two words
// appears depends on the agent.
func (a Agent) NeedsPerson() bool { return a.State == "blocked" || a.State == "waiting" }

// Repo is a project registered in Orca.
type Repo struct {
	Name string `json:"displayName"`
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// Probe is Preflight that never opens the app.
func Probe(ctx context.Context) (*Client, error) {
	bin, err := lookPath()
	if err != nil {
		return nil, ErrNotInstalled
	}
	c := &Client{bin: bin, ctx: ctx}
	if err := c.ready(); err != nil {
		return nil, ErrNotResponding
	}
	return c, nil
}

func (c *Client) Agents() ([]Agent, error) {
	raw, err := c.run("agent", "list")
	if err != nil {
		return nil, err
	}
	var reply struct {
		Agents []struct {
			TerminalHandle, Title, State, Agent, WorktreeID string
		}
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		return nil, fmt.Errorf("agent list: %w", err)
	}
	out := make([]Agent, 0, len(reply.Agents))
	for _, a := range reply.Agents {
		_, dir, _ := strings.Cut(a.WorktreeID, "::")
		out = append(out, Agent{Handle: a.TerminalHandle, Title: a.Title, State: a.State, Name: a.Agent, Dir: dir})
	}
	return out, nil
}

func (c *Client) Repos() ([]Repo, error) {
	raw, err := c.run("repo", "list")
	if err != nil {
		return nil, err
	}
	var reply struct{ Repos []Repo }
	if err := json.Unmarshal(raw, &reply); err != nil {
		return nil, fmt.Errorf("repo list: %w", err)
	}
	return reply.Repos, nil
}

// AddRepo registers a folder; it is a no-op for one Orca knows.
func (c *Client) AddRepo(path string) error {
	_, err := c.run("repo", "add", "--path", path)
	return err
}

// Focus shows a terminal's tab in Orca.
func (c *Client) Focus(handle string) error {
	_, err := c.run("terminal", "switch", "--terminal", handle)
	return err
}

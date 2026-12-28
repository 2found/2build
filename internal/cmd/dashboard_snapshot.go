package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

// The poll, and the wakes the control plane's writes send.

func (s *dashServer) handleSnapshot(w http.ResponseWriter, _ *http.Request) {
	// Reconcile before composing, so the dashboard never shows a rung the
	// filesystem has already left behind — the same call the snapshot path
	// makes, at the same point in the pipeline.
	if s.reconcile {
		reconcileProjects(s.stateDir)
	}
	o := dashboard.Options{
		StateDir:       s.stateDir,
		Version:        s.version,
		SnapshotAt:     time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		SlugOverride:   s.slug,
		CurrentSlug:    s.currentSlug,
		CurrentDir:     s.currentDir,
		DecisionsCap:   2000,
		SkillEventsCap: 2000,
		// Served mode leaves detail bodies out of the poll: the SPA fetches
		// them per ticket through handleTicketDetail. The file:// snapshot in
		// dashboard.go sets EmbedDetails instead — one composer, two
		// transports, and only the static one can afford to embed.
		EmbedDetails: false,
		Warn:         dashErr,
	}
	factoryOptions(&o)
	writeJSON(w, http.StatusOK, dashboard.Compose(o))
}

// wakeResult is what the UI shows next to an assignment: whether the poke
// landed, and if not, whose problem it is.
type wakeResult struct {
	state  string // sent | unreachable | orca-unavailable | unknown-foreman
	detail string
}

// wakeAssignee pokes whoever owns the ticket, if anyone does. Used by the
// control verbs, where the foreman is not named in the request the way it is
// in an assignment.
func (s *dashServer) wakeAssignee(st *ticket.Store, msg string) {
	id := ticket.ReadDoc(st.IndexPath()).Get("assignee")
	if id == "" {
		return
	}
	s.wake(id, msg)
}

// wake pokes a foreman's Orca terminal with the same input channel a human
// types into. It never fails the assignment: the assignment is already on disk
// and the foreman re-derives its inbox from the tickets on the next tick, so a
// failed poke is a latency problem, not a correctness one.
//
// Every poke is prefixed with the foreman skill invocation rather than plain
// prose. A foreman is a long-lived session, so by the time the dashboard pokes
// it the skill may be several compactions behind it; re-invoking reloads the
// protocol the message assumes the receiver is following. Callers pass the
// instruction alone — the prefix is applied here so no wake site can forget it.
//
// The two failure classes are kept apart deliberately. ErrNoTerminal means the
// terminal is gone — that is criterion 10's unreachable. A preflight failure
// means Orca itself is missing or not running, which says nothing about the
// foreman: reporting it as "unreachable" would let a closed app quietly mark
// every live foreman dead. Preflight runs per call rather than caching a
// Client, so a re-launched server picks up a newly opened Orca.
func (s *dashServer) wake(id, msg string) wakeResult {
	rec, err := foreman.Load(id)
	if err != nil {
		return wakeResult{"unknown-foreman", err.Error()}
	}
	if rec.WorkspaceTitle == "" {
		return wakeResult{"unreachable", "foreman has no Orca terminal — it was registered, not spawned"}
	}
	client, err := orca.Preflight()
	if err != nil {
		return wakeResult{"orca-unavailable", err.Error()}
	}
	agentName := rec.Agent
	if agentName == "" {
		agentName = agent.Default
	}
	prof, err := agent.ByName(agentName)
	if err != nil {
		return wakeResult{"unreachable", err.Error()}
	}
	prompt := foremanSkillPrompt(prof, rec, msg)
	if err := client.SendEnter(foremanTerm(client, rec), prompt); err != nil {
		if errors.Is(err, orca.ErrNoTerminal) {
			foreman.MarkUnreachable(id)
			return wakeResult{"unreachable", fmt.Sprintf("terminal %q is not open — the assignment is on disk and will be picked up on the foreman's next resume", rec.WorkspaceTitle)}
		}
		return wakeResult{"orca-unavailable", err.Error()}
	}
	foreman.ClearUnreachable(id)
	return wakeResult{"sent", ""}
}

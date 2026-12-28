package cmd

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

// The poll, the history, the pass behind them and the wakes writes send.

func (s *dashServer) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	s.kickReconcile()
	var body bytes.Buffer
	enc := json.NewEncoder(&body)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s.store.Compose(s.options())); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	sum := sha256.Sum256(body.Bytes())
	etag := fmt.Sprintf(`"%x"`, sum[:12])
	w.Header().Set("ETag", etag)
	// Kept by the browser, asked about every time: fetch() sees a plain 200.
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body.Bytes())
}

const (
	logDefault = 500
	logMax     = 2000
)

func (s *dashServer) handleLog(w http.ResponseWriter, r *http.Request) {
	project := r.URL.Query().Get("project")
	if project == "all" {
		project = ""
	}
	if project != "" {
		if _, err := s.projectEnv(project); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	limit := logDefault
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			writeErr(w, http.StatusBadRequest, "limit must be a positive number")
			return
		}
		limit = min(n, logMax)
	}
	writeJSON(w, http.StatusOK, s.store.Log(s.stateDir, project, limit))
}

// reconcileEvery spaces the passes that advance ticket statuses.
const reconcileEvery = time.Minute

// reconciler runs them behind the polls, one at a time.
type reconciler struct {
	mu      sync.Mutex
	running bool
	last    time.Time
	done    sync.WaitGroup
}

// kickReconcile starts a pass when one is due: what it writes shows in a later
// poll, so no poll waits for git.
func (s *dashServer) kickReconcile() {
	r := &s.reconciler
	r.mu.Lock()
	defer r.mu.Unlock()
	if !s.reconcile || r.running || time.Since(r.last) < reconcileEvery {
		return
	}
	r.running, r.last = true, time.Now()
	r.done.Add(1)
	go func() {
		defer r.done.Done()
		defer func() {
			if p := recover(); p != nil {
				dashErr(fmt.Sprintf("reconcile: %v", p))
			}
			r.mu.Lock()
			defer r.mu.Unlock()
			r.running = false
		}()
		reconcileProjects(s.stateDir)
	}()
}

// reconcileProjects advances every project's ticket statuses. The per-ticket log
// is discarded: this is a side effect of serving, not a report anybody asked
// for. Failures still reach stderr from inside reconcileOne.
func reconcileProjects(stateDir string) {
	projects := filepath.Join(stateDir, "projects")
	entries, err := os.ReadDir(projects)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		projDir := filepath.Join(projects, e.Name())
		ids, err := ticket.TicketIDs(projDir)
		if err != nil {
			continue
		}
		env := identity.Env{ProjectHome: projDir}
		for _, tid := range ids {
			_ = reconcileOne(io.Discard, env, tid, false, true)
		}
	}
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

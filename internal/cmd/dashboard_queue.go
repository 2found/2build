package cmd

// What the server does about Orca while nobody clicks: it keeps the list of
// sessions fresh for the poll, and starts queued tickets when their checkout
// is free.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/ticket"
)

const (
	orcaFreshFor = 3 * time.Second
	orcaTimeout  = 10 * time.Second
	queueEvery   = 10 * time.Second
	queueRetry   = 5 * time.Minute
)

// orcaCache is Orca's last answer about its sessions. It never opens the app.
type orcaCache struct {
	mu         sync.Mutex
	at         time.Time
	refreshing bool
	state      string // ready | closed | missing
	agents     []orca.Agent
}

// read is the last answer; an old one starts a refresh behind it.
func (c *orcaCache) read() (string, []orca.Agent) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.refreshing && time.Since(c.at) >= orcaFreshFor {
		c.refreshing = true
		go c.refresh()
	}
	return c.state, c.agents
}

func (c *orcaCache) refresh() {
	ctx, cancel := context.WithTimeout(context.Background(), orcaTimeout)
	defer cancel()
	_, agents, state := askOrca(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.state, c.agents, c.at, c.refreshing = state, agents, time.Now(), false
}

func askOrca(ctx context.Context) (*orca.Client, []orca.Agent, string) {
	client, err := orca.Probe(ctx)
	var agents []orca.Agent
	if err == nil {
		agents, err = client.Agents()
	}
	switch {
	case errors.Is(err, orca.ErrNotInstalled):
		return nil, nil, "missing"
	case err != nil:
		return nil, nil, "closed"
	}
	return client, agents, "ready"
}

// orcaAway is why nothing starts while Orca does not answer.
func orcaAway(err error) string {
	if errors.Is(err, orca.ErrNotInstalled) {
		return "Orca is not installed"
	}
	return "Orca is not open"
}

// queueState is what the runner knows about queued tickets, by project/ticket.
// None of it is on disk but a failure's reason.
type queueState struct {
	mu     sync.Mutex
	why    map[string]string
	failed map[string]time.Time // when a start last failed
}

// waiting is why a queued ticket has not started.
func (q *queueState) waiting(project, id string) string {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.why[project+"/"+id]
}

func (s *dashServer) runQueue() {
	for range time.Tick(queueEvery) {
		s.stepQueue()
	}
}

// stepQueue starts the oldest queued ticket of every project whose checkout is
// free, and records why the others wait.
func (s *dashServer) stepQueue() {
	defer func() {
		if p := recover(); p != nil {
			dashErr(fmt.Sprintf("queue: %v", p))
		}
	}()
	queued := s.store.Queued(s.options())
	why := map[string]string{}
	defer func() {
		s.queue.mu.Lock()
		defer s.queue.mu.Unlock()
		s.queue.why = why
	}()
	if len(queued) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	client, agents, state := askOrca(ctx)
	var open map[string]bool
	if state == "ready" {
		var err error
		if open, err = openTerminals(client); err != nil {
			state = "closed"
		}
	}
	for project, tickets := range queued {
		slices.SortFunc(tickets, func(a, b *dashboard.Ticket) int {
			return strings.Compare(a.Line.At+a.ID, b.Line.At+b.ID)
		})
		dir := s.projectDir(project)
		held := ""
		switch {
		case state == "missing":
			held = orcaAway(orca.ErrNotInstalled)
		case state != "ready":
			held = orcaAway(orca.ErrNotResponding)
		case dir == "":
			held = "the project's folder is not known: add it again"
		}
		for _, t := range tickets {
			if t.Control != nil {
				continue // paused: it keeps its place
			}
			key := project + "/" + t.ID
			if held != "" && startable(t.Status) {
				why[key] = held
				continue
			}
			reason, started := s.startQueued(client, project, t.ID, dir, agents, open)
			why[key] = reason
			if started {
				held = "waits its turn"
			}
		}
	}
}

// startQueued starts one ticket, unless it cannot be started now; it then says
// why.
func (s *dashServer) startQueued(client *orca.Client, project, id, dir string, agents []orca.Agent, open map[string]bool) (why string, started bool) {
	st, err := s.ticketStore(project, id)
	if err != nil {
		return err.Error(), false
	}
	lineMu.Lock()
	defer lineMu.Unlock()
	// Read again: a button may have started or stopped it since the walk.
	doc := ticket.ReadDoc(st.IndexPath())
	e := readLine(doc)
	if e.State != lineQueued || doc.Get("control.state") != "" {
		return "", false
	}
	if !startable(doc.Get("status")) {
		// Someone began it without the queue.
		if err := writeLine(st, lineEntry{}); err != nil {
			dashErr(err.Error())
		}
		return "", false
	}
	if lead := lineLead(doc); lead != "" {
		return fmt.Sprintf("team %s starts this ticket", lead), false
	}
	key := project + "/" + id
	if at, failed := s.queue.failed[key]; failed && time.Since(at) < queueRetry {
		return e.Why, false
	}
	_, err = lineStart(client, st, dir, e.Auto, false)
	switch {
	case err == nil:
		delete(s.queue.failed, key)
		return "", true
	case isTaken(err), errors.Is(err, errLineRunning):
		return err.Error(), false
	}
	dashErr(fmt.Sprintf("queue: %s did not start: %v", id, err))
	if s.queue.failed == nil {
		s.queue.failed = map[string]time.Time{}
	}
	s.queue.failed[key] = time.Now()
	if e.Why != err.Error() {
		e.Why = err.Error()
		if werr := writeLine(st, e); werr != nil {
			dashErr(werr.Error())
		}
	}
	return e.Why, false
}

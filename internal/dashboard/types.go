package dashboard

import (
	"encoding/json"

	"github.com/2found/2build/internal/ticket"
)

// The poll, `GET /api/snapshot` schema 3. It carries no clock value: the same
// facts give the same bytes, which is what its ETag rests on.

// Snapshot is the whole poll.
type Snapshot struct {
	Schema  int    `json:"schema"`
	Version string `json:"version,omitempty"`
	Home    Home   `json:"home"`
	// Line is the built-in factory, for every project that has none of its own.
	Line     map[string]any      `json:"line"`
	Projects map[string]*Project `json:"projects"`
	Workers  []Worker            `json:"workers"`
	Teams    []Team              `json:"teams"`
	Warnings []Warning           `json:"warnings"`
	// Orca is "ready", "closed" or "missing"; "" when nobody asks Orca.
	Orca string `json:"orca,omitempty"`
}

// Home is where the dashboard was launched; both are "" outside a repository.
type Home struct {
	Project string `json:"project"`
	Dir     string `json:"dir"`
}

// Project is one project's block.
type Project struct {
	Dir     string         `json:"dir,omitempty"`
	Factory map[string]any `json:"factory,omitempty"` // only its own, or a broken one
	Flow    map[string]any `json:"flow,omitempty"`
	Upkeep  map[string]any `json:"upkeep,omitempty"`
	Next    string         `json:"next,omitempty"` // the first open item of its backlog, as a request
	Tickets []*Ticket      `json:"tickets"`
}

// Ticket is one row: the record, what the plan derives from the whole project,
// the run and the place on the floor.
type Ticket struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Status    string   `json:"status"`
	Kind      string   `json:"kind,omitempty"` // "" is plain work
	Parent    string   `json:"parent,omitempty"`
	Children  []string `json:"children,omitempty"`
	Size      string   `json:"size,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Branch    string   `json:"branch,omitempty"`
	Role      string   `json:"role,omitempty"`
	Person    string   `json:"person,omitempty"`
	Product   string   `json:"product,omitempty"`
	Labels    []string `json:"labels,omitempty"`
	Milestone string   `json:"milestone,omitempty"`
	Phase     string   `json:"phase,omitempty"` // the planning phase's id
	Start     string   `json:"start,omitempty"`
	Due       string   `json:"due,omitempty"`
	DoneAt    string   `json:"done_at,omitempty"`
	CreatedAt string   `json:"created_at,omitempty"`
	UpdatedAt string   `json:"updated_at,omitempty"`
	BlockedBy []string `json:"blocked_by,omitempty"`
	Ready     bool     `json:"ready,omitempty"`
	CheckDue  string   `json:"check_due,omitempty"`
	Overdue   bool     `json:"check_overdue,omitempty"`
	Loop      any      `json:"loop,omitempty"`
	// Blank is a record with no title, requirement or plan.
	Blank    bool      `json:"blank,omitempty"`
	Control  *Control  `json:"control,omitempty"`
	Approval *Approval `json:"approval,omitempty"`
	Run      *Run      `json:"run,omitempty"`
	Floor    *Floor    `json:"floor,omitempty"`
	Line     *Line     `json:"line,omitempty"`
}

// Line is how the ticket gets an agent (index.json's `line`).
type Line struct {
	State    string `json:"state"`
	At       string `json:"at,omitempty"`
	Auto     bool   `json:"auto,omitempty"` // builds without asking for a design go
	Session  string `json:"session,omitempty"`
	Terminal string `json:"terminal,omitempty"`
	Why      string `json:"why,omitempty"` // why a queued ticket waits
}

// What Line.State can be.
const (
	LineQueued  = "queued"
	LineStarted = "started"
	LineTaken   = "taken"
)

// LineOf reads a ticket's `line`; its State is "" when there is none.
func LineOf(d ticket.Doc) (l Line) {
	b, _ := json.Marshal(d.Value("line"))
	_ = json.Unmarshal(b, &l)
	return l
}

// Control is the human's override on top of the status.
type Control struct {
	State       string `json:"state"`
	PriorStatus string `json:"prior_status,omitempty"`
	Note        string `json:"note,omitempty"`
	Actor       string `json:"actor,omitempty"`
	At          string `json:"at,omitempty"`
}

// Approval is the decision asked for, without its comments.
type Approval struct {
	State       string `json:"state"`
	Kind        string `json:"kind,omitempty"`
	Note        string `json:"note,omitempty"`
	RequestedBy string `json:"requested_by,omitempty"`
	At          string `json:"at,omitempty"`
}

// Run is the checkpoint of a ticket that is not closed.
type Run struct {
	Workflow  string `json:"workflow,omitempty"`
	Step      string `json:"step,omitempty"`
	Status    string `json:"status,omitempty"`
	Note      string `json:"note,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// Floor is where a ticket stands in its factory.
type Floor struct {
	Stage string `json:"stage"`
	State string `json:"state"`
	Since string `json:"since,omitempty"`
	Gate  string `json:"gate,omitempty"`
	Why   string `json:"why,omitempty"`
}

// Worker is a session or a Team Dispatch at work.
type Worker struct {
	ID       string    `json:"id"`
	Project  string    `json:"project,omitempty"`
	Ticket   string    `json:"ticket,omitempty"`
	Stage    string    `json:"stage,omitempty"`
	Harness  string    `json:"harness"`
	Model    string    `json:"model,omitempty"`
	Via      string    `json:"via"`
	Activity *Activity `json:"activity,omitempty"`
	Stuck    *Stuck    `json:"stuck,omitempty"`
	SeenAt   string    `json:"seen_at,omitempty"`
	// Title and Terminal are Orca's; Asks says the agent stopped for a person.
	Title    string `json:"title,omitempty"`
	Terminal string `json:"terminal,omitempty"`
	Asks     bool   `json:"asks,omitempty"`
}

// Activity is a session's last kind of work.
type Activity struct {
	Kind string `json:"kind"`
	At   string `json:"at"`
}

// Stuck is why a worker is not moving.
type Stuck struct {
	Since string `json:"since,omitempty"`
	Why   string `json:"why"`
}

// Team is one lead record. Its liveness is graded by the screen from the raw
// stamps: an age written here would be stale when read.
type Team struct {
	ID             string `json:"id"`
	Owner          string `json:"owner,omitempty"`
	ProjectDir     string `json:"project_dir,omitempty"`
	WorkspaceDir   string `json:"workspace_dir,omitempty"`
	WorkspaceRef   string `json:"workspace_ref,omitempty"`
	WorkspaceTitle string `json:"workspace_title,omitempty"`
	Session        string `json:"session,omitempty"`
	Status         string `json:"status,omitempty"`
	Heartbeat      string `json:"heartbeat,omitempty"`
	Unreachable    string `json:"unreachable,omitempty"`
	Assigned       int    `json:"assigned,omitempty"`
}

// Warning is a record that could not be read.
type Warning struct {
	Project string `json:"project"`
	Ticket  string `json:"ticket,omitempty"`
	Reason  string `json:"reason"`
}

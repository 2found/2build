package cmd

// The dashboard's way in: what is still missing on this machine, adding a
// project, asking for work, and handing the finished work over.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/orca"
	"github.com/2found/2build/internal/slug"
	"github.com/2found/2build/internal/ticket"
)

func (s *dashServer) startRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/setup", s.handleSetup)
	m.HandleFunc("POST /api/orca/open", s.handleOrcaOpen)
	m.HandleFunc("POST /api/folder", s.handlePickFolder)
	m.HandleFunc("POST /api/projects", s.handleAddProject)
	m.HandleFunc("POST /api/projects/{project}/setup", s.handleSetupProject)
	m.HandleFunc("POST /api/requests", s.handleRequest)
	m.HandleFunc("POST /api/tickets/{project}/{ticket}/start", s.handleStart)
	m.HandleFunc("POST /api/tickets/{project}/{ticket}/take", s.handleTake)
	m.HandleFunc("POST /api/sessions/{handle}/show", s.handleShowSession)
}

var errNoFolder = errors.New("the project's folder is not known: add it again")

type setupProject struct {
	Slug  string `json:"slug"` // "" until it is added
	Name  string `json:"name"`
	Dir   string `json:"dir"`
	Ready bool   `json:"ready"` // nothing left for an agent to learn about it
}

// handleSetup says what a person still has to do before the first request.
func (s *dashServer) handleSetup(w http.ResponseWriter, _ *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	state := "ready"
	projects := s.knownProjects()
	c, err := orca.Probe(ctx)
	switch {
	case errors.Is(err, orca.ErrNotInstalled):
		state = "missing"
	case err != nil:
		state = "closed"
	default:
		repos, _ := c.Repos()
		for _, r := range repos {
			known := slices.ContainsFunc(projects, func(p setupProject) bool { return p.Dir == r.Path })
			if !known && isDir(r.Path) {
				projects = append(projects, setupProject{Name: r.Name, Dir: r.Path, Ready: projectReady(r.Path)})
			}
		}
	}
	p := lineAgent()
	agentState := map[string]string{"name": p.Name, "state": "ready"}
	if err := p.Preflight(); err != nil {
		agentState["state"], agentState["fix"] = "missing", p.Install
	} else if (p.Name == "claude" && !pluginCached()) || (p.Name == "codex" && !codexPluginCached()) {
		agentState["state"], agentState["fix"] = "plugin", "bbs install "+p.Name
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"orca": state, "agent": agentState, "projects": projects,
		"pick_folder": runtime.GOOS == "darwin",
	})
}

// projectReady: there is nothing for an agent to learn, because one has written
// it down or because the project is still empty.
func projectReady(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, ".babysit", "qa.yaml")); err == nil {
		return true
	}
	return !prints("git", "-C", dir, "ls-files") && !prints("git", "-C", dir, "ls-files", "-o", "--exclude-standard", "--directory")
}

// prints reports whether a command writes anything, without waiting for all of
// it: a big repository lists for a while.
func prints(name string, args ...string) bool {
	cmd := exec.Command(name, args...)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return false
	}
	n, _ := out.Read(make([]byte, 1))
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return n > 0
}

// knownProjects are the projects bbs has a folder for.
func (s *dashServer) knownProjects() []setupProject {
	out := []setupProject{}
	entries, _ := os.ReadDir(filepath.Join(s.stateDir, "projects"))
	for _, e := range entries {
		if dir := s.projectDir(e.Name()); dir != "" {
			out = append(out, setupProject{Slug: e.Name(), Name: filepath.Base(dir), Dir: dir, Ready: projectReady(dir)})
		}
	}
	return out
}

// projectDir is the checkout recorded for a project, "" when it is gone.
func (s *dashServer) projectDir(project string) string {
	if !idRe.MatchString(project) {
		return ""
	}
	return s.store.ProjectDir(s.options(), project)
}

func (s *dashServer) handleOrcaOpen(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r) {
		return
	}
	if _, err := orca.Preflight(); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"orca": "ready"})
}

// handlePickFolder opens the system's folder dialog: a browser cannot tell a
// page where a folder is.
func (s *dashServer) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r) {
		return
	}
	out, err := exec.CommandContext(r.Context(), "osascript",
		"-e", "activate",
		"-e", `POSIX path of (choose folder with prompt "2factory")`).Output()
	if err != nil {
		// Cancelled: nothing was chosen, and nothing is wrong.
		writeJSON(w, http.StatusOK, map[string]string{"dir": ""})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"dir": filepath.Clean(strings.TrimSpace(string(out)))})
}

type addProjectReq struct {
	Dir string `json:"dir"`
	// Create makes the folder, and a git repository in it, when either is missing.
	Create bool `json:"create"`
}

func (s *dashServer) handleAddProject(w http.ResponseWriter, r *http.Request) {
	var req addProjectReq
	if !s.guard(w, r) || !decode(w, r, &req) {
		return
	}
	dir := req.Dir
	if rest, ok := strings.CutPrefix(dir, "~/"); ok {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(dir) {
		writeErr(w, http.StatusBadRequest, "give the folder's full path")
		return
	}
	if req.Create {
		if err := createRepo(dir); err != nil {
			writeErr(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
	}
	root, err := checkoutOf(dir)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error(), "code": "not_git"})
		return
	}
	project, err := s.addProject(root)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"project": project, "dir": root, "ready": projectReady(root)})
}

// createRepo leaves a repository with one commit at dir, so that work has a
// base. A folder that already belongs to a repository is left as it is.
func createRepo(dir string) error {
	if home, _ := os.UserHomeDir(); filepath.Clean(dir) == filepath.Clean(home) {
		return errors.New("choose a folder of its own, not the home folder")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	inside, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if _, err := checkoutOf(dir); err == nil && len(inside) > 0 {
		return nil
	}
	for _, args := range [][]string{{"init", "-b", "main"}, {"commit", "--allow-empty", "-m", "init"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// addProject records the checkout. Orca learns the folder with its first
// session. A project without a remote is named by its folder, so a second
// folder of that name is refused: it would take over the first one's tickets.
func (s *dashServer) addProject(root string) (string, error) {
	info, err := slug.ResolveIn(root)
	if err != nil || info.Slug == "" {
		return "", fmt.Errorf("cannot name the project in %s", root)
	}
	home := filepath.Join(s.stateDir, "projects", info.Slug)
	if err := os.MkdirAll(filepath.Join(home, "tickets"), 0o755); err != nil {
		return "", err
	}
	if was := identity.ProjectDir(home); was != "" && was != root && isDir(was) {
		if remote := gitOutIn(root, "remote", "get-url", "origin"); remote == "" || remote != gitOutIn(was, "remote", "get-url", "origin") {
			return "", fmt.Errorf("%s is already a project called %s: rename one of the two folders", was, info.Slug)
		}
	}
	if err := identity.SetProjectDir(home, root); err != nil {
		return "", err
	}
	return info.Slug, nil
}

// handleSetupProject has an agent write down how the project runs and is checked.
func (s *dashServer) handleSetupProject(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r) {
		return
	}
	dir := s.projectDir(r.PathValue("project"))
	if dir == "" {
		writeErr(w, http.StatusConflict, errNoFolder.Error())
		return
	}
	c, err := orca.Preflight()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	lineMu.Lock()
	defer lineMu.Unlock()
	prompt := lineAgent().SkillRef("setup-project")
	if !prints("git", "-C", dir, "ls-files") {
		// The page made this repository around files that were there before.
		prompt += " First save the files that are already here: write a .gitignore that leaves out secrets, dependencies and build output, then commit the rest."
	}
	e, err := openSession(c, nil, dir, "Set up "+filepath.Base(dir), prompt)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"terminal": e.Terminal})
}

type requestReq struct {
	Project string `json:"project"`
	Text    string `json:"text"`
	Auto    bool   `json:"auto"`
	Shelf   bool   `json:"shelf"` // keep it for later
}

// handleRequest is the one box a person types in: a ticket, and an agent on it.
func (s *dashServer) handleRequest(w http.ResponseWriter, r *http.Request) {
	var req requestReq
	if !s.guard(w, r) || !decode(w, r, &req) {
		return
	}
	env, err := s.projectEnv(req.Project)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	st, err := seedTicket(env, "", req.Text)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	out := startAnswer{Ticket: st.Env.Ticket}
	if !req.Shelf {
		// The ticket is saved whatever happens next, so a failed start is an
		// answer, not an error: nothing the person typed is lost.
		if out, _, err = s.startTicket(st, req.Auto, false); err != nil {
			out.Why = err.Error()
		}
	}
	writeJSON(w, http.StatusOK, out)
}

type startAnswer struct {
	Ticket   string `json:"ticket"`
	Line     string `json:"line"` // "" when no agent has it and none is coming
	Why      string `json:"why,omitempty"`
	Terminal string `json:"terminal,omitempty"`
}

type startReq struct {
	Auto *bool `json:"auto"` // absent: as it was asked for
	Now  bool  `json:"now"`  // start although the checkout is taken
}

func (s *dashServer) handleStart(w http.ResponseWriter, r *http.Request) {
	var req startReq
	st, ok := s.ticketReq(w, r, &req)
	if !ok {
		return
	}
	auto := readLine(ticket.ReadDoc(st.IndexPath())).Auto
	if req.Auto != nil {
		auto = *req.Auto
	}
	out, code, err := s.startTicket(st, auto, req.Now)
	if err != nil {
		writeErr(w, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// startTicket starts the ticket, or queues it and says why it waits.
func (s *dashServer) startTicket(st *ticket.Store, auto, now bool) (startAnswer, int, error) {
	out := startAnswer{Ticket: st.Env.Ticket}
	if lead := lineLead(ticket.ReadDoc(st.IndexPath())); lead != "" {
		return out, http.StatusConflict, fmt.Errorf("team %s starts this ticket", lead)
	}
	if status := ticket.ReadDoc(st.IndexPath()).Get("status"); !startable(status) {
		return out, http.StatusConflict, fmt.Errorf("%s is %s: only work that has not begun can be started", st.Env.Ticket, status)
	}
	dir := s.projectDir(st.Env.Slug)
	if dir == "" {
		return out, http.StatusConflict, errNoFolder
	}
	lineMu.Lock()
	defer lineMu.Unlock()
	var e lineEntry
	c, err := orca.Preflight()
	if err == nil {
		e, err = lineStart(c, st, dir, auto, now)
	} else if now {
		return out, http.StatusBadGateway, err
	} else {
		err = lineTakenError(orcaAway(err)) // the queue starts it once Orca answers
	}
	switch {
	case isTaken(err):
		out.Why = err.Error()
		e = lineEntry{State: lineQueued, At: time.Now().UTC().Format(time.RFC3339), Auto: auto}
		if err := writeLine(st, e); err != nil {
			return out, http.StatusInternalServerError, err
		}
	case errors.Is(err, errLineRunning):
		return out, http.StatusConflict, err
	case err != nil:
		return out, http.StatusUnprocessableEntity, err
	}
	out.Line, out.Terminal = e.State, e.Terminal
	return out, 0, nil
}

func (s *dashServer) handleTake(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Release bool `json:"release"`
	}
	st, ok := s.ticketReq(w, r, &req)
	if !ok {
		return
	}
	dir := s.projectDir(st.Env.Slug)
	c, err := orca.Preflight()
	if err == nil && dir == "" {
		err = errNoFolder
	}
	lineMu.Lock()
	defer lineMu.Unlock()
	if err == nil {
		err = lineTake(c, st, dir, req.Release)
	}
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ticket": st.Env.Ticket, "line": lineTaken})
}

// handleShowSession brings a session's tab up in Orca.
func (s *dashServer) handleShowSession(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r) {
		return
	}
	c, err := orca.Preflight()
	if err == nil {
		err = c.Focus(r.PathValue("handle"))
	}
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("open", "-a", "Orca").Run()
	}
	writeJSON(w, http.StatusOK, map[string]string{"shown": r.PathValue("handle")})
}

// seedTicket writes a new ticket with its requirement.
func seedTicket(env identity.Env, title, requirement string) (*ticket.Store, error) {
	if strings.TrimSpace(requirement) == "" {
		return nil, errors.New("say what should be done")
	}
	if title = strings.TrimSpace(title); title == "" {
		title = firstLineOf(requirement)
	}
	env.Ticket = newTicketID()
	st := ticket.New(env)
	st.EnsureDirs()
	err := withLock(st, func() error {
		body := requirementBody(title, requirement)
		if err := os.WriteFile(filepath.Join(st.Home(), "requirement.md"), []byte(body), 0o644); err != nil {
			return err
		}
		doc := st.LoadForMutate()
		doc.EnsureDefaults(env.Ticket)
		doc.Set("id", env.Ticket)
		doc.Set("title", title)
		doc.Set("pointers.requirement", "requirement.md")
		if err := ticket.WriteDoc(st.IndexPath(), doc); err != nil {
			return err
		}
		st.HistoryAppendExtra("ticket_initialized", actorRole(), "")
		st.HistoryAppendExtra("requirement_seeded", actorRole(), "")
		return nil
	})
	if err != nil {
		return nil, err
	}
	return st, seedCheckpoint(env, "")
}

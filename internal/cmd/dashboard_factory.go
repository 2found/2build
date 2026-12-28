package cmd

// What the command layer adds to the dashboard for the factory floor: the
// callbacks dashboard.Compose cannot reach by itself, for both transports.

import (
	"fmt"
	"net/http"

	"github.com/2found/2build/internal/dashboard"
	"github.com/2found/2build/internal/factory"
)

// factoryCache keeps each project's factory between polls, and the last good
// version of one whose files broke.
var factoryCache factory.Cache

// flowBlock answers projects.<slug>.flow; factory_flow.go sets it.
var flowBlock func(repoDir string, static bool) map[string]any

// factoryOptions sets the floor's callbacks, for the served poll and data.js.
func factoryOptions(o *dashboard.Options) {
	o.Factory = factoryCache.Get
	home := o.StateDir
	o.TeamWorkers = func() []dashboard.TeamWorker { return teamWorkers(home) }
	o.Flow = flowBlock
	o.Upkeep = upkeepBlock
}

// factoryRoutes registers the factory's write endpoints.
func (s *dashServer) factoryRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /api/projects/{project}/upkeep", s.handleUpkeepSet)
	m.HandleFunc("POST /api/projects/{project}/upkeep/run", s.handleUpkeepRun)
}

// upkeepTarget resolves {project} to the repository its upkeep works in and
// its upkeep tickets. ok=false means the response is written.
func (s *dashServer) upkeepTarget(w http.ResponseWriter, r *http.Request) (project, repo string, fixes []dashboard.UpkeepFix, ok bool) {
	project = r.PathValue("project")
	if _, err := s.projectEnv(project); err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	o := upkeepOptions(s.stateDir)
	o.CurrentSlug, o.CurrentDir = s.currentSlug, s.currentDir
	dir, fixes := dashboard.ProjectUpkeep(o, project)
	if dir != "" {
		repo = upkeepRepo(dir)
		// The unit and the run go by the repository, so it must be this
		// project's.
		if slug, err := upkeepProject(repo); err == nil && slug == project {
			return project, repo, fixes, true
		}
	}
	writeErr(w, http.StatusConflict, fmt.Sprintf(
		"no repository folder is known for %q — start the dashboard inside it", project))
	return "", "", nil, false
}

func (s *dashServer) handleUpkeepSet(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r) {
		return
	}
	var req struct {
		On *bool `json:"on"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.On == nil {
		writeErr(w, http.StatusBadRequest, `the body is {"on": true} or {"on": false}`)
		return
	}
	project, repo, fixes, ok := s.upkeepTarget(w, r)
	if !ok {
		return
	}
	var err error
	if *req.On {
		u := upkeepUnitAt(repo)
		agentName, _ := u.settings() // a repeat keeps the agent already chosen
		_, err = upkeepOn(repo, agentName)
	} else {
		err = upkeepUnitAt(repo).uninstall()
	}
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, upkeepBlock(project, repo, fixes))
}

// handleUpkeepRun starts one round, detached. What would make it stop at once
// is answered here, where the person can read it.
func (s *dashServer) handleUpkeepRun(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r) {
		return
	}
	project, repo, fixes, ok := s.upkeepTarget(w, r)
	if !ok {
		return
	}
	u := upkeepUnitAt(repo)
	if u.kind == "" {
		writeErr(w, http.StatusUnprocessableEntity, upkeepUnsupported)
		return
	}
	if upkeepRunning(project) {
		writeErr(w, http.StatusConflict, "an upkeep run is already going")
		return
	}
	if err := upkeepOpenFix(fixes); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	agentName, _ := u.settings()
	p, err := upkeepAgent(agentName)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := upkeepDetach(upkeepLog(project), "factory", "upkeep", "run", "--agent", p.Name, "--dir", repo); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"started": true, "log": upkeepLog(project)})
}

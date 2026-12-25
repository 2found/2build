package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/ticket"
)

// A launch with --profile is one step for the lead: it picks the model and
// route, reserves machine capacity and starts the worker. When the machine is
// busy the request stays on the Task, and the batch watcher starts it once
// there is room. Before this, a queued Task had nothing to wake the lead for
// it: the lead ended its turn as told and the project stood still.

// selectForemanModel resolves the tier and model binding the policy of dir's
// repository gives an assignment.
func selectForemanModel(dir, agent, complexity, phaseClass string) (string, config.ModelBinding, error) {
	if root := gitOutIn(dir, "rev-parse", "--show-toplevel"); root != "" {
		dir = root
	}
	policy, err := config.LoadForemanModels(dir)
	if err != nil {
		return "", config.ModelBinding{}, err
	}
	if complexity == "critical" {
		complexity = "hard"
	}
	return policy.Select(agent, complexity, phaseClass)
}

// routeLaunch fills kv's model and effort from the policy, validates the route
// and records it on the ticket. The classification flags are consumed, so a
// queued launch is not routed again when the watcher retries it.
func routeLaunch(t foreman.Task, kv map[string]string) error {
	if kv["complexity"] == "" && kv["phase-class"] == "" {
		return nil
	}
	kv["complexity"] = orDefault(kv["complexity"], "normal")
	kv["phase-class"] = orDefault(kv["phase-class"], "normal")
	// The primary checkout, because an untracked settings file is not in a worktree.
	repo := kv["worktree"]
	if primary, ok := git.PrimaryWorktreeIn(repo); ok {
		repo = primary
	}
	tier, binding, err := selectForemanModel(repo, strings.ToLower(strings.TrimSpace(kv["agent"])), kv["complexity"], kv["phase-class"])
	if err != nil {
		return err
	}
	kv["selected-tier"], kv["override-provenance"] = tier, "none"
	if kv["model"] != "" || kv["effort"] != "" {
		kv["override-provenance"] = "launch"
	}
	kv["model"] = orDefault(kv["model"], binding.Model)
	kv["effort"] = orDefault(kv["effort"], binding.Effort)
	route, err := resolveForemanRoute(kv)
	if err != nil {
		return err
	}
	if route.LaunchMode == "native-terminal" && kv["terminal"] == "" {
		return fmt.Errorf("agent %s starts in its own terminal: create it as worker-routing-omp.md says and pass --terminal", kv["agent"])
	}
	if _, err := appendForemanHandoff(t.Ticket, t.ID, "route", routeHandoff{Ticket: t.Ticket, Task: t.ID, Route: route}); err != nil {
		return fmt.Errorf("cannot persist route evidence: %w", err)
	}
	if buildsTicket(t.Kind) {
		if err := pinTicketRoute(t.Ticket, kv); err != nil {
			return fmt.Errorf("cannot pin the ticket route: %w", err)
		}
	}
	for _, key := range []string{"complexity", "phase-class", "hard-reason", "selected-tier", "override-provenance"} {
		delete(kv, key)
	}
	return nil
}

// ticketRoutePins are the pointers holding a ticket's one route.
var ticketRoutePins = map[string]string{"agent": "worker_agent", "model": "worker_model", "effort": "worker_effort"}

func pinTicketRoute(id string, kv map[string]string) error {
	st := storeForTicket(resolveProject(), id)
	st.EnsureDirs()
	return withLock(st, func() error {
		doc := st.LoadForMutate()
		for flag, pin := range ticketRoutePins {
			doc.Set("pointers."+pin, kv[flag])
		}
		return ticket.WriteDoc(st.IndexPath(), doc)
	})
}

// followTicketRoute gives a follow-up launched without a route the one its
// ticket was built on.
func followTicketRoute(t foreman.Task, kv map[string]string) {
	if !buildsTicket(t.Kind) || kv["agent"] != "" || kv["model"] != "" || kv["complexity"] != "" || kv["phase-class"] != "" {
		return
	}
	doc := ticket.ReadDoc(storeForTicket(resolveProject(), t.Ticket).IndexPath())
	for flag, pin := range ticketRoutePins {
		if v := doc.Get("pointers." + pin); v != "" && kv[flag] == "" {
			kv[flag] = v
		}
	}
}

// admitLaunch reserves the launch's capacity. Without room it keeps the
// request on the Task and reports false: nothing was started, nothing failed.
func admitLaunch(t foreman.Task, kv map[string]string) (bool, error) {
	status, quota, err := reserveCapacity(t.Foreman, map[string]string{
		"ticket": t.Ticket, "task": t.ID, "profile": kv["profile"], "agent": kv["agent"], "host": kv["host"],
	}, t.Queued != nil)
	if err != nil {
		return false, err
	}
	if status.Admission == "reserved" {
		return true, nil
	}
	reason := status.Reason
	if quota.Status == "deferred" {
		reason = "quota: " + quota.Reason
	}
	if _, err := foreman.UpdateTask(t.ID, func(t *foreman.Task) error {
		since := foreman.Now()
		if t.Queued != nil {
			since = t.Queued.Since
		}
		t.Queued = &foreman.QueuedLaunch{Flags: kv, Since: since, Reason: reason}
		return nil
	}); err != nil {
		return false, err
	}
	fmt.Println("TASK=" + t.ID)
	fmt.Println("ADMISSION=queued")
	fmt.Println("REASON=" + reason)
	fmt.Println("NEXT=hand it to `bbs team batch` with the rest; the watcher launches it when there is room")
	return false, nil
}

// releaseLaunchLease gives back the capacity of a launch that started nothing.
func releaseLaunchLease(t foreman.Task) {
	broker := newResourceBroker()
	status, err := broker.Status(0)
	if err != nil {
		return
	}
	for _, lease := range status.Leases {
		if lease.ForemanID == t.Foreman && lease.Task == t.ID {
			_, _ = broker.Release(lease.ID)
		}
	}
}

// queuedLaunchTimeout bounds one retry: reserve, launch and verify.
const queuedLaunchTimeout = 2 * time.Minute

// runQueuedLaunch retries a queued launch as its own process, because the one
// watcher serves every project and a launch writes into its Task's project.
var runQueuedLaunch = func(t foreman.Task) error {
	cmd := exec.Command(selfBin(), "team", "task", "launch", t.ID)
	cmd.Dir = t.Queued.Flags["worktree"]
	cmd.Env = append(os.Environ(), "BABYSIT_TICKET="+t.Ticket)
	if t.ProjectHome != "" {
		cmd.Env = append(cmd.Env, "BABYSIT_PROJECT_HOME="+t.ProjectHome)
	}
	timer := time.AfterFunc(queuedLaunchTimeout, func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
	})
	defer timer.Stop()
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "foreman task launch:") {
			return fmt.Errorf("%s", strings.TrimSpace(line))
		}
	}
	return err
}

// batchStartQueued retries the batch's queued launches in order and stops at
// the first one that starts: load follows a new worker with a delay, so one a
// tick keeps a short dip from admitting the whole queue. It returns the lines
// to print and the attention a launch owes: one that cannot start, or one that
// has waited in this batch as long as a silent worker may.
func batchStartQueued(b *foremanBatch, o watchOpts, now time.Time) (lines, attention []string) {
	for _, m := range b.Tasks {
		t, err := foreman.LoadTask(m.Task)
		if err != nil || t.Queued == nil {
			continue
		}
		launchErr := runQueuedLaunch(t)
		if t, err = foreman.LoadTask(m.Task); err != nil {
			continue
		}
		if t.Queued == nil {
			return append(lines, "LAUNCHED "+m.Task+" — it was queued for capacity"), attention
		}
		key := ""
		if launchErr != nil {
			lines = append(lines, fmt.Sprintf("LAUNCH-FAILED %s — %v", m.Task, launchErr))
			key = "launch-failed:" + m.Task
		} else if since, err := time.Parse(time.RFC3339, max(t.Queued.Since, b.CreatedAt)); err == nil && now.Sub(since) >= batchLostAfter(o) {
			key = "queued:" + m.Task
		}
		if key != "" && !b.reported(key) {
			attention = append(attention, key)
		}
	}
	return lines, attention
}

// ticketHasWorker reports a Task of the ticket whose worker is running or
// queued to start.
func ticketHasWorker(id string) bool {
	for _, t := range foreman.ListTasks("") {
		if t.Ticket != id {
			continue
		}
		if d := t.Current(); t.Queued != nil || (d != nil && !foreman.DispatchSettled(d.Status)) {
			return true
		}
	}
	return false
}

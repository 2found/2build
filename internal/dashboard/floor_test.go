package dashboard

import (
	"testing"
	"time"

	"github.com/2found/2build/internal/factory"
	"github.com/2found/2build/internal/ticket"
)

func stamp(ago time.Duration) string { return time.Now().Add(-ago).UTC().Format(time.RFC3339) }

func cpAt(step, status string, ago time.Duration) map[string]interface{} {
	return map[string]interface{}{"step": step, "status": status, "updated_at": stamp(ago)}
}

func TestFloorStageOrder(t *testing.T) {
	f, _ := factory.Load("")
	stored := func(step, storedStep string) map[string]interface{} {
		return map[string]interface{}{"step": step, "stage": map[string]interface{}{"id": "removed", "step": storedStep}}
	}
	pending := func(kind string) ticket.Doc {
		return ticket.Doc{"status": "done", "approval": map[string]interface{}{"state": "pending", "kind": kind}}
	}
	for _, c := range []struct {
		name, kind, want string
		doc              ticket.Doc
		cp               map[string]interface{}
	}{
		{name: "gate beats done", doc: pending("release"), cp: stored("implement", "implement"), want: "qa"},
		{name: "a spec approval waits after plan", doc: pending("spec"), want: "plan"},
		{name: "an unknown approval kind is no stage", doc: pending("odd"), want: "release"},
		{name: "done is the last stage", doc: ticket.Doc{"status": "done"}, kind: "integration", want: "release"},
		{name: "dispatch kind beats the run", kind: "integration", cp: stored("implement", "implement"), want: "assemble"},
		{name: "stored stage, even a removed one", cp: stored("implement", "implement"), want: "removed"},
		{name: "a stage an older bbs left behind", cp: stored("qa", "implement"), want: "qa"},
		{name: "step", cp: map[string]interface{}{"step": "review-pr"}, want: "review"},
		{name: "unmatched step is build", cp: map[string]interface{}{"step": "something-new"}, want: "build"},
		{name: "in review without a run", doc: ticket.Doc{"status": "in_review"}, want: "release"},
		{name: "nothing yet", cp: map[string]interface{}{"revision": 1}, want: "intake"},
	} {
		if got := standsAt(f, &floorTicket{doc: c.doc, checkpoint: c.cp, kind: c.kind}); got != c.want {
			t.Errorf("%s: stage %q, want %q", c.name, got, c.want)
		}
	}
}

// The page is told which gate, since one stage can have several.
func TestFloorNamesTheGate(t *testing.T) {
	f, _ := factory.Load("")
	k := &floorTicket{doc: ticket.Doc{"approval": map[string]interface{}{"state": "pending", "kind": "release"}}, row: &Ticket{}}
	k.stage = standsAt(f, k)
	if floor := floorOf(k, time.Now()); floor.Gate != "release-go" || floor.Stage != "qa" {
		t.Errorf("floor = %v", floor)
	}
}

func TestFloorStateOrder(t *testing.T) {
	gate := map[string]interface{}{"state": "pending", "kind": "plan", "at": stamp(time.Hour)}
	paused := map[string]interface{}{"state": "paused", "at": stamp(time.Hour)}
	worker := []*floorWorker{{}}
	old := stamp(8 * 24 * time.Hour)
	for _, c := range []struct {
		name    string
		doc     ticket.Doc
		cp      map[string]interface{}
		workers []*floorWorker
		want    string // "" = not on the floor
	}{
		{name: "done beats paused", doc: ticket.Doc{"status": "done", "done_at": stamp(time.Hour), "control": paused, "approval": gate}, want: "done"},
		{name: "done long ago", doc: ticket.Doc{"status": "done", "done_at": old}},
		{name: "paused beats a gate", doc: ticket.Doc{"control": paused, "approval": gate}, want: "paused"},
		{name: "gate beats stuck", doc: ticket.Doc{"status": "blocked", "approval": gate}, want: "gate"},
		{name: "blocked ticket", doc: ticket.Doc{"status": "blocked"}, workers: worker, want: "stuck"},
		{name: "blocked run", cp: cpAt("qa", "blocked", time.Minute), workers: worker, want: "stuck"},
		{name: "a silent worker", workers: []*floorWorker{{stuckWhy: "silent"}}, want: "stuck"},
		{name: "run left in progress", cp: cpAt("qa", "in_progress", 3*time.Hour), want: "stuck"},
		{name: "handed over with the run left open", doc: ticket.Doc{"status": "in_review"}, cp: cpAt("qa", "in_progress", 3*time.Hour), want: "waiting"},
		{name: "somebody is still on it", cp: cpAt("qa", "in_progress", 3*time.Hour), workers: worker, want: "running"},
		{name: "quiet for under two hours", cp: cpAt("qa", "in_progress", time.Hour), want: "waiting"},
		{name: "abandoned over a week ago", cp: cpAt("qa", "in_progress", 8*24*time.Hour), want: "waiting"},
		{name: "a finished step is not stuck", cp: cpAt("plan", "done_step", 3*time.Hour), want: "waiting"},
		{name: "cancelled", doc: ticket.Doc{"status": "cancelled"}, workers: worker},
		{name: "cancelled by control", doc: ticket.Doc{"control": map[string]interface{}{"state": "cancelled"}}},
		{name: "duplicate", doc: ticket.Doc{"status": "duplicate"}},
		{name: "milestone", doc: ticket.Doc{"kind": "milestone"}, workers: worker},
		{name: "a quiet parent", doc: ticket.Doc{"children": []interface{}{"bs-kid"}}},
		{name: "a parent at a gate", doc: ticket.Doc{"children": []interface{}{"bs-kid"}, "approval": gate}, want: "gate"},
		{name: "a parent being worked", doc: ticket.Doc{"children": []interface{}{"bs-kid"}}, workers: worker, want: "running"},
	} {
		got := floorOf(&floorTicket{row: &Ticket{}, doc: c.doc, checkpoint: c.cp, workers: c.workers, stage: "qa"}, time.Now())
		state := ""
		if got != nil {
			state = got.State
		}
		if state != c.want {
			t.Errorf("%s: state %q, want %q", c.name, state, c.want)
		}
		if state == "stuck" && got.Why == "" {
			t.Errorf("%s: stuck without a reason", c.name)
		}
	}
}

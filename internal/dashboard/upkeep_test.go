package dashboard

import (
	"testing"

	"github.com/2found/2build/internal/ticket"
)

func TestUpkeepFixes(t *testing.T) {
	mk := func(id, at string, doc ticket.Doc) *floorTicket {
		return &floorTicket{id: id, doc: doc, row: obj{"title": "Weekly upkeep", "created_at": at}}
	}
	labelled := func(status string) ticket.Doc {
		return ticket.Doc{"status": status, "labels": []interface{}{"x", UpkeepLabel}}
	}
	cancelled := labelled("in_progress")
	cancelled["control"] = map[string]interface{}{"state": ticket.ControlCancelled}
	got := upkeepFixes([]*floorTicket{
		mk("bs-old", "2026-12-07T09:00:00Z", labelled("in_review")),
		mk("bs-other", "2026-12-28T09:00:00Z", ticket.Doc{"status": "backlog", "labels": []interface{}{"x"}}),
		mk("bs-new", "2026-12-21T09:00:00Z", labelled("done")),
		mk("bs-mid", "2026-12-14T09:00:00Z", cancelled),
	})
	want := []UpkeepFix{
		{Ticket: "bs-new", Title: "Weekly upkeep", At: "2026-12-21T09:00:00Z", Status: "done"},
		{Ticket: "bs-mid", Title: "Weekly upkeep", At: "2026-12-14T09:00:00Z", Status: "cancelled"},
		{Ticket: "bs-old", Title: "Weekly upkeep", At: "2026-12-07T09:00:00Z", Status: "in_review", Open: true},
	}
	if len(got) != len(want) {
		t.Fatalf("fixes = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("fix %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

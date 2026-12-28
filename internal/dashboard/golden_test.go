package dashboard

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

var updateGolden = flag.Bool("update-golden", false, "rewrite testdata/before_floor.json")

// put writes one file under the fixture state dir.
func put(t *testing.T, state, rel, body string) string {
	t.Helper()
	path := filepath.Join(state, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// aged sets a file's mtime to d ago.
func aged(t *testing.T, path string, d time.Duration) {
	t.Helper()
	at := time.Now().Add(-d)
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// TestSnapshotOnlyGainsFields holds every key the snapshot had before the floor
// facts to its old value. The golden file was written by the composer as it was
// then, so it must not be regenerated to make a change pass.
func TestSnapshotOnlyGainsFields(t *testing.T) {
	state := t.TempDir()
	t.Setenv("BABYSIT_HOME", state)
	tk := "projects/proj/tickets/bs-aaaa1111/"
	put(t, state, tk+"index.json", `{"id":"bs-aaaa1111","status":"in_progress","size":"m","updated_at":"2026-01-02T03:04:05Z","created_at":"2026-01-01T00:00:00Z","assignee":"fm-a","pointers":{"branch":"main","ticket_size":"m"},"approval":{"state":"pending","kind":"plan","at":"2026-01-02T00:00:00Z"}}`)
	put(t, state, tk+"requirement.md", "# Ship the floor\n")
	put(t, state, tk+"checkpoint.json", `{"schema_version":2,"ticket":"bs-aaaa1111","step":"implement","status":"in_progress","updated_at":"2026-01-02T03:04:05Z"}`)
	put(t, state, tk+"history.jsonl", `{"ts":"2026-01-01T00:00:00Z","event":"ticket_initialized"}`+"\n")
	put(t, state, tk+"manifest.yaml", "ticket: bs-aaaa1111\nrepos:\n  - name: proj\n    canonical: .\n")
	put(t, state, "projects/proj/analytics/skill-usage.jsonl", `{"ts":"2026-01-02T00:00:00Z","skill":"qa","outcome":"success","duration_s":3}`+"\n")
	put(t, state, "analytics/decisions.jsonl", `{"ts":"2026-01-02T00:00:00Z","decision":"go"}`+"\n")
	put(t, state, "analytics/skill-usage.jsonl", `{"ts":"2026-01-02T00:00:00Z","skill":"qa","agent_session":"11111111-2222","model":"opus"}`+"\n")
	put(t, state, "journal.log", "one line\n")
	aged(t, put(t, state, "sessions/cc-11111111-2222.yaml", "version: 1\nticket: bs-aaaa1111\ncwd: /nowhere\nstarted_at: 2026-01-02T00:00:00Z\n"), 5*time.Minute+30*time.Second)
	put(t, state, "foremen/fm-a.yaml", "id: fm-a\nproject_dir: /nowhere\nstatus: running\nheartbeat: 2026-01-02T00:00:00Z\n")

	got := canonical(t, state, Compose(Options{
		StateDir: state, Version: "1.0.0", SnapshotAt: "2026-01-02T03:04:05Z",
		CurrentSlug: "proj", DecisionsCap: 10, SkillEventsCap: 10, EmbedDetails: true,
	}))
	golden := filepath.Join("testdata", "before_floor.json")
	if *updateGolden {
		b, _ := json.MarshalIndent(got, "", " ")
		if err := os.WriteFile(golden, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	var want any
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	for _, diff := range missing("", want, got) {
		t.Error(diff)
	}
}

// canonical is the snapshot as a reader of the JSON sees it, with the fixture's
// folder named the same on every machine.
func canonical(t *testing.T, state string, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal([]byte(strings.ReplaceAll(string(b), state, "$STATE")), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// missing lists what want has that got lacks or changed; extra keys in got pass.
func missing(at string, want, got any) []string {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return []string{at + ": no longer an object"}
		}
		var out []string
		for k, v := range w {
			if gv, ok := g[k]; ok {
				out = append(out, missing(at+"."+k, v, gv)...)
			} else {
				out = append(out, at+"."+k+": gone")
			}
		}
		return out
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return []string{at + ": list changed length"}
		}
		var out []string
		for i := range w {
			out = append(out, missing(at+"."+strconv.Itoa(i), w[i], g[i])...)
		}
		return out
	default:
		if !reflect.DeepEqual(want, got) {
			return []string{at + ": value changed"}
		}
		return nil
	}
}

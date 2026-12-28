package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/2found/2build/internal/dashboard"
)

// sandboxServer builds a dashServer over a throwaway state dir holding one
// project with one ticket, and returns it plus that ticket's home.
func sandboxServer(t *testing.T) (*dashServer, string) {
	t.Helper()
	state := t.TempDir()
	t.Setenv("BABYSIT_HOME", state)
	home := filepath.Join(state, "projects", "proj", "tickets", "bs-aaaa1111")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	idx := `{"id":"bs-aaaa1111","status":"planned","title":"a ticket"}` + "\n"
	if err := os.WriteFile(filepath.Join(home, "index.json"), []byte(idx), 0o644); err != nil {
		t.Fatal(err)
	}
	return &dashServer{stateDir: state, distDir: t.TempDir(), version: "test",
		origin: "http://127.0.0.1:1234"}, home
}

func post(t *testing.T, s *dashServer, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, r)
	return w
}

func send(t *testing.T, s *dashServer, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func readIndex(t *testing.T, home string) map[string]interface{} {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("index.json is not valid JSON after the mutation: %v\n%s", err, b)
	}
	return m
}

func snapshot(t *testing.T, s *dashServer) dashboard.Snapshot {
	t.Helper()
	w := send(t, s, "GET", "/api/snapshot")
	var got dashboard.Snapshot
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("snapshot %d: %s", w.Code, w.Body)
	}
	return got
}

// An unchanged poll costs the browser no body; a write shows in the next one.
func TestSnapshotAnswers304UntilSomethingChanges(t *testing.T) {
	s, _ := sandboxServer(t)
	get := func(etag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/snapshot", nil)
		r.Header.Set("If-None-Match", etag)
		w := httptest.NewRecorder()
		s.mux().ServeHTTP(w, r)
		return w
	}
	first := get("")
	etag := first.Header().Get("ETag")
	if first.Code != 200 || etag == "" || first.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("%d %v", first.Code, first.Header())
	}
	if w := get(etag); w.Code != http.StatusNotModified || w.Body.Len() != 0 {
		t.Fatalf("unchanged: %d %s", w.Code, w.Body)
	}
	post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"pause"}`)
	if w := get(etag); w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"paused"`) {
		t.Fatalf("after a write: %d %s", w.Code, w.Body)
	}
}

// A page on a foreign name that resolves to 127.0.0.1 is same-origin to the
// browser, so reads are refused by Host, and writes by Origin too.
func TestOnlyTheDashboardsOwnHostIsAnswered(t *testing.T) {
	s, _ := sandboxServer(t)
	get := func(host, path string) int {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		return w.Code
	}
	for _, path := range []string{"/api/snapshot", "/api/log", "/api/setup", "/api/tickets/proj/bs-aaaa1111"} {
		for _, host := range []string{"evil.example:1234", "127.0.0.1:9", "127.0.0.1", "localhost.evil.example:1234"} {
			if code := get(host, path); code != http.StatusForbidden {
				t.Errorf("%s as %s: %d", path, host, code)
			}
		}
	}
	for _, host := range []string{"127.0.0.1:1234", "localhost:1234"} {
		if code := get(host, "/api/snapshot"); code != 200 {
			t.Errorf("%s: %d", host, code)
		}
	}
}

func TestLocalhostOriginMayWrite(t *testing.T) {
	s, _ := sandboxServer(t)
	for origin, want := range map[string]int{"http://localhost:1234": 200, "http://localhost:9": 403} {
		r := httptest.NewRequest("POST", "/api/tickets/proj/bs-aaaa1111/control", strings.NewReader(`{"action":"pause"}`))
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		s.mux().ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: %d %s", origin, w.Code, w.Body)
		}
	}
}

func TestStaticCaching(t *testing.T) {
	s, _ := sandboxServer(t)
	s.distFS = fstest.MapFS{"index.html": {Data: []byte("<html>")}, "assets/a.js": {Data: []byte("1")}}
	for path, want := range map[string]string{"/": "no-cache", "/assets/a.js": "public, max-age=31536000, immutable", "/assets/gone.js": ""} {
		if got := send(t, s, "GET", path).Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}

func TestLogRefusesAForeignProject(t *testing.T) {
	s, _ := sandboxServer(t)
	for path, want := range map[string]int{
		"/api/log": 200, "/api/log?project=all&limit=999999": 200, "/api/log?project=proj": 200,
		"/api/log?project=..%2f..": 400, "/api/log?project=nope": 400, "/api/log?limit=0": 400,
	} {
		if w := send(t, s, "GET", path); w.Code != want {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}

// The poll starts a reconcile behind itself. A corrupt index.json must survive
// that pass byte for byte and still be named: before the strict-read fix it was
// rewritten with a bare status.
func TestServedSnapshotKeepsCorruptIndexWarning(t *testing.T) {
	s, home := sandboxServer(t)
	s.reconcile = true
	corrupt := []byte(`{"id":"bs-aaaa1111","status":"triage",`)
	idx := filepath.Join(home, "index.json")
	mustWrite(t, idx, string(corrupt))
	// A signal that would advance a healthy ticket, so reconcile has a reason
	// to write if it misreads the corrupt file as an empty record.
	mustWrite(t, filepath.Join(home, "requirement.md"), "req\n")

	snapshot(t, s)
	s.reconciler.done.Wait()
	got, err := os.ReadFile(idx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, corrupt) {
		t.Fatalf("reconcile rewrote a malformed index.json:\n%s", got)
	}
	warnings := snapshot(t, s).Warnings
	if len(warnings) != 1 || warnings[0].Ticket != "bs-aaaa1111" || !strings.Contains(warnings[0].Reason, "corrupt index.json") {
		t.Fatalf("warnings = %+v", warnings)
	}
}

// A poll shows what the reconcile behind the one before it wrote, and a second
// pass does not start within the minute.
func TestReconcileRunsBehindThePoll(t *testing.T) {
	s, home := sandboxServer(t)
	s.reconcile = true
	mustWrite(t, filepath.Join(home, "index.json"), `{"id":"bs-aaaa1111","status":"triage"}`)
	mustWrite(t, filepath.Join(home, "plan.md"), "plan\n")
	snapshot(t, s)
	s.reconciler.done.Wait()
	if got := snapshot(t, s).Projects["proj"].Tickets[0].Status; got != "planned" {
		t.Fatalf("status = %q", got)
	}
	mustWrite(t, filepath.Join(home, "manifest.md"), "x\n")
	snapshot(t, s)
	s.reconciler.done.Wait()
	if got := readIndex(t, home)["status"]; got != "planned" {
		t.Errorf("a second pass ran at once: %v", got)
	}
}

func TestReadinessRejectsAnUnknownAction(t *testing.T) {
	s, _ := sandboxServer(t)
	w := send(t, s, "GET", "/api/tickets/proj/bs-aaaa1111/readiness?action=merge")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body)
	}
	if !strings.Contains(w.Body.String(), "action must be push, pr, land, or review") {
		t.Errorf("missing readiness action guidance: %s", w.Body)
	}
}

func TestCreateTicketWritesRequirementAndIndex(t *testing.T) {
	s, _ := sandboxServer(t)
	w := post(t, s, "/api/tickets", `{"project":"proj","requirement":"Make the thing work\nmore detail"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}

	body, err := os.ReadFile(resp["requirement"])
	if err != nil {
		t.Fatal(err)
	}
	// The typed text is preserved verbatim under the heading the lister needs
	// (TestACreatedRequirementCarriesAHeading covers the heading itself).
	if !strings.HasSuffix(string(body), "Make the thing work\nmore detail\n") {
		t.Errorf("requirement.md body: %q", body)
	}
	doc := readIndex(t, resp["home"])
	if doc["id"] != resp["ticket"] {
		t.Errorf("index id %v != %v", doc["id"], resp["ticket"])
	}
	if doc["title"] != "Make the thing work" {
		t.Errorf("title should default to the first requirement line, got %v", doc["title"])
	}
}

func TestCreateTicketNeedsARequirement(t *testing.T) {
	s, _ := sandboxServer(t)
	w := post(t, s, "/api/tickets", `{"project":"proj","requirement":"   "}`)
	if w.Code != 400 {
		t.Fatalf("blank requirement accepted: %d %s", w.Code, w.Body)
	}
}

func TestAssignWritesAssigneeAndReportsAnUnknownForeman(t *testing.T) {
	s, home := sandboxServer(t)
	w := post(t, s, "/api/tickets/proj/bs-aaaa1111/assign", `{"foreman":"fm-x"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if got := readIndex(t, home)["assignee"]; got != "fm-x" {
		t.Errorf("assignee = %v", got)
	}
	// No such foreman record exists — the assignment still lands, and the
	// response says why nothing was poked rather than failing the write.
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["wake"] != "unknown-foreman" {
		t.Errorf("wake = %v, want unknown-foreman", resp["wake"])
	}
}

func TestAssignRejectsATraversingForemanID(t *testing.T) {
	s, home := sandboxServer(t)
	w := post(t, s, "/api/tickets/proj/bs-aaaa1111/assign", `{"foreman":"../../etc/x"}`)
	if w.Code != 400 {
		t.Fatalf("traversing foreman id accepted: %d %s", w.Code, w.Body)
	}
	if got, ok := readIndex(t, home)["assignee"]; ok && got != nil {
		t.Errorf("assignee was written anyway: %v", got)
	}
}

// The control axis is separate from the status ladder: pausing must leave
// status exactly where it was, or resume has nothing to return to.
func TestPauseNeverWritesStatus(t *testing.T) {
	s, home := sandboxServer(t)
	if w := post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"pause","note":"waiting on design"}`); w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}

	doc := readIndex(t, home)
	if doc["status"] != "planned" {
		t.Errorf("status was overwritten: %v", doc["status"])
	}
	ctl, _ := doc["control"].(map[string]interface{})
	if ctl["state"] != "paused" || ctl["prior_status"] != "planned" || ctl["note"] != "waiting on design" {
		t.Errorf("control = %v", ctl)
	}

	// …and it is reversible.
	if w := post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"resume"}`); w.Code != 200 {
		t.Fatalf("resume: %d %s", w.Code, w.Body)
	}
	after := readIndex(t, home)
	if after["control"] != nil {
		t.Errorf("control not cleared: %v", after["control"])
	}
	if after["status"] != "planned" {
		t.Errorf("status changed across pause/resume: %v", after["status"])
	}
}

// A cancel on a paused ticket is a conflict, not a silent overwrite — and the
// message has to name the verb that clears what is actually set.
func TestControlConflictIs409AndNamesTheUndoVerb(t *testing.T) {
	s, _ := sandboxServer(t)
	post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"pause"}`)

	w := post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"cancel"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d: %s", w.Code, w.Body)
	}
	if !strings.Contains(w.Body.String(), "resume") {
		t.Errorf("conflict does not name the undo verb: %s", w.Body)
	}

	// Same for the clear side: restore must not un-pause.
	w = post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"restore"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("restore cleared a pause: %d %s", w.Code, w.Body)
	}
}

// Re-pausing an already-paused ticket is a no-op the UI treats as success, so
// the response still has to carry the rung the ticket is parked at — a blank
// status would blank the badge the dashboard just rendered.
func TestRepeatedPauseStillReportsTheStatus(t *testing.T) {
	s, _ := sandboxServer(t)
	post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"pause"}`)

	w := post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"pause"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var resp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["status"] != "planned" {
		t.Errorf("status = %q, want planned", resp["status"])
	}
}

// A ticket dir with no index.json is what a crashed create leaves behind.
// Treating it as a ticket would let the mutation finish materializing it.
func TestAnIndexlessTicketDirIsNotATicket(t *testing.T) {
	s, _ := sandboxServer(t)
	orphan := filepath.Join(s.stateDir, "projects", "proj", "tickets", "bs-orphan01")
	if err := os.MkdirAll(orphan, 0o755); err != nil {
		t.Fatal(err)
	}
	if w := post(t, s, "/api/tickets/proj/bs-orphan01/control", `{"action":"pause"}`); w.Code != 400 {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body)
	}
	if _, err := os.Stat(filepath.Join(orphan, "index.json")); err == nil {
		t.Error("the refused mutation wrote an index.json anyway")
	}
}

func TestCreateTicketTakesAnExplicitTitle(t *testing.T) {
	s, _ := sandboxServer(t)
	w := post(t, s, "/api/tickets", `{"project":"proj","requirement":"line one\nline two","title":"A better title"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var resp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if got := readIndex(t, resp["home"])["title"]; got != "A better title" {
		t.Errorf("title = %v", got)
	}
}

// A record without a title is listed by requirement.md's first `# ` heading, so
// a created requirement carries one.
func TestACreatedRequirementCarriesAHeading(t *testing.T) {
	s, _ := sandboxServer(t)
	w := post(t, s, "/api/tickets", `{"project":"proj","requirement":"Add a foreman column\n\nmore detail"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var resp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	body, err := os.ReadFile(resp["requirement"])
	if err != nil {
		t.Fatal(err)
	}
	if want := "# Add a foreman column\n\nAdd a foreman column\n\nmore detail\n"; string(body) != want {
		t.Errorf("requirement.md =\n%q\nwant\n%q", body, want)
	}

	// A body that already opens with its own heading is left as typed.
	w = post(t, s, "/api/tickets", `{"project":"proj","requirement":"# Mine\n\ndetail"}`)
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	body, _ = os.ReadFile(resp["requirement"])
	if string(body) != "# Mine\n\ndetail\n" {
		t.Errorf("rewrote a requirement that had its own heading: %q", body)
	}
}

func TestControlRejectsAnUnknownAction(t *testing.T) {
	s, _ := sandboxServer(t)
	if w := post(t, s, "/api/tickets/proj/bs-aaaa1111/control", `{"action":"delete"}`); w.Code != 400 {
		t.Fatalf("unknown action accepted: %d %s", w.Code, w.Body)
	}
}

// ticket.Store's own path sanitizer permits "/" and ".", so nothing below this
// layer stops a traversal — every id off the URL has to be checked here.
func TestPathsCannotEscapeTheStateDir(t *testing.T) {
	s, _ := sandboxServer(t)
	victim := filepath.Join(s.stateDir, "victim.json")
	if err := os.WriteFile(victim, []byte("precious\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		"/api/tickets/proj/..%2f..%2fvictim/control",
		"/api/tickets/..%2f..%2fvictim/bs-aaaa1111/control",
		"/api/tickets/proj/.hidden/control",
	} {
		if w := post(t, s, path, `{"action":"pause"}`); w.Code != 400 && w.Code != 404 {
			t.Errorf("%s: status %d %s", path, w.Code, w.Body)
		}
	}
	if b, _ := os.ReadFile(victim); string(b) != "precious\n" {
		t.Errorf("file outside the ticket tree was touched: %q", b)
	}
}

// A localhost control plane is reachable from any page the human has open, and
// the browser will send the POST even though it cannot read the reply.
func TestCrossOriginMutationIsRefused(t *testing.T) {
	s, home := sandboxServer(t)
	r := httptest.NewRequest("POST", "/api/tickets/proj/bs-aaaa1111/control",
		bytes.NewBufferString(`{"action":"cancel"}`))
	r.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d: %s", w.Code, w.Body)
	}
	if got := readIndex(t, home)["control"]; got != nil {
		t.Errorf("the mutation ran anyway: %v", got)
	}
}

// The mock is a worker's own page: opened in a tab it may run its scripts, but
// in an origin of its own, or it could approve itself.
func TestPrototypeHasNoAuthority(t *testing.T) {
	s, home := sandboxServer(t)
	mustWrite(t, filepath.Join(home, "prototype.html"), "<script>1</script>")
	w := send(t, s, "GET", "/api/tickets/proj/bs-aaaa1111/prototype")
	csp := w.Header().Get("Content-Security-Policy")
	if w.Code != 200 || !strings.HasPrefix(csp, "sandbox allow-scripts") || strings.Contains(csp, "allow-same-origin") || strings.Contains(csp, "escape-sandbox") {
		t.Fatalf("%d, policy %q", w.Code, csp)
	}
	r := httptest.NewRequest("POST", "/api/tickets/proj/bs-aaaa1111/control", strings.NewReader(`{"action":"cancel"}`))
	r.Header.Set("Origin", "null") // what a sandboxed page sends
	refused := httptest.NewRecorder()
	s.mux().ServeHTTP(refused, r)
	if refused.Code != http.StatusForbidden {
		t.Errorf("a sandboxed page wrote: %d", refused.Code)
	}
}

func TestSameOriginMutationIsAllowed(t *testing.T) {
	s, _ := sandboxServer(t)
	r := httptest.NewRequest("POST", "/api/tickets/proj/bs-aaaa1111/control",
		bytes.NewBufferString(`{"action":"pause"}`))
	r.Header.Set("Origin", s.origin)
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, r)

	if w.Code != 200 {
		t.Fatalf("same-origin POST refused: %d %s", w.Code, w.Body)
	}
}

// The status edit is the same write as the CLI's set-status, so it has to leave
// the same trail: a human correcting a rung by hand is exactly the change you
// want to find in history when the ladder later disagrees with the work.
func TestSetStatusWritesTheRungAndLogsTheChange(t *testing.T) {
	s, home := sandboxServer(t)
	w := post(t, s, "/api/tickets/proj/bs-aaaa1111/status", `{"status":"in_review"}`)
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if got := readIndex(t, home)["status"]; got != "in_review" {
		t.Errorf("status = %v", got)
	}
	hist, err := os.ReadFile(filepath.Join(home, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(hist), `"status_changed"`) ||
		!strings.Contains(string(hist), `"from":"planned"`) {
		t.Errorf("history does not record the move: %s", hist)
	}
}

// The enum is the whole contract of this endpoint — a free-text status would
// land a rung no filter, group, or reconcile knows about.
func TestSetStatusRejectsARungOutsideTheEnum(t *testing.T) {
	s, home := sandboxServer(t)
	w := post(t, s, "/api/tickets/proj/bs-aaaa1111/status", `{"status":"almost_done"}`)
	if w.Code != 400 {
		t.Fatalf("invalid status accepted: %d %s", w.Code, w.Body)
	}
	// The message has to name the alternatives, or the caller is left guessing.
	if !strings.Contains(w.Body.String(), "in_progress") {
		t.Errorf("rejection does not list the valid rungs: %s", w.Body)
	}
	if got := readIndex(t, home)["status"]; got != "planned" {
		t.Errorf("status was written anyway: %v", got)
	}
}

// Delete is a move, not an unlink: the record has to survive somewhere while
// disappearing from the dashboard. Both halves are the feature.
func TestDeleteTrashesTheRecordAndDropsItFromTheSnapshot(t *testing.T) {
	s, home := sandboxServer(t)
	if err := os.WriteFile(filepath.Join(home, "requirement.md"), []byte("# keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	w := send(t, s, "DELETE", "/api/tickets/proj/bs-aaaa1111")
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(home); err == nil {
		t.Error("the ticket home is still in projects/")
	}
	// The whole directory travelled, not just index.json.
	if b, err := os.ReadFile(filepath.Join(resp["trash"], "requirement.md")); err != nil || string(b) != "# keep me\n" {
		t.Errorf("requirement.md did not survive the move: %v %q", err, b)
	}
	// A lock that travelled with the directory would make a restored ticket look
	// held by a writer that exited hours ago.
	if _, err := os.Stat(filepath.Join(resp["trash"], ".index.lock")); err == nil {
		t.Error(".index.lock was left in the trashed copy")
	}

	// The claim that matters to the human: it is gone from the list.
	snap := httptest.NewRecorder()
	s.mux().ServeHTTP(snap, httptest.NewRequest("GET", "/api/snapshot", nil))
	if strings.Contains(snap.Body.String(), "bs-aaaa1111") {
		t.Errorf("trashed ticket is still composed into the snapshot: %s", snap.Body)
	}
}

// Delete is the one irreversible-looking verb on this API, so the two guards
// that stop an accident have to hold on it too.
func TestDeleteIsGuardedLikeEveryOtherMutation(t *testing.T) {
	s, home := sandboxServer(t)

	r := httptest.NewRequest("DELETE", "/api/tickets/proj/bs-aaaa1111", nil)
	r.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	s.mux().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-origin delete: want 403, got %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(home); err != nil {
		t.Fatalf("the ticket was deleted anyway: %v", err)
	}

	if w := send(t, s, "DELETE", "/api/tickets/proj/..%2f..%2fvictim"); w.Code != 400 && w.Code != 404 {
		t.Errorf("traversing delete: status %d %s", w.Code, w.Body)
	}
	if w := send(t, s, "DELETE", "/api/tickets/proj/bs-nope0000"); w.Code != 400 {
		t.Errorf("delete of an unknown ticket: want 400, got %d %s", w.Code, w.Body)
	}
}

// Pausing a ticket that does not exist must not create it — a typo'd id would
// otherwise leave a phantom ticket in the project.
func TestMutatingAnUnknownTicketDoesNotCreateIt(t *testing.T) {
	s, _ := sandboxServer(t)
	if w := post(t, s, "/api/tickets/proj/bs-nope0000/control", `{"action":"pause"}`); w.Code != 400 {
		t.Fatalf("want 400, got %d: %s", w.Code, w.Body)
	}
	if _, err := os.Stat(filepath.Join(s.stateDir, "projects", "proj", "tickets", "bs-nope0000")); err == nil {
		t.Error("a ticket directory was created by the failed mutation")
	}
}

// The detail is the row and the artifacts the poll leaves out.
func TestTicketDetailServesTheRowAndTheBodies(t *testing.T) {
	s, home := sandboxServer(t)
	if err := os.WriteFile(filepath.Join(home, "requirement.md"),
		[]byte("# a ticket\n\nthe requirement body"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := send(t, s, "GET", "/api/tickets/proj/bs-aaaa1111")
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["id"] != "bs-aaaa1111" || got["status"] != "planned" || got["floor"] == nil {
		t.Errorf("detail head wrong: %v", got)
	}
	if !strings.Contains(got["requirement"].(string), "the requirement body") {
		t.Errorf("detail is missing the artifact body: %v", got["requirement"])
	}
}

func TestTicketDetailPreservesAgentContext(t *testing.T) {
	s, home := sandboxServer(t)
	artifacts := map[string]string{
		"requirement.md":                    "# Intent\nOriginal constraints must survive.\n",
		"plan.md":                           strings.Repeat("Implementation detail\n", 3000),
		"design.md":                         "# Accepted design\n",
		"manifest.md":                       "# Child plan\n",
		"checkpoint.json":                   `{"ticket":"bs-aaaa1111","step":"implement","note":"resume here","custom":{"keep":true}}`,
		"handoffs/001-implement-blocked.md": "STATUS: BLOCKED\nSUMMARY: Need the missing API contract.\n",
		"handoffs/LATEST":                   "001-implement-blocked.md\n",
		"verdicts/qa.md":                    "STATUS: NEEDS_CONTEXT\nMissing runtime credentials.\n",
		"reviews/review-pr.md":              "Unresolved finding: preserve retry ownership.\n",
		"evidence/qa/result.json":           `{"exit_code":1,"reason":"runtime unavailable"}`,
	}
	for name, body := range artifacts {
		path := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w := send(t, s, "GET", "/api/tickets/proj/bs-aaaa1111")
	var detail map[string]interface{}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &detail) != nil {
		t.Fatalf("detail: %s", w.Body)
	}
	for _, field := range []string{"requirement", "design", "manifest"} {
		if detail[field] != artifacts[field+".md"] {
			t.Errorf("lost %s", field)
		}
	}
	if !strings.HasSuffix(detail["plan"].(string), "[...truncated at 50KB]\n") {
		t.Error("large preview must disclose truncation")
	}
	if detail["checkpoint"].(map[string]interface{})["note"] != "resume here" {
		t.Error("lost recovery checkpoint")
	}
	if detail["verdict_statuses"].(map[string]interface{})["qa"] != "NEEDS_CONTEXT" {
		t.Error("lost blocking verdict")
	}
	for _, field := range []string{"handoffs", "reviews", "evidence"} {
		if len(detail[field].([]interface{})) != 1 {
			t.Errorf("lost %s", field)
		}
	}
	for name, body := range artifacts {
		got, err := os.ReadFile(filepath.Join(home, name))
		if err != nil || string(got) != body {
			t.Errorf("agent artifact changed: %s (%v)", name, err)
		}
	}
}

// Unknown and unreadable tickets are 404s, and the idRe guard still owns the
// URL — a traversal attempt must never reach the filesystem.
func TestTicketDetailEndpoint404s(t *testing.T) {
	s, home := sandboxServer(t)
	if w := send(t, s, "GET", "/api/tickets/proj/bs-nope0000"); w.Code != 404 {
		t.Errorf("unknown ticket: want 404, got %d %s", w.Code, w.Body)
	}
	if w := send(t, s, "GET", "/api/tickets/no-such-proj/bs-aaaa1111"); w.Code != 404 {
		t.Errorf("unknown project: want 404, got %d %s", w.Code, w.Body)
	}
	if err := os.WriteFile(filepath.Join(home, "index.json"), []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if w := send(t, s, "GET", "/api/tickets/proj/bs-aaaa1111"); w.Code != 404 {
		t.Errorf("corrupt index: want 404, got %d %s", w.Code, w.Body)
	}
}

// The bound itself: doubling artifact volume must move the poll payload by a
// fraction of the growth, while the detail endpoint still serves the full
// body. 5% is loose enough to absorb per-ticket summary overhead and tight
// enough that a leaked body fails it outright.
func TestServedSnapshotIsBoundedByArtifactVolume(t *testing.T) {
	s, home := sandboxServer(t)
	artifact := strings.Repeat("x", 32*1024) // under the 50KB embed cap, so the body round-trips whole
	write := func() {
		t.Helper()
		if err := os.WriteFile(filepath.Join(home, "plan.md"), []byte(artifact), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	snapSize := func() int {
		t.Helper()
		w := send(t, s, "GET", "/api/snapshot")
		if w.Code != 200 {
			t.Fatalf("status %d: %s", w.Code, w.Body)
		}
		return w.Body.Len()
	}

	before := snapSize()
	write()
	after := snapSize()
	if grew := after - before; grew > len(artifact)/20 {
		t.Errorf("snapshot grew %d bytes for %d artifact bytes — detail bodies are leaking into the poll", grew, len(artifact))
	}

	w := send(t, s, "GET", "/api/tickets/proj/bs-aaaa1111")
	if w.Code != 200 || w.Body.Len() < len(artifact) {
		t.Errorf("detail endpoint did not serve the full body: status %d, %d bytes", w.Code, w.Body.Len())
	}
}

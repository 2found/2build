package factory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// project writes a repository whose factory folder holds files.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := t.TempDir()
	for name, body := range files {
		writeFile(t, repo, name, body)
	}
	return repo
}

func writeFile(t *testing.T, repo, name, body string) {
	t.Helper()
	path := filepath.Join(repo, Folder, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// small is a sound two-stage factory the fixtures break one file of.
func small() map[string]string {
	return map[string]string{
		"factory.yaml":     "schema: 1\nname: Lantern Clinic\nx-note: kept\n",
		"roles/build.yaml": "name: { en: Builder, vi: Người làm }\nedits: [\"**\"]\nx-model: any\n",
		"roles/qa.yaml":    "name: Tester\nedits: [\"**\"]\nreviews: true\nnever: [Passes without evidence]\n",
		"workflows/default.yaml": `blueprint:
  start: { to: build }
  stages:
    build:
      worker: build
      steps: ["implement*", "*"]
      to: qa
    qa:
      worker: qa
      steps: [qa]
      to: [{ stage: end, when: it passes }, { stage: build, when: it fails }]
  gates:
    go: { after: qa, approval: [release] }
`,
	}
}

func all(repo string) (*Factory, []Problem) {
	f, problems := Load(repo)
	return f, append(problems, Check(f)...)
}

// graph is a workflow as "stage>target,target" per stage.
func graph(w Workflow) []string {
	var out []string
	for _, s := range w.Stages {
		var to []string
		for _, e := range s.To {
			to = append(to, e.To)
		}
		out = append(out, s.ID+">"+strings.Join(to, ","))
	}
	return out
}

func TestDefaultFactory(t *testing.T) {
	f, problems := all(t.TempDir())
	if len(problems) != 0 {
		t.Fatalf("the built-in default fails the check: %+v", problems)
	}
	if f.Dir != "" || f.Name.En != "" {
		t.Fatalf("built-in dir %q name %q", f.Dir, f.Name.En)
	}
	want := []string{
		"intake>brief,build,review", "brief>design,plan,build", "design>plan", "plan>build", "build>assemble,review",
		"assemble>review", "review>qa,build", "qa>release,build", "release>end",
	}
	if got := graph(f.Floor()); !slices.Equal(got, want) {
		t.Fatalf("stages\n got %v\nwant %v", got, want)
	}
	for kind, gate := range map[string]string{"plan": "design-go", "project-plan": "design-go", "spec": "design-go", "design": "design-go", "brief": "design-go", "release": "release-go", "release-go": "release-go"} {
		if g, ok := f.GateFor(kind); !ok || g.ID != gate {
			t.Errorf("GateFor(%q) = %q %v, want %s", kind, g.ID, ok, gate)
		}
	}
	if _, ok := f.GateFor("merge"); ok {
		t.Error("an unknown approval kind has a gate")
	}
	release, _ := f.role("release")
	if len(release.Edits) != 0 || !slices.Equal(release.Records, []string{"VERSION", "CHANGELOG.md"}) {
		t.Errorf("release role edits %v records %v", release.Edits, release.Records)
	}
}

func TestProjectFactory(t *testing.T) {
	repo := project(t, small())
	f, problems := all(repo)
	if len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
	if f.Name.En != "Lantern Clinic" || f.Dir != filepath.Join(repo, Folder) {
		t.Fatalf("name %q dir %q", f.Name.En, f.Dir)
	}
	// Nothing is borrowed from the default: a folder is complete on its own.
	if len(f.Roles) != 2 || len(f.Floor().Stages) != 2 {
		t.Fatalf("roles %d stages %d", len(f.Roles), len(f.Floor().Stages))
	}
}

func TestView(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	decode := func(v map[string]any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	f, _ := Load(project(t, small()))
	got := decode(f.View(nil, "", at))
	want := `{"check":{"at":"2026-01-02T03:04:05Z","problems":[]},` +
		`"gates":[{"after":"qa","id":"go","label":"go"}],` +
		`"name":"Lantern Clinic",` +
		`"roles":[{"edits":["**"],"id":"build","label":{"en":"Builder","vi":"Người làm"},"never":[],"reviews":false},` +
		`{"edits":["**"],"id":"qa","label":"Tester","never":["Passes without evidence"],"reviews":true}],` +
		`"source":".babysit/factory/",` +
		`"stages":[{"id":"build","label":"build","next":["qa"],"role":"build"},{"fail":"build","id":"qa","label":"qa","next":["build"],"role":"qa"}]}`
	if got != want {
		t.Fatalf("view\n got %s\nwant %s", got, want)
	}

	d, _ := Load("")
	view := d.View([]Problem{{Code: BadYAML, File: "roles/qa.yaml", Line: 2, Stage: "qa", Role: "qa", Text: "no"}}, "builtin", at)
	got = decode(view)
	for _, part := range []string{
		`"source":null`, `"fallback":"builtin"`, `"records":["VERSION","CHANGELOG.md"]`,
		`{"code":"bad_yaml","file":"roles/qa.yaml","line":2,"stage":"qa","text":"no"}`,
		`{"id":"release","label":{"en":"Release","vi":"Phát hành"},"next":[],"role":"release"}`,
		`"fail":"build","id":"review"`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("view lacks %s\n%s", part, got)
		}
	}
	var order []string
	for _, r := range view["roles"].([]map[string]any) {
		order = append(order, r["id"].(string))
	}
	if want := []string{"brief", "design", "plan", "build", "join", "review", "qa", "release"}; !slices.Equal(order, want) {
		t.Errorf("roles in order %v", order)
	}
}

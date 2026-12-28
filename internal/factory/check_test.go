package factory

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Each case replaces files of the sound factory and names the one problem that
// must come out, by code, file and stage.
func TestCheckProblems(t *testing.T) {
	const flow = "workflows/default.yaml"
	sound := small()[flow]
	edit := func(old, new string) map[string]string {
		if !strings.Contains(sound, old) {
			t.Fatalf("fixture lacks %q", old)
		}
		return map[string]string{flow: strings.Replace(sound, old, new, 1)}
	}
	cases := []struct {
		name  string
		files map[string]string
		drop  string
		want  []string // code file:line stage
	}{
		{name: "unknown stage field", files: edit("      steps: [qa]\n", "      stepz: [qa]\n"), want: []string{"unknown_field workflows/default.yaml:10 qa"}},
		{name: "unknown role field", files: map[string]string{"roles/qa.yaml": "name: T\nedits: [\"**\"]\nreviews: true\nreviewz: true\n"}, want: []string{"unknown_field roles/qa.yaml:4 qa"}},
		{name: "unknown factory field", files: map[string]string{"factory.yaml": "schema: 1\nrunner: x\n"}, want: []string{"unknown_field factory.yaml:2 "}},
		{name: "syntax", files: map[string]string{flow: "blueprint:\n  start: { to: build\n"}, want: []string{"bad_yaml workflows/default.yaml:1 "}},
		{name: "wrong type", files: edit("      to: qa\n", "      to: qa\n      prompt: [a]\n"), want: []string{"bad_yaml workflows/default.yaml:8 build"}},
		{name: "a key twice", files: edit("      to: qa\n", "      to: qa\n      to: qa\n"), want: []string{"bad_yaml workflows/default.yaml:8 build"}},
		{name: "two documents", files: map[string]string{"factory.yaml": "schema: 1\n---\nschema: 1\n"}, want: []string{"bad_yaml factory.yaml:2 "}},
		{name: "schema", files: map[string]string{"factory.yaml": "schema: 2\n"}, want: []string{"bad_yaml factory.yaml:1 "}},
		{name: "reserved stage id", files: edit("  gates:\n", "    end: { to: end }\n  gates:\n"), want: []string{"bad_yaml workflows/default.yaml:12 "}},
		{name: "missing target", files: edit("{ stage: build, when: it fails }", "{ stage: fix, when: it fails }"), want: []string{"missing_stage workflows/default.yaml:11 qa"}},
		{name: "missing start", files: edit("{ to: build }", "{ to: intake }"), want: []string{"missing_stage workflows/default.yaml:2 intake"}},
		{name: "gate after nothing", files: edit("after: qa", "after: ship"), want: []string{"missing_stage workflows/default.yaml:13 ship"}},
		{name: "missing role", files: edit("      worker: qa\n", "      worker: tester\n"), want: []string{
			"unreviewed_edit workflows/default.yaml:4 build", "missing_role workflows/default.yaml:8 qa"}},
		{name: "unreachable", files: edit("  gates:\n", "    spare: { to: end }\n  gates:\n"), want: []string{"unreachable workflows/default.yaml:12 spare"}},
		{name: "stage without to", files: edit("      to: [{ stage: end, when: it passes }, { stage: build, when: it fails }]\n", ""), want: []string{
			"no_way_out workflows/default.yaml:4 build", "no_way_out workflows/default.yaml:8 qa"}},
		{name: "cycle without end", files: edit("{ stage: end, when: it passes }, ", ""), want: []string{
			"no_way_out workflows/default.yaml:4 build", "no_way_out workflows/default.yaml:8 qa"}},
		{name: "unreviewed edit", files: edit("      to: qa\n", "      to: [qa, end]\n"), want: []string{"unreviewed_edit workflows/default.yaml:4 build"}},
		{name: "duplicate step", files: edit("      steps: [qa]\n", "      steps: [qa, \"Implement*\"]\n"), want: []string{"duplicate_step workflows/default.yaml:8 qa"}},
		{name: "no default workflow", drop: flow, files: map[string]string{"workflows/other.yaml": sound}, want: []string{"missing_default workflows/default.yaml:0 "}},
		{name: "another workflow is checked", files: map[string]string{"workflows/fast.yaml": strings.Replace(sound, "      to: qa\n", "      to: end\n", 1)}, want: []string{
			"unreviewed_edit workflows/fast.yaml:4 build", "unreachable workflows/fast.yaml:8 qa"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := small()
			delete(files, c.drop)
			for name, body := range c.files {
				files[name] = body
			}
			_, problems := all(project(t, files))
			var got []string
			for _, p := range problems {
				if p.Text == "" {
					t.Errorf("no text: %+v", p)
				}
				got = append(got, fmt.Sprintf("%s %s:%d %s", p.Code, p.File, p.Line, p.Stage))
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("got %q\nwant %q\n%+v", got, c.want, problems)
			}
		})
	}
}

func TestUnreviewedEdit(t *testing.T) {
	// A role that only keeps records, a reviewer's own fixes and a second
	// reviewing stage of the same role as the author.
	files := small()
	files["roles/build.yaml"] = "records: [VERSION]\n"
	files["workflows/default.yaml"] = strings.Replace(files["workflows/default.yaml"], "      to: qa\n", "      to: [qa, end]\n", 1)
	files["roles/qa.yaml"] = "reviews: true\n"
	if _, p := all(project(t, files)); len(p) != 0 {
		t.Fatalf("records are not edits: %+v", p)
	}

	files = small()
	files["workflows/default.yaml"] = `blueprint:
  start: { to: build }
  stages:
    build: { worker: build, to: again }
    again: { worker: build, to: end }
`
	_, p := all(project(t, files))
	if len(p) != 2 || p[0].Role != "build" || !strings.Contains(p[0].Text, "build → again → end") {
		t.Fatalf("the author's second stage is no review: %+v", p)
	}
}

func TestReviewsOnTheBuilderDoesNotExcuseIt(t *testing.T) {
	files := small()
	files["roles/plan.yaml"] = "edits: [plan.md]\n"
	files["roles/build.yaml"] = "edits: [\"**\"]\nreviews: true\n"
	files["workflows/default.yaml"] = `blueprint:
  start: { to: plan }
  stages:
    plan: { worker: plan, to: build }
    build: { worker: build, to: [qa, end] }
    qa: { worker: qa, to: end }
`
	_, p := all(project(t, files))
	var got []string
	for _, x := range p {
		got = append(got, x.Code+" "+x.Stage)
	}
	if !slices.Contains(got, "unreviewed_edit build") || slices.Contains(got, "unreviewed_edit qa") {
		t.Fatalf("problems: %+v", p)
	}
}

func TestBrokenRoleFileDoesNotBlameTheWorkflow(t *testing.T) {
	files := small()
	files["roles/qa.yaml"] = "name: [\n"
	_, p := all(project(t, files))
	if len(p) != 1 || p[0].Code != BadYAML || p[0].File != "roles/qa.yaml" || p[0].Stage != "qa" {
		t.Fatalf("problems: %+v", p)
	}
}

func TestAliasesTerminate(t *testing.T) {
	files := small()
	files["workflows/default.yaml"] = "blueprint: &b\n  start: { to: build }\n  stages: *b\n"
	_, p := all(project(t, files))
	if len(p) == 0 {
		t.Fatal("a self-referring file passed")
	}
}

package factory

import "testing"

// Every step name seen in real checkpoints, and every Task kind.
func TestStageForDefault(t *testing.T) {
	f, _ := Load("")
	for stage, steps := range map[string][]string{
		"brief":    {"brief", "requirement", "init", "triage"},
		"design":   {"design", "design-ui", "design-review", "design-checkpoint", "design-approval", "basic-design", "prototype-qa", "walkthrough", "market"},
		"plan":     {"plan", "plan-draft", "spec"},
		"build":    {"build", "implement", "implement-m3", "implement-M9", "implement-k1b-k2a", "implement M6 (+row-2 fix)", "skeleton-commit", "repair", "redirect", "refresh", "investigate", "M4a", "survey", "ios-ui", ""},
		"assemble": {"integration", "integrate", "land", "assemble"},
		"review":   {"review", "review-pr", "review-pr --fix (medium)", "Review-PR", "product-review", "card-audit", "ui-audit"},
		"qa":       {"qa", "qa-web", "phase-qa"},
		"release":  {"release", "release-go", "handoff", "report", "built", "done", "in_review"},
	} {
		for _, step := range steps {
			if got := f.StageFor(step); got != stage {
				t.Errorf("StageFor(%q) = %q, want %q", step, got, stage)
			}
		}
	}
}

func TestStageForPrecedence(t *testing.T) {
	f := &Factory{Workflows: []Workflow{{ID: "default", Stages: []Stage{
		{ID: "a", Steps: []string{"x*", "*-qa"}},
		{ID: "b", Steps: []string{"xy*", "xylophone-qa"}},
		{ID: "c", Steps: []string{"xz*", "*z"}},
		{ID: "d", Steps: []string{"a*b*c"}},
	}}}}
	for step, want := range map[string]string{
		"xylophone-qa": "b", // exact beats every pattern
		"xy-qa":        "a", // "*-qa" is longer than "xy*"
		"xy1":          "b", // the longest pattern
		"x1z":          "a", // "x*" and "*z" tie in length: the earlier stage
		"xz":           "c",
		"a1b2c":        "d",
		"acb":          "", // no stage takes the rest without "*"
	} {
		for range 3 {
			if got := f.StageFor(step); got != want {
				t.Errorf("StageFor(%q) = %q, want %q", step, got, want)
			}
		}
	}
}

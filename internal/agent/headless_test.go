package agent

import (
	"slices"
	"testing"
)

func TestHeadlessArgs(t *testing.T) {
	want := map[string][]string{
		"claude": {"-p", "--dangerously-skip-permissions", "do it"},
		"omp":    {"-p", "--auto-approve", "do it"},
		"codex":  {"exec", "--dangerously-bypass-approvals-and-sandbox", "do it"},
		"grok":   nil,
		"cursor": nil,
	}
	for _, name := range Names() {
		p, err := ByName(name)
		if err != nil {
			t.Fatal(err)
		}
		args, known := want[name]
		if !known {
			t.Errorf("%s: say how it runs headless", name)
		}
		if got := p.HeadlessArgs("do it"); !slices.Equal(got, args) {
			t.Errorf("%s: HeadlessArgs = %q, want %q", name, got, args)
		}
		if (args == nil) != (p.NoHeadless != "") {
			t.Errorf("%s: NoHeadless = %q for args %q", name, p.NoHeadless, args)
		}
	}
}

package factory

import (
	"encoding/json"
	"testing"
)

func TestFlowSubjectKind(t *testing.T) {
	for subject, want := range map[string][2]bool{
		"fix: x": {true, true}, "Fix(api)!: x": {true, true}, "hotfix: x": {true, true}, "bugfix(a): x": {true, true},
		`Revert "feat: x"`: {true, true}, "revert: x": {true, true},
		"feat: x": {false, true}, "docs(fix): x": {false, true},
		"fix the thing": {false, false}, "Revert the thing": {false, false}, "Merge branch 'fix/a'": {false, false},
	} {
		repair, typed := subjectKind(subject)
		if repair != want[0] || typed != want[1] {
			t.Errorf("%q: repair %v typed %v, want %v", subject, repair, typed, want)
		}
	}
}

func TestFlowFigures(t *testing.T) {
	marshal := func(samples [2]flowSample, covered [2]bool) string {
		b, err := json.Marshal(flowReport(samples, covered))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	five := flowSample{shipped: 5, repairs: 1, typed: 5, leads: []float64{10, 40, 20, 30, 100}}
	four := flowSample{shipped: 4, typed: 4, leads: []float64{10, 20, 30, 41}}
	for _, c := range []struct {
		name    string
		samples [2]flowSample
		covered [2]bool
		want    string
	}{
		{"enough", [2]flowSample{five, five}, [2]bool{true, true},
			`"shipped":{"now":5,"before":5,"few":false},"lead":{"now":30,"before":30,"few":false,"untimed":0},"repair":{"now":0.2,"before":0.2,"few":false}`},
		{"four against five", [2]flowSample{four, five}, [2]bool{true, true},
			`"shipped":{"now":4,"before":5,"few":true},"lead":{"now":25,"before":30,"few":true,"untimed":0},"repair":{"now":0,"before":0.2,"few":true}`},
		{"nothing before", [2]flowSample{five, {}}, [2]bool{true, true},
			`"shipped":{"now":5,"before":0,"few":true},"lead":{"now":30,"before":null,"few":true,"untimed":0},"repair":{"now":0.2,"before":null,"few":true}`},
		{"no subject says its kind", [2]flowSample{{shipped: 5}, five}, [2]bool{true, true},
			`"shipped":{"now":5,"before":5,"few":false},"lead":{"now":null,"before":30,"few":true,"untimed":5},"repair":{"now":null,"before":0.2,"few":true}`},
		{"window before not covered", [2]flowSample{five, five}, [2]bool{true, false},
			`"shipped":{"now":5,"before":null,"few":true},"lead":{"now":30,"before":null,"few":true,"untimed":0},"repair":{"now":0.2,"before":null,"few":true}`},
		{"neither covered", [2]flowSample{five, five}, [2]bool{false, false},
			`"shipped":{"now":null,"before":null,"few":true},"lead":{"now":null,"before":null,"few":true,"untimed":0},"repair":{"now":null,"before":null,"few":true}`},
	} {
		want := `{"window_days":7,"at":"","ref":"",` + c.want + `}`
		if got := marshal(c.samples, c.covered); got != want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, want)
		}
	}
}

package factory

import (
	"slices"
	"strings"
)

// StageFor names the floor stage a checkpoint step or a task kind belongs to:
// the stage listing it exactly, else the one with the longest pattern matching
// it, the earlier stage on a tie. Case does not count. It is "" only when no
// stage lists `*`.
func (f *Factory) StageFor(step string) string {
	step = strings.ToLower(strings.TrimSpace(step))
	best, length := "", -1
	for _, s := range f.Floor().Stages {
		for _, p := range s.Steps {
			p = strings.ToLower(p)
			if p == step && !strings.Contains(p, "*") {
				return s.ID
			}
			if strings.Contains(p, "*") && len(p) > length && matches(p, step) {
				best, length = s.ID, len(p)
			}
		}
	}
	return best
}

// matches reports whether s fits pattern, where `*` is any run of characters.
func matches(pattern, s string) bool {
	parts := strings.Split(pattern, "*")
	s, ok := strings.CutPrefix(s, parts[0])
	if !ok || len(parts) == 1 {
		return ok && s == ""
	}
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(s, part)
		if i < 0 {
			return false
		}
		s = s[i+len(part):]
	}
	return strings.HasSuffix(s, parts[len(parts)-1])
}

// GateFor finds the floor gate where an approval of this kind waits. A gate
// always answers to its own id: agents ask at a project's own gate under it.
func (f *Factory) GateFor(approvalKind string) (Gate, bool) {
	gates := f.Floor().Gates
	i := slices.IndexFunc(gates, func(g Gate) bool { return g.ID == approvalKind })
	if i < 0 {
		i = slices.IndexFunc(gates, func(g Gate) bool { return slices.Contains(g.Approval, approvalKind) })
	}
	if i < 0 {
		return Gate{}, false
	}
	return gates[i], true
}

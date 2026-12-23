package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ForemanModels owns the task/phase policy; agent discovery and launch
// capability checks remain the responsibility of the route resolver.
type ForemanModels struct {
	Routing map[string]map[string]string       `json:"routing"`
	Tiers   map[string]map[string]ModelBinding `json:"tiers"`
}

type ModelBinding struct {
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

func defaultForemanModels() ForemanModels {
	return ForemanModels{
		// Ticket workers (critical) and phase integration, which reviews the
		// deferred small tickets, run on pro, as does basic design unless it
		// is hard; max is reserved for hard tickets and hard designs. flash
		// runs simple mechanical re-checks and simple ticket workers: implement
		// always runs in a flash subagent, so a simple ticket's main thread
		// only reads the brief, dispatches, runs focused checks and reports.
		// The lookup cannot tell a --kind phase session from a ticket; the
		// lead classifies a one-ticket phase session as at least normal.
		Routing: map[string]map[string]string{
			"simple": {"normal": "flash", "critical": "flash", "design": "pro"},
			"normal": {"normal": "pro", "critical": "pro", "design": "pro"},
			"hard":   {"normal": "pro", "critical": "max", "design": "max"},
		},
		// Flash is each agent's implementation workhorse: sonnet, gpt-6.1-sol,
		// OMP's normal role. omp spells only three roles as model aliases —
		// @smol, @slow and @plan — and `--model @normal` is a hard startup
		// error ("Model @normal not found", then "No model selected"), so the
		// normal role is expressed by omitting --model and letting omp use its
		// configured default. Claude's pro is opus at high effort: autopilot
		// also runs UI design and UI/UX implementation on pro. Its max is opus
		// at xhigh: opus at max effort cost more than fable for the same tasks
		// (docs/token-economics.md, 2026-12-23).
		Tiers: map[string]map[string]ModelBinding{
			"lite":  {"codex": {"gpt-6-luna", "high"}, "claude": {"haiku", ""}, "omp": {"@smol", ""}},
			"flash": {"codex": {"gpt-6.1-sol", "high"}, "claude": {"sonnet", "high"}, "omp": {"", ""}},
			"pro":   {"codex": {"gpt-6.1-sol", "high"}, "claude": {"opus", "high"}, "omp": {"@slow", ""}},
			"max":   {"codex": {"gpt-6-astra", "high"}, "claude": {"opus", "xhigh"}, "omp": {"@plan", ""}},
		},
	}
}

// LoadForemanModels overlays individual fields, global first then repo.
// Other settings namespaces are ignored. Missing files use defaults; invalid
// policy is an error, never a silent fallback to a different model.
func LoadForemanModels(repo string) (ForemanModels, error) {
	policy := defaultForemanModels()
	paths := []string{filepath.Join(Dir(), "settings.json")}
	if repo != "" {
		paths = append(paths, filepath.Join(repo, ".babysit", "settings.json"))
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err == nil {
			err = policy.overlay(data)
		}
		if err != nil {
			return ForemanModels{}, fmt.Errorf("settings %s: %w", path, err)
		}
	}
	return policy, nil
}

func (p *ForemanModels) overlay(data []byte) error {
	var settings *struct {
		Foreman struct {
			Models json.RawMessage `json:"models"`
		} `json:"foreman"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return err
	}
	if settings == nil {
		return fmt.Errorf("settings must be an object")
	}
	if len(settings.Foreman.Models) == 0 {
		return nil
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(settings.Foreman.Models, &sections); err != nil {
		return fmt.Errorf("foreman.models: %w", err)
	}
	if sections == nil {
		return fmt.Errorf("foreman.models must be an object")
	}
	for section, raw := range sections {
		if section == "offload" {
			continue
		}
		var entries map[string]map[string]json.RawMessage
		if (section != "routing" && section != "tiers") || json.Unmarshal(raw, &entries) != nil || entries == nil {
			return fmt.Errorf("invalid foreman.models section %q", section)
		}
		for key, values := range entries {
			if values == nil {
				return fmt.Errorf("foreman.models.%s.%s must be an object", section, key)
			}
			if section == "routing" {
				phases, ok := p.Routing[key]
				if !ok {
					return fmt.Errorf("unknown task complexity %q", key)
				}
				for phase, raw := range values {
					var tier string
					if err := json.Unmarshal(raw, &tier); err != nil || p.Tiers[tier] == nil {
						return fmt.Errorf("routing.%s.%s needs lite, flash, pro or max", key, phase)
					}
					if _, ok := phases[phase]; !ok {
						return fmt.Errorf("unknown phase class %q", phase)
					}
					phases[phase] = tier
				}
				continue
			}
			agents, ok := p.Tiers[key]
			if !ok {
				return fmt.Errorf("unknown model tier %q", key)
			}
			for agent, raw := range values {
				if !validAgentName(agent) {
					return fmt.Errorf("invalid agent name %q", agent)
				}
				var fields map[string]*string
				if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
					return fmt.Errorf("tiers.%s.%s needs a model/effort object", key, agent)
				}
				binding := agents[agent]
				for field, value := range fields {
					if value == nil {
						return fmt.Errorf("tiers.%s.%s.%s must be a string", key, agent, field)
					}
					switch field {
					case "model":
						binding.Model = *value
					case "effort":
						binding.Effort = *value
					default:
						return fmt.Errorf("unknown model binding field %q", field)
					}
				}
				if strings.TrimSpace(binding.Model) == "" {
					return fmt.Errorf("tiers.%s.%s.model must not be empty", key, agent)
				}
				agents[agent] = binding
			}
		}
	}
	return nil
}

func validAgentName(agent string) bool {
	return agent != "" && agent == strings.ToLower(strings.TrimSpace(agent))
}

func (p ForemanModels) Select(agent, complexity, phase string) (string, ModelBinding, error) {
	if complexity == "critical" { // legacy task complexity
		complexity = "hard"
	}
	phases, ok := p.Routing[complexity]
	if !ok {
		return "", ModelBinding{}, fmt.Errorf("unknown task complexity %q; use simple, normal or hard", complexity)
	}
	tier, ok := phases[phase]
	if !ok {
		return "", ModelBinding{}, fmt.Errorf("unknown phase class %q; use normal, critical or design", phase)
	}
	binding, ok := p.Tiers[tier][agent]
	if !ok {
		return "", ModelBinding{}, fmt.Errorf("no %s model for agent %q; configure foreman.models.tiers.%s.%s in settings.json or supply an explicit phase route", tier, agent, tier, agent)
	}
	return tier, binding, nil
}

package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/2found/2build/internal/nextstep"
)

func newNextCmd() *cobra.Command {
	var asJSON bool
	var dir string
	c := &cobra.Command{
		Use:   "next [--json] [--dir <folder>]",
		Short: "say what the product in this folder needs next, from its files",
		Long: `Say what the product in this folder needs next.

The answer is worked out each time from docs/REQUIREMENT.md, docs/MARKET.md,
docs/BACKLOG.md, the services and the last version tag; nothing is stored.

  prototype   from an idea to something to click
  market      show it to people, or decide from what they did
  setup       from the approved prototype to services and a list of features
  build       the first open item of the list
  release     finished items wait for their release
  listen      all of it is live: take what users ask for
  stopped     the last market round said stop
  unplanned   a project without these files: say what you want

--json also names every item that can be built now ("ready"), for whoever runs
several jobs at once, and says whether anything changed since the last version
("unreleased").`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			s := nextstep.Of(dir)
			if asJSON {
				switch s.Step {
				case nextstep.Prototype, nextstep.Market, nextstep.Setup, nextstep.Stopped:
				default:
					s.Unreleased = s.Step == nextstep.Release || nextstep.Unreleased(dir)
				}
				return json.NewEncoder(c.OutOrStdout()).Encode(s)
			}
			out := c.OutOrStdout()
			fmt.Fprintf(out, "%s: %s\n", s.Step, s.Why)
			if s.Workflow != "" {
				fmt.Fprintf(out, "workflow: %s\n", s.Workflow)
			}
			if s.Input != "" {
				fmt.Fprintf(out, "input: %s\n", s.Input)
			}
			if s.Open+s.Done > 0 {
				fmt.Fprintf(out, "list: %d done, %d to go\n", s.Done, s.Open)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&asJSON, "json", false, "print one JSON object")
	c.Flags().StringVar(&dir, "dir", ".", "the product's code folder")
	return c
}

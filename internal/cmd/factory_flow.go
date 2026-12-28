package cmd

// `bbs factory flow` and the dashboard's projects.<slug>.flow block.

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/2found/2build/internal/factory"
)

const (
	flowFreshFor    = 5 * time.Minute
	flowStaticLimit = 5 * time.Second
	flowServedLimit = 30 * time.Second
	flowAtOnce      = 2 // repositories being read together by the served poll
)

func init() {
	factoryCmd.AddCommand(factorySubcommand("flow", "shipped, lead time and repairs: 7 days against the 7 before", runFactoryFlow))
	flowBlock = newFlowCache(factory.Flow).block
}

func runFactoryFlow(args []string, stdout, stderr io.Writer) int {
	repo, asJSON, err := factoryArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "bbs factory flow: %v\n%s\n", err, factoryUsage)
		return 2
	}
	r, err := factory.Flow(context.Background(), repo, time.Now())
	if err != nil {
		fmt.Fprintf(stderr, "bbs factory flow: %v\n", err)
		return 1
	}
	if asJSON {
		writeFactoryJSON(stdout, r)
		return 0
	}
	fmt.Fprintf(stdout, "last %d days against the %d before, on %s\n\n", r.WindowDays, r.WindowDays, r.Ref)
	row := func(label string, f factory.Figure, show func(float64) string) {
		value := func(v *float64) string {
			if v == nil {
				return "-"
			}
			return show(*v)
		}
		few := ""
		if f.Few {
			few = "   too few to judge"
		}
		fmt.Fprintf(stdout, "  %-16s %-8s before %-8s%s\n", label, value(f.Now), value(f.Before), few)
	}
	row("shipped", r.Shipped, func(v float64) string { return fmt.Sprintf("%.0f", v) })
	row("start to landed", r.Lead.Figure, flowDuration)
	row("repairs", r.Repair, func(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) })
	if n := r.Lead.Untimed; n > 0 {
		fmt.Fprintf(stdout, "\nchanges in the last %d days with no start time: %d (direct commits, squash merges)\n", r.WindowDays, n)
	}
	return 0
}

// flowDuration is minutes as a person reads them.
func flowDuration(minutes float64) string {
	switch m := int(minutes); {
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m < 48*60:
		return fmt.Sprintf("%dh %02dm", m/60, m%60)
	default:
		return fmt.Sprintf("%.1fd", minutes/(24*60))
	}
}

// flowCache keeps each repository's numbers, so that the served poll never
// waits for git.
type flowCache struct {
	measure func(ctx context.Context, repoDir string, now time.Time) (factory.FlowReport, error)
	now     func() time.Time
	slots   chan struct{}

	mu    sync.Mutex
	repos map[string]*flowEntry
}

type flowEntry struct {
	block map[string]any // nil when the last reading failed
	at    time.Time      // when that reading ended; zero before the first one
	busy  bool
}

func newFlowCache(measure func(context.Context, string, time.Time) (factory.FlowReport, error)) *flowCache {
	return &flowCache{measure: measure, now: time.Now, slots: make(chan struct{}, flowAtOnce), repos: map[string]*flowEntry{}}
}

// block answers for one repository. A reading, failed ones included, is kept for
// flowFreshFor. After that the served poll gets the old answer and one refresh
// starts behind it; a static snapshot, which has no later poll, waits.
func (c *flowCache) block(repoDir string, static bool) map[string]any {
	if repoDir == "" {
		return nil
	}
	c.mu.Lock()
	e := c.repos[repoDir]
	if e == nil {
		e = &flowEntry{}
		c.repos[repoDir] = e
	}
	fresh := !e.at.IsZero() && c.now().Sub(e.at) < flowFreshFor
	block := e.block
	if fresh || (!static && e.busy) {
		c.mu.Unlock()
		return block
	}
	e.busy = true
	c.mu.Unlock()
	if static {
		return c.refresh(e, repoDir, flowStaticLimit)
	}
	go func() {
		c.slots <- struct{}{}
		defer func() { <-c.slots }()
		c.refresh(e, repoDir, flowServedLimit)
	}()
	return block
}

// refresh reads the repository and keeps the answer. A panic is a failed
// reading: it runs on a goroutine of its own, where it would end the dashboard.
func (c *flowCache) refresh(e *flowEntry, repoDir string, limit time.Duration) (block map[string]any) {
	defer func() {
		if r := recover(); r != nil {
			dashErr(fmt.Sprintf("flow numbers of %s: %v", repoDir, r))
			block = nil
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		e.block, e.at, e.busy = block, c.now(), false
	}()
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	r, err := c.measure(ctx, repoDir, c.now())
	if err != nil {
		return nil
	}
	return map[string]any{
		"window_days": r.WindowDays, "at": r.At, "ref": r.Ref,
		"shipped": r.Shipped, "lead": r.Lead, "repair": r.Repair,
	}
}

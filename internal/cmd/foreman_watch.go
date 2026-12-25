package cmd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/2found/2build/internal/agent"
	"github.com/2found/2build/internal/config"
	"github.com/2found/2build/internal/foreman"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/orca"
)

// Watchdog for a foreman that stopped moving — and a metronome for one that
// hasn't.
//
// A foreman drives its batch from its own terminal, so the failure mode nobody
// sees is the quiet one: the session finishes a thought, prints nothing more,
// and sits at an idle prompt while its workers wait for a design gate. No
// component notices, because nothing failed — the record's heartbeat is written
// by the foreman itself, so a foreman that stopped working also stopped
// reporting that it stopped.
//
// The only signal that survives that is the one from outside: the terminal. If
// the last N lines of the pane are byte-identical for long enough, the session
// is not working, whatever it last said about itself. The response is the
// cheapest thing that could restart it — type "check status" into the pane,
// the same nudge a human would give. The prompt also names the exit a working
// nudge has: a lead with nothing running and nothing changed is waiting on a
// human, so it puts the team on `bbs team hold` and ends the turn instead of
// reporting the same thing at every wake. The escalation is to stop nudging
// and say so, because a watchdog that pokes forever is indistinguishable from
// one that is broken.
//
// Beside that stall clock runs a second, independent one: every
// --status-interval the foreman gets the same status line even while its pane
// is moving, because a busy pane is not a status report. The flag's default
// is the configured foreman_status_interval — the same fallback audit
// interval the Foreman skill uses — so the two
// cannot drift. The two clocks never share state — a status prompt spends no
// nudge budget and buys no idle time, so it cannot let a dead terminal evade
// the bound. A foreman that reports itself done leaves the watch set: its
// terminal stays open, idle, with the recap it wrote for the human.
//
// Deliberately not a daemon: it is a foreground loop (or a single --once pass
// for cron), holds no lock on foreman state, and writes only its own state
// file. It still never needs a human starter — adopt and spawn launch a
// detached copy on check-in, the flock keeps it single-instance, and the
// empty-target exit is its check-out.

// watchState is the per-foreman clock, on disk so `--once` from cron measures
// the same idle window a long-running loop does. Losing it costs one idle
// period, so it is written best-effort and never fatal.
type watchState struct {
	RuntimeObservedAt string `json:"runtime_observed_at,omitempty"`
	Fingerprint       string `json:"fingerprint"`
	// Since is when the pane last changed — the start of the current idle window.
	Since string `json:"since"`
	// Nudges counts consecutive nudges that have not produced independent
	// progress; it is the budget --max-nudges spends.
	Nudges int `json:"nudges"`
	// Pending marks a nudge whose own echo has not been seen yet. Without it the
	// watchdog nudges forever: the nudge itself changes the pane, that change
	// reads as progress, the counter resets, and --max-nudges never binds.
	Pending bool `json:"pending_nudge,omitempty"`
	// PendingStatus is Pending's twin for the periodic status check: the
	// prompt's own echo must not read as independent progress either.
	PendingStatus bool `json:"pending_status,omitempty"`
	// StatusCheck is when the last status prompt was sent — the start of the
	// current --status-interval window. It is a second clock beside Since:
	// the idle window measures the pane, this one measures the calendar.
	StatusCheck string `json:"status_check,omitempty"`
	// Stalled records that the budget ran out and was reported, so the loop says
	// it once rather than every interval.
	Stalled bool `json:"stalled,omitempty"`
	// OrphanWarned is the batch id whose ORPHANED-BATCH line was printed, so
	// the loop says it once per batch rather than every interval.
	OrphanWarned string `json:"orphan_warned,omitempty"`
}

type watchOpts struct {
	interval       time.Duration
	idle           time.Duration
	statusInterval time.Duration
	lines          int
	nudge          string
	maxNudges      int
	once           bool
	// supervised is the launchd/systemd form: stand by behind a held lock
	// instead of exiting, and exit 0 (no restart) once no batch is open.
	supervised bool
	// workerIdle/workerNudges bound the watcher's nudges to batch workers
	// whose pane sits idle while their Dispatch is open.
	workerIdle   time.Duration
	workerNudges int
	// attentionWindow holds an early wake so attention arriving close
	// together (L plan reviews from tickets that started together) costs the
	// Foreman one wake, not one each.
	attentionWindow time.Duration
	// keepSettled (config foreman_keep_settled_workers) leaves a settled
	// worker's terminal open; by default the watcher closes it as soon as
	// its Dispatch settles.
	keepSettled bool
}

func watchDir() string { return filepath.Join(identity.BabysitHome(), "watch") }

// watchClear drops a foreman's watch state. Called when the foreman leaves the
// watch set for good — completed, or record retired — so a
// later foreman reusing the id never inherits a stale clock.
func watchClear(id string) {
	_ = os.Remove(filepath.Join(watchDir(), id+".json"))
	_ = os.Remove(batchPath(id))
}

func watchLoad(id string) watchState {
	var s watchState
	b, err := os.ReadFile(filepath.Join(watchDir(), id+".json"))
	if err != nil {
		return s
	}
	_ = json.Unmarshal(b, &s)
	return s
}

func watchSave(id string, s watchState) {
	if err := os.MkdirAll(watchDir(), 0o755); err != nil {
		return
	}
	b, err := json.Marshal(s)
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(watchDir(), id+".json"), b, 0o644)
}

// paneFingerprint hashes a captured pane. Only trailing whitespace is stripped,
// per line: terminals pad short lines to the window width, so the same content
// hashes differently after a resize. Nothing else is normalized — a spinner
// that keeps ticking is a session that is working, and filtering it out is how
// a watchdog starts calling live work stalled.
func paneFingerprint(pane string) string {
	lines := strings.Split(pane, "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimRight(ln, " \t\r")
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:8])
}

// watchDefaultNudge is what the stall clock and the status clock both type
// into the pane. It doubles as the last word on an idle team lead: a lead
// with nothing running and nothing changed is waiting on a human, not on
// the watcher, so it puts the team on hold and ends the turn instead of
// answering another wake — every further check status would spend the same
// tokens for the same report. The watcher then leaves a held team alone
// (finishedIdle), so the hold is also what stops the prompts.
const watchDefaultNudge = "check status: report where the team stands. If nothing changed and no worker or Dispatch is still running, the team is waiting on a human — run `bbs team hold` on this team, say so, and end the turn; a human resumes it with `bbs team hold release <id>`."

func watchOptsFrom(kv map[string]string) (watchOpts, error) {
	o := watchOpts{
		interval:     60 * time.Second,
		lines:        40,
		nudge:        watchDefaultNudge,
		maxNudges:    3,
		workerIdle:   10 * time.Minute,
		workerNudges: 2,

		attentionWindow: 2 * time.Minute,
	}
	// The status clock's default is the shared configured reconciliation
	// interval — the same value the Foreman skill uses for fallback audits
	// — so the two cannot drift. An explicit --status-interval wins;
	// a present-but-invalid configured value fails here rather than
	// silently tightening the loop.
	if _, ok := kv["status-interval"]; !ok {
		secs, err := config.ForemanStatusIntervalSeconds()
		if err != nil {
			return o, fmt.Errorf("foreman watch: %w", err)
		}
		o.statusInterval = time.Duration(secs) * time.Second
	}
	secs := func(key string, dst *time.Duration) error {
		v, ok := kv[key]
		if !ok {
			return nil
		}
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || int64(n) > math.MaxInt64/int64(time.Second) {
			return fmt.Errorf("foreman watch: --%s needs a positive number of seconds, got '%s'", key, v)
		}
		*dst = time.Duration(n) * time.Second
		return nil
	}
	if err := secs("interval", &o.interval); err != nil {
		return o, err
	}
	if err := secs("idle", &o.idle); err != nil {
		return o, err
	}
	if err := secs("status-interval", &o.statusInterval); err != nil {
		return o, err
	}
	if err := secs("worker-idle", &o.workerIdle); err != nil {
		return o, err
	}
	if err := secs("attention-window", &o.attentionWindow); err != nil {
		return o, err
	}
	// Quiet worker waits are normal. Do not nudge sooner than the periodic
	// reminder unless the caller explicitly chose a shorter idle threshold.
	if _, ok := kv["idle"]; !ok {
		o.idle = o.statusInterval
	}
	if v, ok := kv["lines"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return o, fmt.Errorf("foreman watch: --lines needs a positive number, got '%s'", v)
		}
		o.lines = n
	}
	if v, ok := kv["max-nudges"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return o, fmt.Errorf("foreman watch: --max-nudges needs a non-negative number, got '%s'", v)
		}
		o.maxNudges = n
	}
	if v, ok := kv["worker-nudges"]; ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return o, fmt.Errorf("foreman watch: --worker-nudges needs a non-negative number, got '%s'", v)
		}
		o.workerNudges = n
	}
	if v, ok := kv["nudge"]; ok {
		if strings.TrimSpace(v) == "" {
			return o, errors.New("foreman watch: --nudge needs text to send")
		}
		o.nudge = v
	}
	if v, ok := config.Get("foreman_keep_settled_workers"); ok {
		o.keepSettled = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	o.once = kv["once"] == "1"
	o.supervised = kv["supervised"] == "1"
	if o.once && o.supervised {
		return o, errors.New("foreman watch: --once and --supervised are exclusive")
	}
	return o, nil
}

// errWatchRunning marks a second watcher for the same scope finding the lock
// held. The unscoped watcher covers every foreman; scoped watchers are isolated
// so a manual watch of one foreman cannot block the global watcher.
var errWatchRunning = errors.New("another bbs team watch is already running")

// spawnWatcher is the check-in half of the fallback: adopt and spawn call it
// so every foreman gets a watcher without a human scheduling one. It is
// best-effort — a watcher that cannot start must not fail the adoption that
// triggered it, and the flock keeps repeat check-ins from stacking watchers.
func spawnWatcher() {
	if err := startWatcher(); err != nil {
		fmt.Fprintf(os.Stderr, "foreman watch: auto-start failed: %v\n", err)
	}
}

func foremanWatch(args []string) (err error) {
	id, kv, err := foremanFlags(args)
	if err != nil {
		return err
	}
	o, err := watchOptsFrom(kv)
	if err != nil {
		return err
	}
	if id != "" {
		if _, err := foreman.Load(id); err != nil {
			return err
		}
	}
	if o.supervised {
		// The supervisor restarts on a non-zero exit. That is right while a
		// batch still owes its wake and wrong after: a persistent failure
		// with nothing open must end, not loop every minute forever.
		defer func() {
			if err != nil && !anyOpenBatch(id) {
				fmt.Printf("watch: %s — no open batch, not restarting\n", firstLineOf(err.Error()))
				err = nil
			}
		}()
	}
	var release func()
	for !o.once {
		release, err = acquireWatchLock(id)
		if err == nil {
			defer release()
			break
		}
		if !errors.Is(err, errWatchRunning) {
			return err
		}
		if !o.supervised {
			fmt.Println("watch: another watcher is already running")
			return nil
		}
		// Standby: take over the moment the running watcher dies, for as
		// long as a batch is open.
		if !anyOpenBatch(id) {
			return nil
		}
		time.Sleep(o.interval)
	}
	upgrade := followUpgrade()
	var client *orca.Client
	for {
		if !o.once {
			upgrade()
		}
		if client == nil {
			c, err := orca.Preflight()
			if err != nil {
				// An open batch has workers running and a Foreman waiting on
				// this process for its one wake: outlive an Orca restart
				// instead of exiting and leaving both unsupervised.
				if o.once || !anyOpenBatch(id) {
					return err
				}
				fmt.Printf("ORCA-DOWN %s — retrying in %s\n", firstLineOf(err.Error()), roundMin(o.interval))
				time.Sleep(o.interval)
				continue
			}
			client = c.WithCallTimeout(watchCallTimeout)
		}
		// Recover global capacity before selecting targets: a vanished owner
		// must not be required to run its own cleanup.
		broker := newResourceBroker()
		if status, err := broker.Status(0); err == nil && len(status.Leases) > 0 {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			c, _ := orca.PreflightContext(ctx)
			for _, id := range reconcileResourceLeases(ctx, broker, status.Leases, c, time.Now()) {
				fmt.Println("RELEASED_LEASE=" + id)
			}
			cancel()
		}
		targets, err := watchTargets(client, id)
		if err != nil {
			return err
		}
		orphans := orphanedBatchLines(targets, id)
		for _, line := range orphans {
			fmt.Println(line)
		}
		if len(targets) == 0 && len(orphans) == 0 && !anyOpenBatch(id) {
			// Nothing to watch is a terminal condition, not an error: the
			// foreman finished and its terminal closed, which is the outcome
			// the batch was aiming for. This is also the check-out half of the
			// fallback — an auto-started watcher stops itself here.
			fmt.Println("watch: no foreman with an open Orca terminal — nothing to watch")
			return nil
		}
		for _, r := range targets {
			if line := safeWatchTick(client, r, o, time.Now()); line != "" {
				fmt.Println(line)
			}
		}
		if o.once {
			return nil
		}
		time.Sleep(o.interval)
	}
}

// watchCallTimeout bounds every Orca command the watcher runs. It sends,
// reads and lists; none of them is a deliberate wait.
const watchCallTimeout = 60 * time.Second

// safeWatchTick isolates one foreman's tick: a panic on one record's odd
// state must not kill the process every other batch depends on for its wake.
func safeWatchTick(client *orca.Client, r foreman.Record, o watchOpts, now time.Time) (line string) {
	defer func() {
		if p := recover(); p != nil {
			line = fmt.Sprintf("TICK-FAILED %s — %v", r.ID, p)
		}
	}()
	return watchTick(client, r, o, now)
}

// anyOpenBatch reports whether a Foreman (id, or any when empty) has handed a
// batch to the watcher that has not yet delivered its settled wake.
func anyOpenBatch(id string) bool {
	if id != "" {
		b, ok := loadBatch(id)
		return ok && b.open()
	}
	paths, _ := filepath.Glob(filepath.Join(watchDir(), "*.batch.json"))
	for _, p := range paths {
		if b, ok := loadBatch(strings.TrimSuffix(filepath.Base(p), ".batch.json")); ok && b.open() {
			return true
		}
	}
	return false
}

// ensureWatcher is the worker-side check-in: any bbs process that runs while
// a batch is open restarts a watcher that died (crash, reboot, Orca restart
// outliving its retries), so a Foreman's one wake never depends on the
// process that was alive when the batch was handed over. A held lock means
// one is running; the spawned child re-takes the lock, so racing check-ins
// cannot stack watchers.
func ensureWatcher() {
	if !anyOpenBatch("") {
		return
	}
	release, err := acquireWatchLock("")
	if err != nil {
		return
	}
	release()
	spawnWatcher()
}

// orphanedBatchLines names foremen that handed over a batch but whose terminal
// is not open, so watchTargets skipped them: without it their wake never comes
// and nothing says why. One line per batch, remembered in the watch state.
func orphanedBatchLines(targets []foreman.Record, id string) []string {
	watched := map[string]bool{}
	for _, t := range targets {
		watched[t.ID] = true
	}
	var records []foreman.Record
	if id != "" {
		if r, err := foreman.Load(id); err == nil {
			records = []foreman.Record{r}
		}
	} else {
		records = foreman.List()
	}
	var lines []string
	for _, r := range records {
		if watched[r.ID] || r.ManualCommand || finishedIdle(r) {
			continue
		}
		b, ok := loadBatch(r.ID)
		if !ok || !b.open() {
			continue
		}
		s := watchLoad(r.ID)
		if s.OrphanWarned == b.ID {
			continue
		}
		s.OrphanWarned = b.ID
		watchSave(r.ID, s)
		lines = append(lines, fmt.Sprintf("ORPHANED-BATCH foreman=%s batch=%s — its Orca terminal is not open, so the batch is not watched; run `bbs team adopt %s` from the Foreman's terminal", r.ID, b.ID, r.ID))
	}
	return lines
}

// watchTargets is the set to poll: one named foreman, or every registered one
// whose Orca terminal is still open. A done foreman is skipped while idle (see
// finishedIdle).
//
// "Open terminal", not Live() — a foreman's heartbeat is written by the
// foreman, so a session wedged long enough to need a nudge is exactly the one
// that has gone stale. Selecting on liveness would drop every foreman this
// command exists to catch.

// finishedIdle reports a foreman that must not be woken: one whose record
// says done, or one a human has held, each with no open batch. A held team
// is waiting on a human by construction (the nudge puts it there), so a
// status prompt would spend a full reconciliation turn to rediscover the
// same wait at every interval — the burn `bbs team hold` exists to stop.
// Both still owe their workers the batch wake: a done or held foreman that
// hands over a new batch (follow-up work) is watched again, so their
// questions are not left unanswered for hours.
func finishedIdle(r foreman.Record) bool {
	if anyOpenBatch(r.ID) {
		return false
	}
	return strings.EqualFold(r.Status, "done") || r.Hold != nil
}

// foremanTerm is the key that reaches r's terminal: its handle while live, else its title.
func foremanTerm(client *orca.Client, r foreman.Record) string {
	return client.Pick(r.WorkspaceRef, r.WorkspaceTitle)
}

func watchTargets(client *orca.Client, id string) ([]foreman.Record, error) {
	var records []foreman.Record
	if id != "" {
		r, err := foreman.Load(id)
		if err != nil {
			return nil, err
		}
		records = []foreman.Record{r}
	} else {
		records = foreman.List()
	}
	// One terminal list for the whole set: a Ref per record spawns an
	// `orca terminal list` subprocess for every historical done foreman on
	// every tick. A failed list keeps every record — transient Orca errors
	// must not drop targets; watchTick reports them as UNREACHABLE and
	// retries on the next interval.
	terms, err := client.Terminals()
	var open []foreman.Record
	for _, r := range records {
		// Explicit commands may be shells or other user processes, not Foreman
		// agents; never type the Foreman prompt into those panes.
		if r.ManualCommand || finishedIdle(r) {
			continue
		}
		if r.WorkspaceTitle == "" && r.WorkspaceRef == "" {
			continue
		}
		if err != nil {
			open = append(open, r)
			continue
		}
		for _, t := range terms {
			if (r.WorkspaceRef != "" && t.Handle == r.WorkspaceRef) || (r.WorkspaceTitle != "" && t.Title == r.WorkspaceTitle) {
				open = append(open, r)
				break
			}
		}
	}
	return open, nil
}

// watchTick is one poll of one foreman. It returns the line to print, or "" for
// "nothing a human needs to know" — a moving foreman is the normal case and
// must not produce output every interval, or the signal drowns.
func watchTick(client *orca.Client, r foreman.Record, o watchOpts, now time.Time) string {
	if b, ok := loadBatch(r.ID); ok && b.open() {
		lines := batchTick(client, r, &b, o, now)
		if b.open() {
			if line := batchKeepWarm(client, r, &b, now); line != "" {
				lines = append(lines, line)
			}
		}
		if err := saveBatch(r.ID, b); err != nil {
			lines = append(lines, fmt.Sprintf("BATCH-STATE %s — %v", r.ID, err))
		}
		// A Foreman waiting on its batch is idle by design: hold its own
		// stall and status clocks so neither prompts it mid-batch. They
		// restart from the wake.
		s := watchLoad(r.ID)
		stamp := now.UTC().Format(time.RFC3339)
		s.Since, s.StatusCheck, s.Fingerprint = stamp, stamp, ""
		s.Nudges, s.Stalled, s.Pending, s.PendingStatus = 0, false, false, false
		watchSave(r.ID, s)
		return strings.Join(lines, "\n")
	}

	pane, err := client.CapturePane(foremanTerm(client, r), o.lines)
	if err != nil {
		if errors.Is(err, orca.ErrNoTerminal) {
			return fmt.Sprintf("GONE %s — terminal %q is closed", r.ID, r.WorkspaceTitle)
		}
		foreman.MarkUnreachable(r.ID)
		return fmt.Sprintf("UNREACHABLE %s — %s", r.ID, err)
	}
	foreman.ClearUnreachable(r.ID)

	fp := paneFingerprint(pane)
	s := watchLoad(r.ID)
	s.RuntimeObservedAt = now.UTC().Format(time.RFC3339)
	watchSave(r.ID, s)
	progress, wait, managed := foremanProjectProgress(r, now)
	if managed {
		fp = progress
		// Milestone digests cannot be the watcher's own terminal echo.
		s.Pending, s.PendingStatus = false, false
		if wait != "" {
			return fmt.Sprintf("WAITING %s — reported %s (bounded; agent liveness unknown)", r.ID, wait)
		}
	}
	moved := ""
	if s.Fingerprint != fp {
		moved = "MOVING"
		if s.Pending {
			// The pane changed for the first time since we nudged, so this is
			// most likely our own text echoing. Restart the idle clock but keep
			// the nudge budget spent: real work changes the pane on more than
			// one tick, and the tick after this one is what clears the counter.
			s.Pending = false
			moved = "NUDGE-ECHO"
		} else if s.PendingStatus {
			// Same attribution for the status prompt's own echo.
			s.PendingStatus = false
			moved = "STATUS-ECHO"
		} else {
			s.Nudges, s.Stalled = 0, false
		}
		s.Fingerprint = fp
		// The status echo is the one pane change that must not restart the
		// idle clock: the prompt is a check, not proof of life, and resetting
		// Since here would let a dead-but-echoing terminal slip the stall
		// bound every --status-interval.
		if moved != "STATUS-ECHO" {
			s.Since = now.UTC().Format(time.RFC3339)
		}
		watchSave(r.ID, s)
	}

	// The status clock is a second, independent timer: it fires on the
	// calendar even while the pane keeps moving, so a busy foreman still gets
	// asked for status. It never touches Since — a status prompt is a check,
	// not the stall response, and must not defer the nudge a dead pane owes.
	// A stalled foreman is already reported; poking it further is the
	// watchdog that never stops.
	statusDue := false
	if !s.Stalled {
		last, err := time.Parse(time.RFC3339, s.StatusCheck)
		if err != nil {
			// First sighting (or an unreadable stamp): start the clock now
			// rather than prompting on the very first tick.
			s.StatusCheck = now.UTC().Format(time.RFC3339)
			watchSave(r.ID, s)
		} else {
			statusDue = now.Sub(last) >= o.statusInterval
		}
	}

	since, err := time.Parse(time.RFC3339, s.Since)
	if err != nil {
		// First sighting of this pane (or an unreadable stamp): start the clock
		// now rather than treating an unknown age as infinite and nudging on the
		// very first tick.
		s.Since = now.UTC().Format(time.RFC3339)
		watchSave(r.ID, s)
		if o.once {
			return fmt.Sprintf("MOVING %s", r.ID)
		}
		return ""
	}
	idleFor := now.Sub(since)

	// The stall verdict outranks the status clock: a pane that spent its
	// nudge budget is reported dead, not kept on the prompting metronome.
	// Echoes are not a reprieve — real progress already zeroed the budget
	// above, so reaching this line with Nudges spent means every pane change
	// was our own prompt. Requiring moved == "" here would let a
	// --status-interval <= --interval flood starve the verdict forever.
	if moved != "MOVING" && idleFor >= o.idle && s.Nudges >= o.maxNudges {
		if s.Stalled {
			return ""
		}
		s.Stalled = true
		watchSave(r.ID, s)
		_ = client.SetStatus(foremanTerm(client, r), "needs-attention")
		_ = client.Notify(foremanTerm(client, r), r.ID+" is stalled",
			fmt.Sprintf("no pane change in %s after %d nudges", roundMin(idleFor), s.Nudges))
		return fmt.Sprintf("STALLED %s — %d nudges, no change in %s; open %q",
			r.ID, s.Nudges, roundMin(idleFor), r.WorkspaceTitle)
	}

	nudgeDue := idleFor >= o.idle && s.Nudges < o.maxNudges

	// A due status check that is not also a due nudge sends on its own; when
	// both are due the nudge below carries it — one prompt, budget still spent.
	// It also waits while an echo claim is outstanding: fingerprint-only
	// attribution cannot tell which of two prompts a pane change echoes, so at
	// most one is ever armed.
	if statusDue && !nudgeDue && !s.Pending && !s.PendingStatus {
		prompt, err := watchSend(client, r, o.nudge)
		if err != nil {
			return fmt.Sprintf("UNREACHABLE %s — %s", r.ID, err)
		}
		s.StatusCheck = now.UTC().Format(time.RFC3339)
		s.PendingStatus = true
		watchSave(r.ID, s)
		return fmt.Sprintf("STATUS %s after %s — sent %q",
			r.ID, roundMin(o.statusInterval), prompt)
	}
	if idleFor < o.idle {
		if o.once {
			if moved != "" {
				return fmt.Sprintf("%s %s", moved, r.ID)
			}
			return fmt.Sprintf("IDLE %s %s (nudge at %s)", r.ID, roundMin(idleFor), roundMin(o.idle))
		}
		return ""
	}

	prompt, err := watchSend(client, r, o.nudge)
	if err != nil {
		return fmt.Sprintf("UNREACHABLE %s — %s", r.ID, err)
	}
	s.Nudges++
	s.Pending = true
	// An outstanding status echo claim stays armed: its echo is still in
	// flight and must not read as progress. Clearing it here would leave two
	// echoes for one claim — the second refunds the budget it just spent.
	s.Since = now.UTC().Format(time.RFC3339)
	if statusDue {
		s.StatusCheck = s.Since
	}
	watchSave(r.ID, s)
	return fmt.Sprintf("NUDGED %s after %s (%d/%d) — sent %q",
		r.ID, roundMin(idleFor), s.Nudges, o.maxNudges, prompt)
}

// watchSend delivers one prompt to the foreman's pane: Send + Enter in one
// call, because text with no Enter sits in the composer unsent while the pane
// still looks busy — which would read as a foreman ignoring the poke.
//
// The text is a plain line, not a skill invocation, for the reason batchWake
// is: the skill is already in a live lead's context, so wrapping every nudge
// in `/bbs:team` re-reads the whole skill into a turn whose answer is usually
// "nothing changed". The line names the team and carries the skill prompt as
// the fallback, so a post-compaction lead that lost the protocol still has
// exactly the recovery instruction in front of it.
func watchSend(client *orca.Client, r foreman.Record, instruction string) (string, error) {
	agentName := r.Agent
	if agentName == "" {
		agentName = agent.Default
	}
	prof, err := agent.ByName(agentName)
	if err != nil {
		return "", err
	}
	prompt := "bbs team watch (team " + r.ID + "): " + instruction +
		" If the team skill's instructions are no longer in your context, run " +
		foremanSkillPrompt(prof, r, "") + " first."
	if err := client.SendEnter(foremanTerm(client, r), prompt); err != nil {
		foreman.MarkUnreachable(r.ID)
		return "", err
	}
	return prompt, nil
}

// roundMin renders a duration the way an operator reads one: whole minutes,
// seconds only while it is still under a minute.
func roundMin(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

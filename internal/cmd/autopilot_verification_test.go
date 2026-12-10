package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerificationProducerAndCrashRetry(t *testing.T) {
	repo, env := initReadinessFixture(t)
	t.Chdir(repo)
	a := &apState{slug: env.Slug, branch: env.Branch, ticket: env.Ticket, stateRoot: env.ProjectHome}
	for _, gate := range []string{"review-pr", "qa"} {
		var err error
		out := captureStdout(t, func() {
			err = a.verificationCommand([]string{"begin", "--gate", gate, "--owner", "worker", "--handle", "session-test", "--transport", "test", "--harness", "test"})
		})
		if err != nil {
			t.Fatal(err)
		}
		var e struct {
			Data attemptRecord `json:"data"`
		}
		if err := json.Unmarshal([]byte(out), &e); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(t.TempDir(), "result.json")
		if err := writeJSONAtomic(file, map[string]interface{}{"checks": []map[string]interface{}{{"argv": []string{"git", "diff", "--check"}, "cwd": repo, "exit_code": 0, "log_path": filepath.Join(env.ProjectHome, "tickets", env.Ticket, "evidence", "check.log")}}, "unresolved_findings": []interface{}{}, "limitations": []interface{}{}}); err != nil {
			t.Fatal(err)
		}
		args := []string{"record", "--attempt", e.Data.ID, "--file", file}
		captureStdout(t, func() { err = a.verificationCommand(args) })
		if err != nil {
			t.Fatal(err)
		}
		if gate == "qa" {
			// Simulate a crash after writing pending evidence but before the
			// running attempt was advanced to completed.
			home := filepath.Join(env.ProjectHome, "tickets", env.Ticket)
			if err := writeAttemptRecord(filepath.Join(home, "attempts", e.Data.ID+".json"), &e.Data); err != nil {
				t.Fatal(err)
			}
			cp, err := readStrictObject(filepath.Join(home, "checkpoint.json"), true)
			if err != nil {
				t.Fatal(err)
			}
			cp["active_attempt_id"] = e.Data.ID
			if err := writeJSONAtomic(filepath.Join(home, "checkpoint.json"), cp); err != nil {
				t.Fatal(err)
			}
		}
		captureStdout(t, func() { err = a.verificationCommand(args) })
		if err != nil {
			t.Fatalf("crash retry failed: %v", err)
		}
	}
	ready, err := evaluateReadiness(env, "review")
	if err != nil || !ready.Ready {
		t.Fatalf("produced evidence unusable: %+v %v", ready, err)
	}
	// A code change never stales a recorded gate.
	mustWrite(t, filepath.Join(repo, "tracked.txt"), "edited after the gate\n")
	ready, err = evaluateReadiness(env, "review")
	if err != nil || !ready.Ready {
		t.Fatalf("post gate edit staled the gate: %+v %v", ready, err)
	}
}

// Editing while a gate runs is normal work: the gate still records.
func TestVerificationRecordsDespiteEditsDuringGate(t *testing.T) {
	repo, env := initReadinessFixture(t)
	t.Chdir(repo)
	a := &apState{slug: env.Slug, branch: env.Branch, ticket: env.Ticket, stateRoot: env.ProjectHome}
	var err error
	out := captureStdout(t, func() {
		err = a.verificationCommand([]string{"begin", "--gate", "qa", "--owner", "worker", "--handle", "test", "--transport", "test"})
	})
	if err != nil {
		t.Fatal(err)
	}
	var e struct {
		Data attemptRecord `json:"data"`
	}
	json.Unmarshal([]byte(out), &e)
	mustWrite(t, filepath.Join(env.ProjectHome, "tickets", env.Ticket, "requirement.md"), "requirement changed during gate\n")
	mustWrite(t, filepath.Join(repo, "tracked.txt"), "code changed during gate\n")
	mustWrite(t, filepath.Join(env.ProjectHome, "tickets", env.Ticket, "evidence", "check.log"), "ok\n")
	file := filepath.Join(t.TempDir(), "result.json")
	writeJSONAtomic(file, map[string]interface{}{"checks": []map[string]interface{}{{"argv": []string{"test"}, "cwd": repo, "exit_code": 0, "log_path": filepath.Join(env.ProjectHome, "tickets", env.Ticket, "evidence", "check.log")}}})
	if err := a.verificationCommand([]string{"record", "--attempt", e.Data.ID, "--file", file}); err != nil {
		t.Fatalf("an edit during the gate failed it: %v", err)
	}
}

// One review-pr --fix pass is the review gate: the fixes it applies bind the
// evidence to the post-fix tree instead of demanding another review round.
func TestVerificationReviewFixBindsPostFixTree(t *testing.T) {
	repo, env := initReadinessFixture(t)
	t.Chdir(repo)
	a := &apState{slug: env.Slug, branch: env.Branch, ticket: env.Ticket, stateRoot: env.ProjectHome}
	var err error
	out := captureStdout(t, func() {
		err = a.verificationCommand([]string{"begin", "--gate", "review-pr", "--owner", "worker", "--handle", "test", "--transport", "test"})
	})
	if err != nil {
		t.Fatal(err)
	}
	var e struct {
		Data attemptRecord `json:"data"`
	}
	json.Unmarshal([]byte(out), &e)
	mustWrite(t, filepath.Join(repo, "tracked.txt"), "review fix")
	log := filepath.Join(env.ProjectHome, "tickets", env.Ticket, "evidence", "check.log")
	mustWrite(t, log, "tests ok\n")
	file := filepath.Join(t.TempDir(), "result.json")
	writeJSONAtomic(file, map[string]interface{}{"checks": []map[string]interface{}{{"argv": []string{"test"}, "cwd": repo, "exit_code": 0, "log_path": log}}})
	if err := a.verificationCommand([]string{"record", "--attempt", e.Data.ID, "--file", file}); err != nil {
		t.Fatalf("review fix rejected: %v", err)
	}
	ready, err := evaluateReadiness(env, "review")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range ready.Gates {
		if g.Name == "review-pr" && g.State != "pass" {
			t.Fatalf("post-fix review gate not current: %+v", ready)
		}
	}
}

// A gate needs a ticket and a checkpoint this bbs can read: no ticket is a
// rejection, not a panic, and a newer schema is named as such rather than as v1.
func TestVerificationBeginRefusesWithoutUsableCheckpoint(t *testing.T) {
	repo, env := initReadinessFixture(t)
	t.Chdir(repo)
	begin := []string{"begin", "--gate", "qa", "--owner", "worker", "--handle", "session-test", "--transport", "test", "--harness", "test"}
	none := &apState{slug: env.Slug, branch: env.Branch, stateRoot: env.ProjectHome}
	if err := none.verificationCommand(begin); err == nil || !strings.Contains(err.Error(), "needs a ticket") {
		t.Fatalf("begin without a ticket = %v, want a ticket refusal", err)
	}

	cpPath := filepath.Join(env.ProjectHome, "tickets", env.Ticket, "checkpoint.json")
	a := &apState{slug: env.Slug, branch: env.Branch, ticket: env.Ticket, stateRoot: env.ProjectHome}
	if err := os.Remove(cpPath); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := a.verificationCommand(begin); err == nil || !strings.Contains(err.Error(), "checkpoint --refresh") {
		t.Fatalf("begin without a checkpoint = %v, want the refresh command", err)
	}

	mustWrite(t, cpPath, `{"schema_version":3,"ticket":"`+env.Ticket+`","run_id":"run-x"}`)
	if err := a.verificationCommand(begin); err == nil || !strings.Contains(err.Error(), "newer than this bbs supports") {
		t.Fatalf("begin on schema_version 3 = %v, want CHECKPOINT_UNSUPPORTED", err)
	}
}

// A rejected record leaves no log behind, and a leftover log (an older bbs
// or a crash) never blocks a corrected retry that carries different logs.
func TestVerificationRejectedRecordLeavesNoBlockingLog(t *testing.T) {
	repo, env := initReadinessFixture(t)
	t.Chdir(repo)
	a := &apState{slug: env.Slug, branch: env.Branch, ticket: env.Ticket, stateRoot: env.ProjectHome}
	var err error
	out := captureStdout(t, func() {
		err = a.verificationCommand([]string{"begin", "--gate", "qa", "--owner", "worker", "--handle", "test", "--transport", "test"})
	})
	if err != nil {
		t.Fatal(err)
	}
	var e struct {
		Data attemptRecord `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &e); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(env.ProjectHome, "tickets", env.Ticket)
	log := filepath.Join(home, "evidence", "check.log")
	mustWrite(t, log, "first run\n")
	file := filepath.Join(t.TempDir(), "result.json")
	record := func(cwd string) error {
		if err := writeJSONAtomic(file, map[string]interface{}{"checks": []map[string]interface{}{{"argv": []string{"test"}, "cwd": cwd, "exit_code": 0, "log_path": log}}}); err != nil {
			t.Fatal(err)
		}
		var err error
		captureStdout(t, func() { err = a.verificationCommand([]string{"record", "--attempt", e.Data.ID, "--file", file}) })
		return err
	}
	if err := record(filepath.Join(repo, "missing-dir")); err == nil {
		t.Fatal("record with a missing cwd was accepted")
	}
	logDir := filepath.Join(home, "evidence", "verification", "logs", e.Data.ID)
	if _, err := os.Stat(logDir); !os.IsNotExist(err) {
		t.Fatalf("rejected record left logs behind: %v", err)
	}
	// An orphan in the layout older builds wrote must not collide either.
	mustMkdirAll(t, logDir)
	mustWrite(t, filepath.Join(logDir, "0.log"), "orphan from an older bbs\n")
	mustWrite(t, log, "rerun after the fix\n")
	if err := record(repo); err != nil {
		t.Fatalf("corrected retry blocked: %v", err)
	}
}

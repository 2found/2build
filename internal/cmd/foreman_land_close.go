package cmd

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/2found/2build/internal/orca"
)

// closeLandedWorkerTerminals closes every Orca terminal working in paths and
// returns their handles. Best effort: without Orca there is nothing to close,
// and the caller's own terminal is never closed.
var closeLandedWorkerTerminals = func(paths []string) []string {
	closed := []string{}
	if len(paths) == 0 {
		return closed
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client, err := orca.PreflightContext(ctx)
	if err != nil {
		return closed
	}
	terms, err := client.Terminals()
	if err != nil {
		return closed
	}
	want := map[string]bool{}
	for _, path := range paths {
		want[physicalPath(path)] = true
	}
	self := os.Getenv("ORCA_TERMINAL_HANDLE")
	for _, t := range terms {
		if t.Handle == "" || t.Handle == self || t.WorktreePath == "" || !want[physicalPath(t.WorktreePath)] {
			continue
		}
		if client.Close(t.Handle) == nil {
			closed = append(closed, t.Handle)
		}
	}
	return closed
}

func physicalPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return filepath.Clean(path)
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	if sha == "" {
		return "(none)"
	}
	return sha
}

package cmd

import (
	"path/filepath"

	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/ticket"
)

// seedCheckpoint gives a freshly created ticket its schema_version 2
// checkpoint, so every ticket can run gates without a migration step. It
// records identity only: the creator's cwd need not be the ticket's checkout,
// so head_sha is left to the first checkpoint written from the work (start_sha
// is used only where it is an ancestor of the verified checkout's HEAD).
func seedCheckpoint(env identity.Env, start string) error {
	st := ticket.New(env)
	return withLock(st, func() error {
		path := filepath.Join(st.Home(), "checkpoint.json")
		if fileExists(path) {
			return nil
		}
		now := isoNow()
		cp := map[string]interface{}{}
		if err := upgradeCheckpoint(st.Home(), env.Ticket, cp, now); err != nil {
			return err
		}
		cp["ticket"], cp["slug"], cp["branch"], cp["revision"], cp["updated_at"] = env.Ticket, env.Slug, env.Branch, 1, now
		// Where the work began, "" when no checkout is known yet: writeLanding
		// reads it when the work was committed before its first gate.
		cp["start_sha"] = start
		return writeJSONAtomic(path, cp)
	})
}

// setStartSHA fills start_sha of a checkpoint seeded without one. The caller
// holds the ticket's lock.
func setStartSHA(st *ticket.Store, sha string) error {
	path := filepath.Join(st.Home(), "checkpoint.json")
	cp := readJSONObject(path)
	if cp == nil || cp["start_sha"] != "" {
		return nil
	}
	cp["start_sha"] = sha
	return writeJSONAtomic(path, cp)
}

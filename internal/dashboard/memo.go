package dashboard

import (
	"errors"
	"io/fs"
	"os"
	"time"
)

// Memo keeps what was parsed out of each file, and reads a file again only when
// its mtime or size changed. The zero value is ready; the owner locks it.
type Memo struct {
	files map[string]*memoFile
	pass  uint64
}

type memoFile struct {
	mod   time.Time
	size  int64
	pass  uint64
	value any
	err   error
}

// Cached answers for path from the memo, calling load when the file changed. A
// missing file is its os.Stat error. One memo holds one T per path.
func Cached[T any](m *Memo, path string, load func(string) (T, error)) (T, error) {
	info, err := os.Stat(path)
	if err != nil {
		delete(m.files, path)
		var zero T
		return zero, err
	}
	e := m.files[path]
	if e == nil || !e.mod.Equal(info.ModTime()) || e.size != info.Size() {
		v, err := load(path)
		// A file that could not be read may become readable without changing.
		var io *fs.PathError
		if errors.As(err, &io) {
			return v, err
		}
		if m.files == nil {
			m.files = map[string]*memoFile{}
		}
		e = &memoFile{mod: info.ModTime(), size: info.Size(), value: v, err: err}
		m.files[path] = e
	}
	e.pass = m.pass
	v, _ := e.value.(T)
	return v, e.err
}

// Sweep drops the files nothing asked for since the last sweep: they vanished,
// or what led to them did.
func (m *Memo) Sweep() {
	for path, e := range m.files {
		if e.pass != m.pass {
			delete(m.files, path)
		}
	}
	m.pass++
}

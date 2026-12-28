package factory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCacheKeepsTheLastGoodVersion(t *testing.T) {
	const flow = "workflows/default.yaml"
	repo := project(t, small())
	var c Cache
	get := func(fallback string, problems bool) *Factory {
		t.Helper()
		f, p, got := c.Get(repo)
		if got != fallback || (len(p) > 0) != problems {
			t.Fatalf("fallback %q problems %+v, want %q %v", got, p, fallback, problems)
		}
		return f
	}
	first := get("", false)
	if again := get("", false); again != first {
		t.Fatal("unchanged files were read again")
	}

	// Each write moves the mtime on, however coarse the file system's clock is.
	tick := time.Now()
	write := func(name, body string) {
		t.Helper()
		writeFile(t, repo, name, body)
		tick = tick.Add(time.Second)
		if err := os.Chtimes(filepath.Join(repo, Folder, name), tick, tick); err != nil {
			t.Fatal(err)
		}
	}
	write(flow, "blueprint: [")
	if f := get("last", true); f != first {
		t.Fatal("broken files replaced the last good version")
	}
	write(flow, strings.Replace(small()[flow], "      to: qa\n", "      to: end\n", 1)) // fails Check only
	if f := get("last", true); f != first {
		t.Fatal("a file that fails the check replaced the last good version")
	}
	write(flow, small()[flow])
	mended := get("", false)
	if mended == first {
		t.Fatal("the mended file was not read")
	}

	write("workflows/extra.yaml", "nope: 1\n") // the file list alone changes
	get("last", true)
	if err := os.Remove(filepath.Join(repo, Folder, "workflows/extra.yaml")); err != nil {
		t.Fatal(err)
	}
	get("", false)

	if err := os.RemoveAll(filepath.Join(repo, Folder)); err != nil {
		t.Fatal(err)
	}
	if f := get("", false); f.Dir != "" {
		t.Fatalf("without the folder the default applies, got %s", f.Dir)
	}
	write(flow, "blueprint: [")
	if f := get("builtin", true); f.Dir != "" {
		t.Fatal("the default stood before, so the default stands in")
	}
}

func TestCacheColdStartOnBrokenFiles(t *testing.T) {
	var c Cache
	f, p, fallback := c.Get(project(t, map[string]string{"factory.yaml": "schema: 1\n"}))
	if fallback != "builtin" || len(p) != 1 || p[0].Code != MissingDefault || len(f.Floor().Stages) != 9 {
		t.Fatalf("fallback %q problems %+v", fallback, p)
	}
	if f, p, fallback = c.Get(""); fallback != "" || len(p) != 0 || f.Dir != "" {
		t.Fatalf("no repo: %q %+v %s", fallback, p, f.Dir)
	}
}

//go:build unix

package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func mustDigest(t *testing.T, repo string) string {
	t.Helper()
	d, err := contentDigest(repo)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// writeOld writes a file last modified an hour ago, so git's racy-timestamp
// rule never asks for a second read.
func writeOld(t *testing.T, path, content string) {
	t.Helper()
	mustWrite(t, path, content)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}

func TestContentDigestHashesOnlyChangedFiles(t *testing.T) {
	repo := checkSandbox(t)
	// git runs a clean filter each time it hashes a file, so the log counts them.
	log := filepath.Join(t.TempDir(), "hashed")
	runGit(t, repo, "config", "filter.count.clean", "echo x >> '"+log+"'; cat")
	mustWrite(t, filepath.Join(repo, ".gitattributes"), "*.bin filter=count\n")
	writeOld(t, filepath.Join(repo, "one.bin"), "one")
	writeOld(t, filepath.Join(repo, "two.bin"), "two")
	hashed := func() int {
		raw, _ := os.ReadFile(log)
		return strings.Count(string(raw), "x")
	}
	first := mustDigest(t, repo)
	if hashed() != 2 {
		t.Fatalf("first run hashed %d files, want 2", hashed())
	}
	if again := mustDigest(t, repo); again != first || hashed() != 2 {
		t.Fatalf("an unchanged tree was hashed again (%d) or differs: %s, %s", hashed(), first, again)
	}
	writeOld(t, filepath.Join(repo, "two.bin"), "two!")
	if mustDigest(t, repo) == first || hashed() != 3 {
		t.Fatalf("one changed file must be the only one hashed, got %d", hashed())
	}
}

func TestContentDigestWritesNothingIntoTheRepository(t *testing.T) {
	repo := checkSandbox(t)
	runGit(t, repo, "config", "core.bigFileThreshold", "1k") // the path git takes for large files
	runGit(t, repo, "config", "filter.lfs.clean", "touch .git/lfs-copied; cat")
	runGit(t, repo, "config", "filter.lfs.required", "true")
	mustWrite(t, filepath.Join(repo, ".gitattributes"), "*.lfs filter=lfs\n")
	mustWrite(t, filepath.Join(repo, "small.txt"), "small")
	mustWrite(t, filepath.Join(repo, "big.dat"), strings.Repeat("big", 5000))
	mustWrite(t, filepath.Join(repo, "big.lfs"), strings.Repeat("lfs", 5000))
	files := func() string {
		var out []string
		err := filepath.WalkDir(filepath.Join(repo, ".git"), func(p string, _ os.DirEntry, err error) error {
			out = append(out, p)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(out, "\n")
	}
	before := files()
	if checkTree(repo) == "" {
		t.Fatal("no digest")
	}
	if after := files(); after != before {
		t.Fatalf(".git changed:\n%s\nwas:\n%s", after, before)
	}
}

func TestContentDigestSeesEveryChange(t *testing.T) {
	repo := checkSandbox(t)
	file := func(name string) string { return filepath.Join(repo, name) }
	do := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(t, file(".gitignore"), "ignored*\n")
	mustWrite(t, file(" spaced\nname "), "s")
	mustWrite(t, file("new.txt"), "abc")
	mustMkdirAll(t, file("dir"))
	mustWrite(t, file("dir/x"), "x")
	mustWrite(t, file("ignored"), "1")
	mustWrite(t, file("ignored-forced"), "1")
	runGit(t, repo, "add", "dir/x")
	runGit(t, repo, "add", "-f", "ignored-forced")
	seen := map[string]string{mustDigest(t, repo): "start"}

	for _, step := range []struct {
		name string
		do   func()
	}{
		// Same size and same second as the write before it.
		{"one byte of an untracked file", func() { mustWrite(t, file("new.txt"), "abd") }},
		{"one byte of a tracked file", func() { mustWrite(t, file("a.txt"), "b\n") }},
		{"one byte of a tracked file that is ignored", func() { mustWrite(t, file("ignored-forced"), "2") }},
		{"one byte under an odd name", func() { mustWrite(t, file(" spaced\nname "), "S") }},
		{"executable bit", func() { do(os.Chmod(file("new.txt"), 0o755)) }},
		{"added", func() { mustWrite(t, file("more.txt"), "") }},
		{"renamed", func() { do(os.Rename(file("more.txt"), file("less.txt"))) }},
		{"untracked deleted", func() { do(os.Remove(file("new.txt"))) }},
		{"tracked deleted", func() { do(os.Remove(file("a.txt"))) }},
		{"directory became a symlink", func() {
			do(os.Rename(file("dir"), file("ignored-dir")))
			do(os.Symlink("ignored-dir", file("dir")))
		}},
		{"symlink became a file", func() { do(os.Remove(file("dir"))); mustWrite(t, file("dir"), "x") }},
		{"file became a directory", func() {
			do(os.Remove(file("dir")))
			mustMkdirAll(t, file("dir"))
			mustWrite(t, file("dir/y"), "x")
		}},
		{"untracked file ignored", func() { mustWrite(t, file(".gitignore"), "ignored*\nless.txt\n") }},
	} {
		step.do()
		digest := mustDigest(t, repo)
		if was := seen[digest]; was != "" {
			t.Fatalf("%s: same digest as %q", step.name, was)
		}
		seen[digest] = step.name
	}

	digest := mustDigest(t, repo)
	mustWrite(t, file("ignored"), "2")
	if mustDigest(t, repo) != digest {
		t.Fatal("an ignored file is not content")
	}
	runGit(t, repo, "add", "-A")
	if mustDigest(t, repo) != digest {
		t.Fatal("staging changes no content")
	}
	mustWrite(t, file("less.txt"), "ignored now")
	if mustDigest(t, repo) != digest {
		t.Fatal("a file ignored since the last run is not content")
	}
}

func TestContentDigestConcurrentAndAfterACrash(t *testing.T) {
	repo := checkSandbox(t)
	for _, name := range []string{"1", "2", "3", "4"} {
		mustWrite(t, filepath.Join(repo, name), strings.Repeat(name, 100_000))
	}
	want := mustDigest(t, repo)
	index, _ := filepath.Glob(checkKeyDir(checkIndexPrefix + "*/index"))
	if len(index) != 1 {
		t.Fatalf("index files: %v", index)
	}

	os.Remove(index[0]) // everyone starts cold
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if got, err := contentDigest(repo); err != nil || got != want {
				t.Errorf("concurrent digest %q, %v; want %q", got, err, want)
			}
		})
	}
	wg.Wait()

	mustWrite(t, index[0]+".lock", "left by a killed git")
	if got := mustDigest(t, repo); got != want {
		t.Fatalf("after a killed run: %s, want %s", got, want)
	}
	mustWrite(t, index[0], "not an index")
	if _, err := contentDigest(repo); err == nil {
		t.Fatal("a broken index must not give a digest")
	}
	if got := mustDigest(t, repo); got != want {
		t.Fatalf("after a broken index: %s, want %s", got, want)
	}

	pruneCheckJobs(time.Now())
	if !fileExists(index[0]) {
		t.Fatal("an index in use was pruned")
	}
	pruneCheckJobs(time.Now().Add(checkKeepJobs + time.Minute))
	if fileExists(index[0]) {
		t.Fatal("an unused index must be pruned")
	}
}

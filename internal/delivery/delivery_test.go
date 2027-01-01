package delivery

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func doc(block string) string { return "---\n" + block + "---\n\n# Release\n" }

const whole = `title: Shop
delivery:
  flow: develop
  base: develop
  production: main
  pr: true
  land: auto
  check:
    - scripts/land-check.sh
  release:
    by: ci
    when: weekly
    on: mon
    at: "09:30"
    tag: v
    version: semver
  environments:
    - {id: production, branch: main, url: https://example.com}
`

func yes() *bool { b := true; return &b }
func no() *bool  { b := false; return &b }

func TestParseReadsTheWholeContract(t *testing.T) {
	got, err := Parse(doc(whole))
	if err != nil {
		t.Fatal(err)
	}
	want := &Settings{Flow: "develop", Base: "develop", Production: "main", PR: yes(), Land: "auto", Check: []string{"scripts/land-check.sh"},
		Release:      Release{By: "ci", When: "weekly", On: "mon", At: "09:30", Tag: "v", Version: "semver"},
		Environments: []Environment{{ID: "production", Branch: "main", URL: "https://example.com"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	// Windows line ends, a byte order mark, and a time without quotes.
	crlf := "\ufeff" + strings.ReplaceAll(strings.Replace(doc(whole), `"09:30"`, "09:30", 1), "\n", "\r\n")
	if got, err := Parse(crlf); err != nil || got.Release.At != "09:30" {
		t.Fatalf("crlf: %+v %v", got, err)
	}
}

func TestParseWithoutABlockSaysNothing(t *testing.T) {
	for name, d := range map[string]string{
		"empty": "", "prose": "# Release\n\ndelivery: by hand\n", "other front matter": doc("title: x\n"),
		"a rule first":        "---\n\nRelease steps\n\n---\n\n# More\n",
		"a rule, never again": "---\n\nRelease steps\n",
		"nested elsewhere":    doc("notes:\n  delivery: by hand\n"),
		"not yaml, not ours":  doc("a: [\n"),
	} {
		if s, err := Parse(d); s != nil || err != nil {
			t.Errorf("%s: %+v %v", name, s, err)
		}
	}
}

func TestParseNamesTheFieldAtFault(t *testing.T) {
	for block, want := range map[string]string{
		"delivery:\n  flwo: develop\n":                                                  "delivery.flwo is not a known setting",
		"delivery:\n  release: {whne: daily}\n":                                         "delivery.release.whne is not a known",
		"delivery:\n  environments: [{id: a, branch: main, team: x}]\n":                 "delivery.environments[0].team is not a known",
		"delivery:\n  flow: gitflow\n":                                                  `delivery.flow "gitflow" is not one of develop, trunk, staging, review`,
		"delivery:\n  flow: trunk\n  land: pr\n":                                        `delivery.land "pr" is not one of auto, ask`,
		"delivery:\n  flow:\n":                                                          "delivery.flow is empty",
		"delivery:\n  flow: \"\"\n":                                                     "delivery.flow is empty",
		"delivery:\n":                                                                   "delivery must be a list of keys",
		"delivery: develop\n":                                                           "delivery must be a list of keys",
		"delivery:\n  flow: trunk\n  flow: review\n":                                    "delivery.flow is there twice",
		"delivery: {flow: trunk}\ndelivery: {flow: review}\n":                           "delivery is there twice",
		"delivery:\n  pr: maybe\n":                                                      "delivery.pr must be true or false",
		"delivery:\n  base: true\n":                                                     "delivery.base is true",
		"delivery:\n  base: [main]\n":                                                   "delivery.base must be one value",
		"delivery:\n  base: a..b\n":                                                     `delivery.base "a..b" is not a branch name`,
		"delivery:\n  base: -x\n":                                                       "delivery.base",
		"delivery:\n  production: x.lock\n":                                             "delivery.production",
		"delivery:\n  flow: develop\n  base: main\n":                                    "delivery.base and delivery.production are both",
		"delivery:\n  flow: staging\n  production: develop\n":                           "delivery.base and delivery.production are both",
		"delivery:\n  check: make test\n":                                               "delivery.check must be a list",
		"delivery:\n  check: [a, \" b\"]\n":                                             "delivery.check[1]",
		"delivery:\n  check: [a,a,a,a,a,a,a,a,a,a,a]\n":                                 "delivery.check has 11 commands; at most 10",
		"delivery:\n  release: {when: hourly}\n":                                        "delivery.release.when",
		"delivery:\n  release: {by: me}\n":                                              "delivery.release.by",
		"delivery:\n  release: {version: calver}\n":                                     "delivery.release.version",
		"delivery:\n  release: {on: mon}\n":                                             "delivery.release.on is the day of a weekly release",
		"delivery:\n  release: {when: daily, at: \"09:30\"}\n":                          "delivery.release.at is the time of a weekly release",
		"delivery:\n  release: {when: weekly, at: \"09:30\"}\n":                         "delivery.release.on is missing",
		"delivery:\n  release: {when: weekly, on: mon}\n":                               "delivery.release.at is missing",
		"delivery:\n  release: {when: weekly, on: mon, at: \"9:30\"}\n":                 "delivery.release.at",
		"delivery:\n  release: {when: weekly, on: monday, at: \"09:30\"}\n":             "delivery.release.on",
		"delivery:\n  release: {tag: \"a b\"}\n":                                        "delivery.release.tag",
		"delivery:\n  release: {when: daily, parts: [{id: a, tag: a-v, paths: [a]}]}\n": "delivery.release.when must be manual",
		"delivery:\n  flow: develop\n  release: {when: manual, parts: [{id: a, tag: a-v, paths: [a]}]}\n":               "delivery.release.parts need one branch",
		"delivery:\n  release: {when: manual, parts: [{id: a, tag: a-v, paths: [a]}, {id: a, tag: b-v, paths: [b]}]}\n": "delivery.release.parts[1].id",
		"delivery:\n  release: {when: manual, tag: a-v, parts: [{id: a, tag: a-v, paths: [a]}]}\n":                      "delivery.release.parts[0].tag",
		"delivery:\n  release: {when: manual, parts: [{id: a, tag: a-v}]}\n":                                            "delivery.release.parts[0].paths must name",
		"delivery:\n  release: {when: manual, parts: [{id: a, tag: a-v, paths: [a, ../b]}]}\n":                          "delivery.release.parts[0].paths[1]",
		"delivery:\n  release: {when: manual, parts: [{id: a, tag: a-v, paths: [a], url: x}]}\n":                        "delivery.release.parts[0].url is not a known",
		"delivery:\n  environments: [{branch: main}]\n":                                                                 "delivery.environments[0].id",
		"delivery:\n  environments: [{id: a}]\n":                                                                        "delivery.environments[0].branch",
		"delivery:\n  environments: [{id: a, branch: m}, {id: a, branch: m}]\n":                                         "delivery.environments[1].id",
		"delivery:\n  environments: [{id: a, branch: m, url: \"https://me:pw@x.com\"}]\n":                               "delivery.environments[0].url",
		"delivery:\n  environments: [{id: a, branch: m, url: \"javascript:alert(1)\"}]\n":                               "delivery.environments[0].url",
		"delivery:\n  flow: [\n": "delivery: the front matter is not YAML",
	} {
		s, err := Parse(doc(block))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %+v, %v; want %q", block, s, err, want)
		}
	}
	if _, err := Parse("---\ndelivery:\n  flow: trunk\n\n# Release\n"); err == nil || !strings.Contains(err.Error(), "no closing ---") {
		t.Errorf("unclosed: %v", err)
	}
}

// The defaults of 2agent internal/core/config/code_flow.go.
func TestDefaultsAreTheFactorys(t *testing.T) {
	dev, live := Environment{ID: "dev", Branch: "develop"}, Environment{ID: "production", Branch: "main"}
	release := Release{By: "ci", When: "daily", Tag: "v", Version: "semver"}
	for name, c := range map[string]struct{ in, want Settings }{
		"develop": {Settings{Flow: "develop"}, Settings{Flow: "develop", Base: "develop", Production: "main", PR: yes(), Land: "auto", Environments: []Environment{dev, live}}},
		"trunk":   {Settings{Flow: "trunk"}, Settings{Flow: "trunk", Base: "main", Production: "main", PR: yes(), Land: "auto", Environments: []Environment{live}}},
		"staging": {Settings{Flow: "staging"}, Settings{Flow: "staging", Base: "develop", Production: "main", PR: yes(), Land: "auto", Environments: []Environment{dev, {ID: "staging", Branch: "staging"}, live}}},
		"review":  {Settings{Flow: "review"}, Settings{Flow: "review", Base: "main", Production: "main", PR: yes(), Land: "ask", Environments: []Environment{live}}},
		"trunk on its live branch": {Settings{Flow: "trunk", Production: "master"},
			Settings{Flow: "trunk", Base: "master", Production: "master", PR: yes(), Land: "auto", Environments: []Environment{{ID: "production", Branch: "master"}}}},
		"review that merges, without pull requests": {Settings{Flow: "review", Land: "auto", PR: no()},
			Settings{Flow: "review", Base: "main", Production: "main", PR: no(), Land: "auto", Environments: []Environment{live}}},
		// Neither flow nor pr: branches are found as before there was a block.
		"only a check":      {Settings{Check: []string{"make"}}, Settings{Check: []string{"make"}, Base: "trunk1", Production: "trunk1", PR: no(), Land: "auto"}},
		"only pull request": {Settings{PR: yes()}, Settings{Base: "trunk1", Production: "trunk1", PR: yes(), Land: "auto"}},
	} {
		c.want.Release = release
		if got := c.in.WithDefaults("trunk1"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, c.want)
		}
		if err := c.in.WithDefaults("trunk1").Validate(); err != nil {
			t.Errorf("%s: its defaults do not stand: %v", name, err)
		}
	}
}

func TestPartsAreWrittenAsTheyAreRead(t *testing.T) {
	s := Settings{Flow: "trunk", Release: Release{When: "manual", Tag: "shop-", Parts: []Part{{ID: "api", Tag: "api-v", Paths: []string{"api", "lib/1.0"}}, {ID: "phone", Tag: "phone-v", Paths: []string{"ios", "android"}}}}}
	out, err := Write("# Release\n", s)
	if err != nil {
		t.Fatal(err)
	}
	if back, err := Parse(out); err != nil || !reflect.DeepEqual(*back, s) {
		t.Errorf("read back %+v %v from\n%s", back, err, out)
	}
}

func TestWriteKeepsEverythingElse(t *testing.T) {
	s := Settings{Flow: "trunk", Base: "main", PR: no(), Check: []string{"go vet ./...", `echo "a: b" # c`},
		Release: Release{When: "weekly", On: "mon", At: "09:30", Tag: "1.0"}, Environments: []Environment{{ID: "a", Branch: "1.0", URL: "https://x.com/?a=b"}}}
	for name, in := range map[string]struct{ doc, keep string }{
		"nothing":          {"", ""},
		"prose":            {"# Release\n\n---\n\nSteps\n", "\n# Release\n\n---\n\nSteps\n"},
		"other keys":       {"---\ntitle: x # t\ndelivery:\n  flow: review\n\n  # why\n  land: ask\n\n# about b\nb: [1]\n---\nSteps\n", "title: x # t\n\n# about b\nb: [1]\n---\nSteps\n"},
		"one line, last":   {"---\ntitle: x\ndelivery: {flow: review}\n---\nSteps\n", "title: x\n---\nSteps\n"},
		"no block in ours": {"---\ntitle: x\n---\nSteps\n", "title: x\n---\nSteps\n"},
	} {
		out, err := Write(in.doc, s)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.HasSuffix(out, in.keep) {
			t.Errorf("%s: lost something:\n%s", name, out)
		}
		back, err := Parse(out)
		if err != nil || !reflect.DeepEqual(*back, s) {
			t.Errorf("%s: read back %+v %v", name, back, err)
		}
		if again, err := Write(out, s); err != nil || again != out {
			t.Errorf("%s: writing twice changed it: %v\n%s", name, err, again)
		}
	}
	if _, err := Write("", Settings{Flow: "nope"}); err == nil {
		t.Error("wrote a block that is not valid")
	}
	if _, err := Write("---\ndelivery: {\n  flow: review\n}\n---\n", s); err == nil {
		t.Error("edited a layout it cannot edit")
	}
}

// ─── which commit counts ─────────────────────────────────────────────────────

type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) repo {
	t.Helper()
	r := repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.email", "t@example.com")
	r.git("config", "user.name", "T")
	return r.commit("")
}

func (r repo) git(args ...string) string {
	r.t.Helper()
	c := exec.Command("git", args...)
	c.Dir = r.dir
	out, err := c.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit puts block (none when "") on the branch that is checked out.
func (r repo) commit(block string) repo {
	r.t.Helper()
	body := "# Release\n"
	if block != "" {
		body = doc("delivery: " + block + "\n")
	}
	if err := os.WriteFile(filepath.Join(r.dir, File), []byte(body), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", ".")
	r.git("commit", "-q", "--allow-empty", "-m", "x")
	return r
}

// origin makes the local branches' tips the ones of origin, main its default.
func (r repo) origin(branches ...string) repo {
	for _, b := range branches {
		r.git("update-ref", "refs/remotes/origin/"+b, b)
	}
	r.git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	return r
}

func (r repo) want(override, flow, ref string) {
	r.t.Helper()
	f := Read(r.dir, override)
	if f.Err != nil {
		r.t.Fatal(f.Err)
	}
	got := "none"
	if f.Settings != nil {
		got = f.Settings.Flow
	}
	if got != flow || f.Ref != ref {
		r.t.Fatalf("read %s from %q, want %s from %q", got, f.Ref, flow, ref)
	}
}

func TestReadFollowsTheBaseBranch(t *testing.T) {
	t.Run("no block", func(t *testing.T) {
		newRepo(t).want("", "none", "")
		newRepo(t).origin("main").want("", "none", "")
		if f := Read(t.TempDir(), ""); f.Settings != nil || f.Err != nil {
			t.Fatal("found settings outside a repository")
		}
	})
	t.Run("an edit on a branch, or not committed, does not count", func(t *testing.T) {
		r := newRepo(t).commit("{flow: trunk, land: ask}").origin("main")
		r.git("switch", "-qc", "feat/x")
		r.commit("{flow: trunk, land: auto, pr: false}")
		if err := os.WriteFile(filepath.Join(r.dir, File), []byte(doc("delivery: {flow: nope}\n")), 0o644); err != nil {
			t.Fatal(err)
		}
		r.want("", "trunk", "refs/remotes/origin/main")
		if f := Read(r.dir, ""); f.Settings.Land != "ask" {
			t.Fatalf("the branch's own edit is used: %+v", f.Settings)
		}
	})
	t.Run("the default branch points to base, and base decides", func(t *testing.T) {
		r := newRepo(t).commit("{flow: develop}")
		r.git("switch", "-qc", "develop")
		r.commit("{flow: staging}").origin("main", "develop")
		r.want("", "staging", "refs/remotes/origin/develop")
	})
	t.Run("base without the file yet, or not there yet", func(t *testing.T) {
		r := newRepo(t)
		r.git("branch", "develop")
		r.commit("{flow: develop}")
		r.want("", "develop", "refs/heads/main")
		r.git("branch", "-D", "develop")
		r.want("", "develop", "refs/heads/main")
	})
	t.Run("a base of any name", func(t *testing.T) {
		r := newRepo(t).commit("{flow: develop, base: next}")
		r.git("switch", "-qc", "next")
		r.commit("{flow: staging, base: next}").origin("main", "next")
		r.want("", "staging", "refs/remotes/origin/next")
	})
	t.Run("a block on develop that the default branch has not got", func(t *testing.T) {
		r := newRepo(t)
		r.git("switch", "-qc", "develop")
		r.commit("{flow: develop}").origin("main", "develop")
		r.want("", "develop", "refs/remotes/origin/develop")
	})
	t.Run("base that moves the base is followed once", func(t *testing.T) {
		r := newRepo(t).commit("{flow: develop}")
		r.git("switch", "-qc", "develop")
		r.commit("{flow: trunk, base: main}").origin("main", "develop")
		r.want("", "trunk", "refs/remotes/origin/develop")
	})
	t.Run("origin wins over a local branch", func(t *testing.T) {
		r := newRepo(t).commit("{flow: review}").origin("main").commit("{flow: trunk}")
		r.want("", "review", "refs/remotes/origin/main")
	})
	t.Run("a remote without HEAD, and master", func(t *testing.T) {
		r := newRepo(t).commit("{flow: trunk, base: master}")
		r.git("branch", "-m", "master")
		r.want("", "trunk", "refs/heads/master")
		r.git("update-ref", "refs/remotes/origin/master", "master")
		r.want("", "trunk", "refs/remotes/origin/master")
	})
	t.Run("a person's branch is read first", func(t *testing.T) {
		r := newRepo(t).commit("{flow: trunk}")
		r.git("switch", "-qc", "release-9")
		r.commit("{flow: review}")
		r.git("switch", "-q", "main")
		r.want("release-9", "review", "refs/heads/release-9")
		r.want("no-such", "trunk", "refs/heads/main")
	})
	t.Run("an invalid block is an error, not a default", func(t *testing.T) {
		r := newRepo(t).commit("{flow: develop}")
		r.git("switch", "-qc", "develop")
		r.commit("{flow: develop, lnad: ask}").origin("main", "develop")
		f := Read(r.dir, "")
		if f.Settings != nil || f.Err == nil || !strings.Contains(f.Err.Error(), "RELEASE.md of origin/develop: delivery.lnad is not a known setting") {
			t.Fatalf("%+v %v", f.Settings, f.Err)
		}
	})
	t.Run("from a folder inside, and from a worktree", func(t *testing.T) {
		r := newRepo(t).commit("{flow: trunk}")
		sub := filepath.Join(r.dir, "a", "b")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		repo{t, sub}.want("", "trunk", "refs/heads/main")
		wt := filepath.Join(t.TempDir(), "wt")
		r.git("worktree", "add", "-q", "-b", "feat/y", wt)
		repo{t, wt}.want("", "trunk", "refs/heads/main")
	})
}

// Soot reads the same file (2agent internal/core/config/delivery_file.go): what one
// takes and the other refuses would leave two sets of rules in one repository.
func TestParseAgreesWithSoot(t *testing.T) {
	for name, c := range map[string]struct {
		block string
		err   string
	}{
		"nothing in it":         {"delivery: {}", "says nothing"},
		"a forgotten value":     {"delivery:\n  flow:", "delivery.flow is empty"},
		"yes as YAML has it":    {"delivery:\n  flow: trunk\n  pr: yes", ""},
		"a yes in quotes":       {"delivery:\n  flow: trunk\n  pr: \"true\"", "must be true or false"},
		"no environment at all": {"delivery:\n  flow: trunk\n  environments: []", ""},
	} {
		s, err := Parse("---\n" + c.block + "\n---\n")
		if c.err == "" && (err != nil || s == nil) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: %+v %v, want %q", name, s, err, c.err)
		}
	}
}

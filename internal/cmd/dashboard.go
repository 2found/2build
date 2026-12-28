package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/2found/2build/internal/git"
	"github.com/2found/2build/internal/identity"
	"github.com/2found/2build/internal/webui"
	"github.com/spf13/cobra"
)

func newDashboardCmd() *cobra.Command {
	return &cobra.Command{
		Use:                "dashboard",
		Short:              "serve the babysit dashboard on localhost and open it",
		DisableFlagParsing: true,
		RunE: func(_ *cobra.Command, args []string) error {
			return runDashboard(args)
		},
	}
}

const dashUsage = `bbs-dashboard — serve the babysit dashboard on localhost.

Usage:
  bbs-dashboard                  Serve the dashboard + JSON API on localhost and open it.
  bbs-dashboard --no-open        Serve without opening a browser.
  bbs-dashboard --port <n>       Serve on this port (default 0 = pick a free one).
  bbs-dashboard build            Run ` + "`npm install && npm run build`" + ` in web/.
  bbs-dashboard --help           Print usage.

Env overrides:
  BABYSIT_STATE_DIR              Default: ~/.babysit
  BABYSIT_DASHBOARD_REPO         Default: dirname of this script's repo root
  BBS_DASHBOARD_NO_RECONCILE     Set to leave ticket statuses alone.
`

func dashErr(msg string) { fmt.Fprintf(os.Stderr, retarget("bbs-dashboard: %s\n"), msg) }

func runDashboard(args []string) error {
	subcmd, open, port := "", true, 0
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--help" || a == "-h":
			fmt.Print(retarget(dashUsage))
			return nil
		case a == "--no-open":
			open = false
		case a == "--port":
			if i+1 >= len(args) {
				dashErr("--port requires a number")
				os.Exit(1)
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n < 0 || n > 65535 {
				dashErr("invalid port: " + args[i+1])
				os.Exit(1)
			}
			port = n
			i++
		case a == "build":
			subcmd = "build"
		case strings.HasPrefix(a, "-"):
			dashErr("unknown flag: " + a)
			os.Exit(1)
		default:
			dashErr("unknown argument: " + a)
			os.Exit(1)
		}
	}

	exe, _ := os.Executable()
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	repoRoot := os.Getenv("BABYSIT_DASHBOARD_REPO")
	if repoRoot == "" {
		// bbs sits at the checkout root (bin/ on older checkouts): web/ is the
		// marker, so probe the binary's own dir before its parent.
		repoRoot = filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(repoRoot, "web")); err != nil {
			repoRoot = filepath.Dir(repoRoot)
		}
	}
	stateDir := os.Getenv("BABYSIT_STATE_DIR")
	if stateDir == "" {
		home, _ := os.UserHomeDir()
		stateDir = filepath.Join(home, ".babysit")
	}
	webDir := filepath.Join(repoRoot, "web")

	if subcmd == "build" {
		if _, err := os.Stat(webDir); err != nil {
			dashErr("web/ not found at " + webDir)
			os.Exit(2)
		}
		if _, err := exec.LookPath("npm"); err != nil {
			dashErr("npm not found; install Node.js and retry")
			os.Exit(2)
		}
		if err := runIn(webDir, "npm", "install", "--silent"); err != nil {
			return errSilent
		}
		if err := runIn(webDir, "npm", "run", "build"); err != nil {
			return errSilent
		}
		return nil
	}

	// The version the nav shows is the running binary's. repoRoot's VERSION is
	// the fallback for a BABYSIT_DASHBOARD_REPO override.
	version := resolveVersion()
	if version == "unknown" {
		if b, err := os.ReadFile(filepath.Join(repoRoot, "VERSION")); err == nil {
			version = strings.TrimSpace(string(b))
		}
	}

	distFS, distDir := resolveDist(filepath.Join(webDir, "dist"))

	// Resolved once, from the launch cwd: the server keeps serving after the
	// human has moved on. "unknown" is identity.Resolve's sentinel for a failed
	// derivation, never the human's project.
	currentSlug := identity.Resolve().Slug
	if currentSlug == "unknown" {
		currentSlug = ""
	}
	// The repo's primary worktree, not the cwd: a dashboard launched from a
	// ticket worktree would otherwise bind teams to a throwaway checkout.
	currentDir, _ := git.PrimaryWorktreeIn("")

	return serveDashboard(&dashServer{
		stateDir:    stateDir,
		distFS:      distFS,
		distDir:     distDir,
		version:     version,
		currentSlug: currentSlug,
		currentDir:  currentDir,
		reconcile:   os.Getenv("BBS_DASHBOARD_NO_RECONCILE") == "",
	}, port, open)
}

// resolveDist picks the SPA this run serves, and where it lives on disk.
// web/dist wins when a checkout has built it, so `bbs-dashboard build` shows
// without recompiling Go; the copy embedded in the binary is what makes a
// brew-only install work. A nil FS means neither exists.
func resolveDist(distDir string) (fs.FS, string) {
	if _, err := os.Stat(filepath.Join(distDir, "index.html")); err == nil {
		return os.DirFS(distDir), distDir
	}
	if embedded, ok := webui.FS(); ok {
		return embedded, ""
	}
	return nil, distDir
}

func runIn(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func openBrowser(target string) {
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "windows":
		// rundll32 avoids cmd's `start` quoting pitfalls.
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case lookPathOK("open"):
		cmd = exec.Command("open", target)
	case lookPathOK("xdg-open"):
		cmd = exec.Command("xdg-open", target)
	default:
		fmt.Printf("no `open`, `xdg-open`, or rundll32; visit: %s\n", target)
		return
	}
	if err := cmd.Run(); err != nil {
		dashErr("open failed; visit " + target)
	}
}

func lookPathOK(name string) bool { _, err := exec.LookPath(name); return err == nil }

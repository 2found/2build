#!/usr/bin/env python3
"""Name the next step of a two-branch release from what the remote shows.

Read-only: it fetches objects and lists pull requests; it never pushes, merges
or tags. Progress comes from the remote. The release record is read only for
its `Verified: <sha>` and `Staged: <sha>` lines (the last of each counts), so a
lost record repeats a check and never a release.

Prints one JSON object. Exit 0: do `step`. Exit 1: `step` is `stop`, a person
decides. Exit 2: the state could not be read; nothing is known.
"""
import argparse
import json
import re
import subprocess
import sys


class Unreadable(Exception):
    pass


def run(*cmd):
    try:
        p = subprocess.run(cmd, capture_output=True, text=True)
    except OSError as e:
        raise Unreadable(f"{cmd[0]}: {e}")
    if p.returncode:
        raise Unreadable(f"{' '.join(cmd[:3])}: {p.stderr.strip() or p.returncode}")
    return p.stdout.strip()


def git(*args):
    return run("git", *args)


def try_git(*args):
    try:
        return git(*args)
    except Unreadable:
        return ""


def ancestor(a, b):
    code = subprocess.run(["git", "merge-base", "--is-ancestor", a, b], capture_output=True).returncode
    if code > 1:
        raise Unreadable(f"cannot compare {a} with {b}")
    return code == 0


def count(*revs):
    return int(git("rev-list", "--count", *revs))


def tree(sha):
    return try_git("rev-parse", "--verify", "--quiet", f"{sha}^{{tree}}") if sha else ""


def trailers(revs, version):
    """(kind, source) of the version commits of this release, newest first."""
    out = git("log", "--format=%(trailers:key=Release-Version,valueonly,separator=%x2C)%x1f"
              "%(trailers:key=Release-Kind,valueonly,separator=%x2C)%x1f"
              "%(trailers:key=Release-Source,valueonly,separator=%x2C)", *revs)
    rows = [line.split("\x1f") for line in out.splitlines()]
    return [(k.strip(), s.strip()) for v, k, s in rows if v.strip() == version]


def record_shas(path):
    try:
        with open(path, encoding="utf-8") as f:
            text = f.read()
    except FileNotFoundError:
        text = ""
    except OSError as e:
        raise Unreadable(str(e))
    last = {}
    for name, value in re.findall(r"^[ \t]*(?:- )?(Verified|Staged):[ \t]*(\S+)", text, re.M):
        last[name] = value if re.fullmatch(r"[0-9a-f]{40}", value) else ""
    return last.get("Verified", ""), last.get("Staged", "")


def states_version(head, path, version):
    body = try_git("show", f"{head}:{path}")
    return re.search(rf"(?<![\w.]){re.escape(version)}(?![\w.+-])", body) is not None


def remote_refs(a, branch):
    refs = {}
    for line in git("ls-remote", a.remote).splitlines():
        sha, name = line.split("\t")
        refs[name] = sha
    wanted = [f"refs/heads/{b}" for b in (a.work, a.production, a.staging) if b]
    missing = [r for r in wanted if r not in refs]
    if missing:
        raise Unreadable(f"{a.remote} has no {', '.join(missing)}")
    wanted += [r for r in (f"refs/heads/{branch}", f"refs/tags/{a.tag}") if r in refs]
    git("fetch", "--quiet", "--no-tags", a.remote, *wanted)
    return refs


def pull_request(a, branch):
    prs = json.loads(run("gh", "pr", "list", "--repo", a.repo, "--head", branch, "--base", a.production,
                         "--state", "all", "--limit", "100", "--json",
                         "number,state,url,mergeCommit,isCrossRepository"))
    prs = [p for p in prs if not p["isCrossRepository"]]
    for state in ("MERGED", "OPEN", "CLOSED"):  # merged wins: never merge twice
        found = [p for p in prs if p["state"] == state]
        if found:
            return max(found, key=lambda p: p["number"])
    return None


def decide(a):
    if a.work == a.production:
        raise Unreadable("work and production are the same branch; this is a one-branch release")
    if git("rev-parse", "--is-shallow-repository") == "true":
        raise Unreadable("shallow clone; run git fetch --unshallow first")
    branch = f"release/{a.version}"
    refs = remote_refs(a, branch)
    if a.source:
        a.source = git("rev-parse", "--verify", f"{a.source}^{{commit}}")
    work, prod = refs[f"refs/heads/{a.work}"], refs[f"refs/heads/{a.production}"]
    head = refs.get(f"refs/heads/{branch}", "")
    tag = refs.get(f"refs/tags/{a.tag}^{{}}") or refs.get(f"refs/tags/{a.tag}", "")
    pr = pull_request(a, branch)
    verified, staged = record_shas(a.record)
    out = {"branch": branch, "head": head, "tag": tag, "pr": pr and pr["number"], "url": pr and pr["url"]}

    def step(name, why, **more):
        return {"step": name, "why": why, **out, **more}

    # On production already: only finish it.
    merge = pr["mergeCommit"]["oid"] if pr and pr["state"] == "MERGED" else ""
    out["merge"] = merge
    if merge and not ancestor(merge, prod):
        return step("stop", f"merge {merge} is no longer on {a.production}")
    if tag and tag != merge:
        return step("stop", f"tag {a.tag} is at {tag}, not at this release's merge; never move it")
    if merge:
        marks = trailers([merge, f"^{merge}^1"], a.version)
        out["kind"] = marks[0][0] if marks else ""
        if tag:
            if ancestor(prod, work):
                return step("verify_published", f"tagged, and {a.production} is back on {a.work}")
            return step("bring_back", f"tagged; {a.work} lacks {a.production}")
        local = try_git("rev-parse", "--verify", "--quiet", f"refs/tags/{a.tag}^{{commit}}")
        if local and local != merge:
            return step("stop", f"local tag {a.tag} is at {local}, not at the merge")
        if tree(verified) != tree(merge):
            return step("verify_merge", "the merged content is not the content that passed")
        return step("tag", "merged and verified, not tagged")

    if pr and pr["state"] == "CLOSED":
        return step("stop", "someone closed the pull request")
    if not head:
        if a.kind == "hotfix":
            return step("cut", f"no {branch} yet", kind="hotfix", at=prod)
        if not a.source:
            return step("stop", f"no {branch} and no frozen commit given")
        if not ancestor(a.source, work):
            return step("stop", f"frozen commit {a.source} is not on {a.work}")
        if ancestor(a.source, prod):
            return step("stop", f"frozen commit {a.source} is already on {a.production}")
        return step("cut", f"no {branch} yet", kind="standard", at=a.source)

    # Which kind: a hotfix skips staging, so any disagreement stops.
    marks = trailers([head, f"^{prod}"], a.version)
    carries_work = count(head, f"^{prod}") > count(head, f"^{prod}", f"^{work}")
    shape = "standard" if carries_work else "hotfix"
    if len(set(marks)) > 1:
        return step("stop", "version commits name different kinds or sources")
    kind, source = marks[0] if marks else (shape, "")
    if kind not in ("standard", "hotfix"):
        return step("stop", f"Release-Kind is '{kind}'")
    if kind != shape or (a.kind and a.kind != kind):
        return step("stop", f"kind disagrees: commit says {marks[0][0] if marks else 'nothing'}, "
                    f"the branch looks {shape}, the caller said {a.kind or 'nothing'}")
    out["kind"] = kind
    if marks:
        full = try_git("rev-parse", "--verify", "--quiet", f"{source}^{{commit}}")
        if not full or not ancestor(full, head) or not ancestor(full, prod if kind == "hotfix" else work):
            return step("stop", f"Release-Source '{source}' does not fit a {kind} release")
        source = full
    if kind == "standard" and a.source:
        if (source and source != a.source) or not ancestor(a.source, head):
            return step("stop", f"{branch} was not cut at the frozen commit {a.source}")

    if not ancestor(prod, head):
        return step("merge_production", f"{branch} lacks {a.production}")
    if not marks:
        return step("write_version", "no version commit")
    stale = [p for p in a.version_file if not states_version(head, p, a.version)]
    if stale:
        return step("write_version", f"{', '.join(stale)} does not say {a.version}")
    if verified != head:
        return step("verify", "this head has not passed its checks")
    if a.staging and kind == "standard":
        if tree(refs[f"refs/heads/{a.staging}"]) != tree(head):
            return step("stage", f"{a.staging} does not hold this content")
        if staged != head:
            return step("stage", f"this head has not passed on {a.staging}")
    if not pr:
        return step("open_pr", "every gate passed at this head")
    return step("merge_pr", "every gate passed at this head")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--version", required=True)
    p.add_argument("--tag", required=True)
    p.add_argument("--work", required=True)
    p.add_argument("--production", required=True)
    p.add_argument("--staging", default="")
    p.add_argument("--source", default="", help="frozen commit of a standard release")
    p.add_argument("--kind", choices=["standard", "hotfix"], default="", help="what the caller said, if anything")
    p.add_argument("--version-file", action="append", default=[])
    p.add_argument("--record", required=True)
    p.add_argument("--remote", default="origin")
    p.add_argument("--repo", required=True, help="GitHub owner/name")
    a = p.parse_args()
    try:
        result = decide(a)
    except (Unreadable, ValueError) as e:
        print(f"next_step: {e}", file=sys.stderr)
        return 2
    print(json.dumps(result, indent=1))
    return 1 if result["step"] == "stop" else 0


if __name__ == "__main__":
    sys.exit(main())

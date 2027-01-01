# Delivery settings

How a repository's code travels is written once, in the YAML front matter of
the `RELEASE.md` at its root, under the key `delivery`. Soot's factory and
every agent with 2factory read the same block, and it travels with git. The
prose below it stays the [release profile](../skills/release/references/project-profile.md):
facts a program needs are above, steps are below.

```yaml
---
delivery:
  flow: develop            # develop | trunk | staging | review
  base: develop            # where work starts and lands
  production: main         # the live branch
  pr: true                 # finished work goes through a pull request
  land: auto               # auto: merges once its checks pass | ask: a person merges
  check:                   # at most 10 commands that must pass before work lands
    - scripts/land-check.sh
  release:
    by: ci                 # ci | local
    when: weekly           # each | daily | weekly | manual
    on: mon                # weekly only: mon tue wed thu fri sat sun
    at: "09:30"            # weekly only
    tag: v                 # what a version tag starts with
    version: semver        # semver | date
  environments:            # at most 8
    - {id: production, branch: main, url: https://example.com}
---
```

Every key is optional. A flow is a name for defaults; a key that is set wins:

| `flow` | `base` | `production` | `pr` | `land` | `environments` |
|---|---|---|---|---|---|
| `develop` | `develop` | `main` | true | auto | dev, production |
| `trunk` | `production`, else `main` | `base` | true | auto | production |
| `staging` | `develop` | `main` | true | auto | dev, staging, production |
| `review` | `production`, else `main` | `base` | true | ask | production |
| none | as without a block | `base` | false | auto | none |

`release` defaults to `by: ci`, `when: daily`, `tag: v`, `version: semver`.

- **Parts** of a repository that go out apart, at most 12, stand under
  `release.parts`: `- {id: api, tag: api-v, paths: [api]}`. They need
  `when: manual` and a flow with one branch. Tag a part `<tag><version>` once
  people can have it: a phone app when the store or the download serves it, not
  when it is uploaded.
  The factory calls work live, and tells whoever asked, when every part it
  changes has such a tag with it. `release.tag` stays for a release of the whole.
- An unknown key, an empty block, an empty value or a value that is not allowed is an **error
  that names the field**. It is never skipped and never replaced by a default:
  what would move work stops until it is fixed.
- No front matter, or none with `delivery`: the repository works as it did
  before ([git flow](git-flow.md)).
- `develop` and `staging` need a base that is not the production branch.
- Facts of one machine (paths, tokens, sandbox rights, teams) never go here.
- **It never gives permission to release.** `release.when` says when one is
  proposed; production needs the owner's yes every time. `land: auto` merges
  into `base`, never into `production` when that is another branch.
- A pull request needs an `origin` on github.com. Anywhere else the work lands
  on the local base branch.

## Which version of the file counts

The one **committed on the base branch**, so a change under review cannot drop
its own checks. (A script that `check` names does run as the branch has it: a
diff that edits one deserves a look.) An edit in the working tree or on another
branch counts once it has landed. The file also names the base branch, so it is found in two
steps:

1. Read the **default branch**: the one `origin/HEAD` names, else `main`, else
   `master`. Without a block there, read **`develop`**: a new block waits there
   for the release that takes it to the default branch.
2. The block found names a base branch. When that branch has a block too, that
   one counts, whole, **its own `base` included**, and is followed no further.
   Otherwise the first one counts.

"Read a branch" is the root `RELEASE.md` of `refs/remotes/origin/<branch>` as
last fetched; of `refs/heads/<branch>` only when origin has no such branch. The
remote is always `origin`. An invalid block at either step is the error above.
Reading never fetches; a command that moves work (`bbs delivery land`, `bbs team
integrate` and `land`, `bbs ticket ensure --mode=worktree`) fetches base first
where work goes through pull requests.

**Base branch**, first that answers: `BBS_BASE_BRANCH` → the block →
`bbs config get base_branch` → `origin/HEAD` → `main`. A person's variable is for
one run and wins; it is also the first branch step 1 reads, and when it names
the production branch of a two-branch flow, `land` becomes `ask`. `bbs config`
speaks for every repository of one machine, so it stands below what a
repository says itself; it never decides where the block is looked for.

## Commands

- `bbs delivery show [--json]`: the settings in force, defaults filled in, with
  the branch and commit they came from.
- `bbs delivery check`: validate the block in the working tree.
- `bbs delivery init`: write it from flags or from what the repository shows.
  The prose stays as it is.
- `bbs delivery land`: land the branch checked out
  ([through a pull request](git-flow.md#through-a-pull-request)).

A session start prints what applies here in a few lines, for agents that open no
skill.

# Project starters

Skip the setup. A starter gives you a project that already runs, already has tests, and already tells your agent how the code is organised.

Building from an idea? You do not need this page: `/bbs:autopilot "<idea>"` picks the starters and runs them for you when it is time to build ([commands](skills.md)).

## Create a project

```bash
bbs bootstrap my-web --template nextjs-pnpm    # a website or web app
bbs bootstrap my-api --template hono-bun       # an API
```

The project appears only after its own checks have passed, so what you open works. Nothing is committed, pushed or put online.

| Template | What you get | You need |
|----------|--------------|----------|
| `nextjs-pnpm` | A Next.js web app with design tokens, a sitemap and search-engine basics, and tests | `bbs` 1.118.0+, Node.js 22+, pnpm 10+ |
| `hono-bun` | A Bun and Hono API in TypeScript, with health checks, clear errors and tests | `bbs` 1.95.0+ for the first release, 1.118.0+ for the current one, Bun 1.3.14+ |

Both come with an `AGENTS.md` and an architecture guide your agent follows, and a test setup for `/bbs:qa`. The templates live in [2build-starters](https://github.com/2found/2build-starters).

## Keep it up to date

```bash
bbs starter check --dir my-api
```

This tells you whether a newer starter has something for your project. It never changes your files. To take an update, ask your agent to read the upgrade guide it names and apply what fits.

## How bootstrap works

Pin a release with `--version 0.4.0`, or use a local copy of the templates with `--source /path/to/2build-starters`. Published releases are the default.

The parent directory must already exist, the target must not exist, and its name
must be lowercase kebab-case.
Bootstrap resolves a published stable `vX.Y.Z` release to a Git commit, validates
the catalog's CLI requirement, composes common/template files in a temporary
directory, runs the template's verification commands, and publishes the project
only when they pass. Commands execute directly, not through shell interpolation.
It never initializes Git, commits, pushes, or deploys.

A template may declare `scaffold` commands (catalog argv arrays; `__PROJECT_NAME__`
is substituted). They run first, in an empty stage directory named after the
project, so an upstream generator (e.g. `create-next-app@latest`) owns framework
files at bootstrap time instead of a vendored copy; the lockfile it writes records
the versions actually resolved. `common/` and the template then overlay that output: a starter file
replaces a scaffolded file, while a `common/`/template collision still fails. Any
`.git` the scaffolder creates is removed. Scaffolding needs the template's package
manager and registry access and runs even with `--no-verify`; a failed scaffold
leaves no project behind.

`--json` prints the generated directory, dev argv, provenance and `verified` status;
verification logs go to stderr. `--no-verify` writes files without installing or
checking and reports `verified: false`. Local `--source` uses a content digest
instead of misreporting a Git release revision; `--version` must match its catalog.

## Update contract

`.babysit/starter.lock.yaml` is committed with the generated project. It records
schema version, source, release, template ID/revision and source revision. It is
separate from machine-local workspace `harness_version` and the CLI/plugin version.

`bbs starter check` searches the selected directory and its parents for that lock.
It reads the latest published stable release, pins its catalog to a commit and
reports `update_available` only when the catalog version and selected template
revision are newer. JSON statuses: `up_to_date`, `update_available`, `ahead`,
`template_missing`, `unknown`. `latest` is the catalog release; an unrelated
template release can therefore differ while status remains `up_to_date`.

Responses include current/latest versions, template, applicable summary, pinned
upgrade guide, minimum CLI version, checked time, cache/stale flags and warning.
Malformed project locks/catalogs return an error; offline release checks are
advisory and return cached data with a warning or `unknown` without cached evidence.

The machine-state `starter/catalog-cache.json` caches release data for 24 hours;
failed requests are throttled for 15 minutes. `--force` retries immediately.
`--source /path/to/catalog` compares a local catalog without reading/writing that
cache. Neither mode modifies project files.

Standard `bbs skill enter --name ...` runs the check on stderr when a starter lock
exists. Ordinary repos incur no starter network work. `update_check: false` in user
config suppresses automatic checks. JSON-only `skill enter --json` stays a telemetry
API; its caller runs `bbs starter check --json` when it owns workflow bootstrap.

The agent reads the upgrade guide, preserves application edits, applies the relevant
changes, verifies, then updates the lock to the release actually applied. There is
no automatic file sync. `bbs update` upgrades CLI/plugins separately and does not
advance starter provenance or application dependencies.

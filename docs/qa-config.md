# Let the agent test your app

One small file tells the agent how to open your app, how to sign in and what to try. With it, Autopilot tests the real thing in a browser before it says a task is done, and never has to ask you how.

`/bbs:setup-project` writes this file for you. Read on to check or change it.

## Minimal `.babysit/qa.yaml`

```yaml
version: 1
url: http://localhost:5173
start: npm run dev
check: npm test
flows: login validation, empty state, error state, mobile layout
credentials:            # optional — omit if the app needs no login
  username_env: QA_USER
  password_env: QA_PASS
```

Only `url` is required. The rest makes the test worth running:

| Field | Purpose |
|-------|---------|
| `url` | Local target QA must boot or probe before PASS. |
| `start` | Command a future agent should use to run the app locally. |
| `check` | Narrow useful check before or after browser QA. |
| `flows` | Critical cases, including at least one non-happy-path case. |
| `credentials` | Standard login env-var **names** — `QA_USER` / `QA_PASS` — whose values live in `.babysit/.env`. Never the secrets. |

A test passes only if the app was really running and at least one thing that can go wrong was tried, such as a wrong password or an empty list. If the app could not be started, the result names the reason.

## Passwords

Passwords never go in `qa.yaml`; it only names the variables that hold them. The
committed `credentials:` block above points at two **standard** login env vars,
`QA_USER` (account) and `QA_PASS` (password). Put the real values in the
gitignored `.babysit/.env`:

```bash
# .babysit/.env  (gitignored)
QA_USER=alice@example.com
QA_PASS='...'
```

`/bbs:qa` loads them at runtime with `eval "$(bbs secrets load)"` and resolves
the names via `bbs secrets qa probe`. Shell-exported vars win over the file, so
CI can inject `QA_USER` / `QA_PASS` without touching `.babysit/.env`.

## More than one address

To test staging as well as your own computer, name each one:

```yaml
version: 1
default_env: local
environments:
  - name: local
    url: http://localhost:5173
    guideline: "Start with npm run dev; test validation and empty states."
  - name: staging
    url: https://staging.example.com
    credentials:
      username_env: QA_USER
      password_env: QA_PASS
```

Keep the short form above unless you really have more than one.

## Check the file

```bash
bbs secrets qa default-env
bbs secrets qa probe --env local
bbs secrets qa check
```

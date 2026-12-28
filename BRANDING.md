# 2factory

**A software factory you can see.**

2factory supports the work of building a product:

```text
plan → implement → review → test → QA → release
```

It provides engineering workflows, skills, a companion CLI and a dashboard that
draws the work as a factory floor. Coding agents carry out the workflows; the
product is defined by the engineering work and its verified outcomes.

**A 2found product.** See the ecosystem branding in
[`kiem-lai/BRANDING.md`](https://github.com/reallongnguyen/novel-reader/blob/main/BRANDING.md).

| Surface | Name |
| --- | --- |
| Product | `2factory` |
| Repository | `2found/2build` |
| CLI | `bbs` |
| Skill/plugin namespace | `bbs` |
| Plugin id and folder (Soot, `plugins/`) | `2build` |
| Dashboard home | the factory floor |
| One-ticket workflow | **Autopilot** (`/bbs:autopilot`) |
| Project workflow | **Team** (`/bbs:team`, `bbs team`) |

Write `2factory` in lowercase. No separate product domain or persona is defined.

## The logo

An arched shed with two roof teeth cut out of it; what is left standing is a 2.
The owner chose it on 2026-12-29.

| File | Use |
| --- | --- |
| [`2factory-icon.svg`](assets/2factory-icon.svg) | Browser tab, app icon, avatar |
| [`2factory-wordmark.svg`](assets/2factory-wordmark.svg) | The word on a light page |
| [`2factory-wordmark-dark.svg`](assets/2factory-wordmark-dark.svg) | The word on a dark page |

- One shape in one colour. No outline, gradient, second colour or tilt.
- The lamp colour `#ffd27a` belongs to the icon and to the lit sign on the
  factory's roof. Elsewhere the word is ink or paper: beside the amber that
  means "this needs you" it would read as a signal.
- The dashboard draws the word from one path, `Sign` in
  `web/src/factory/art.tsx`. The word is a picture of the name, so its text
  alternative is "2factory".

## The previous name, 2build

The product was called **2build**. The GitHub repository has not been renamed
and nothing has been published under a new name, so everything that addresses a
file, a package or an install stays as it is until the repository is renamed:

- `https://github.com/2found/2build` and every URL under it, including the
  install prompt and release downloads;
- the Homebrew tap and formula (`2found/2build/bbs`) and the
  `@2found/bbs` package;
- the plugin id and folder `2build`, the Go module path and release asset names
  (`2build-pack-*`, `2build-docs-*`);
- document paths on 2found.dev (`/docs/2build/`).

Changing any of these now would break installs that work today. Use
**2factory** in product copy and display names. Released changelog entries keep
the name they shipped under.

Markers written into users' projects stay readable: `TODO(2build):` is still the
marker, and a `## 2build` section in a project's instructions is still found.
New sections are written as `## 2factory`.

## Older names

Before 2build the product was called **babysit**. Existing installations keep the
`babysit` marketplace ID (`bbs@babysit`), `.babysit` state/config directories,
`BABYSIT_*` environment variables and existing API field names for compatibility.
These are technical identifiers; use **2factory** in product copy and display
names.

**Team** is an autonomous product team: the human meets it at the **brief**
(requirement, spec, basic design) and the **handover** (product review,
release go), and it does everything between. Call its orchestrating session
the **lead** (or team lead) and its sessions **workers**; never "foreman",
"manager" or "outsourcing". Team was previously named **Foreman**:
`/bbs:foreman`, `bbs foreman`, `--foreman <id>`, `BABYSIT_FOREMAN`,
`FOREMAN_*` variables, the `foreman` settings key, `~/.babysit/foremen/`,
`foreman_*` config keys and the `foreman` JSON fields stay as compatibility
identifiers. Use **Team** in product copy and display names.

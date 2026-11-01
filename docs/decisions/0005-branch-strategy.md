# 0005. Branch strategy

- Status: Accepted
- Date: 2026-11-01

## Context

The project will move to GitHub. It needs a simple branch model that keeps a stable release line, a tested release candidate, and an integration line for daily work. A solo maintainer also needs short-lived branches for focused changes.

## Decision

The repository has three long-lived branches:

| Branch | Role |
|---|---|
| `main` | Stable, production-ready code. The project creates stable release tags here. |
| `staging` | Release candidate. Receives `dev` when a release is near and runs verification before `main`. The project creates release candidate tags here. |
| `dev` | Integration branch for daily work. |

Temporary branches use these prefixes:

- `feat/<topic>`
- `fix/<topic>`
- `docs/<topic>`
- `test/<topic>`
- `refactor/<topic>`
- `hotfix/<topic>`

A normal change starts from `dev` and merges back to `dev`. For a release, merge `dev` into `staging`, run verification, then merge `staging` into `main`. A hotfix starts from `main`, merges to `main`, and then merges back to `staging` and `dev`.

The rules are:

- Do not commit directly to `main`, `staging`, or `dev`. Use a pull request.
- Do not force push a shared branch.
- Create a stable release tag only on `main`.
- Create a release candidate tag only on `staging`.
- After the merge, delete the temporary branch.
- Before the first push, create the branches. The project will protect `main` and `staging` and require CI checks.

## Consequences

The model adds one promotion step between `dev` and `main`. That step gives the release candidate a full verification pass. The hotfix merge-back prevents `staging` and `dev` from drifting.

The model needs branch protection and CI on the first push. A direct commit to `main` is a policy violation, not only a style issue.

GitHub does not offer branch protection for a private repository on the Free plan. Until the plan supports protection or the repository becomes public, the pull request flow is a process rule, not an enforced control.

The release workflow does not yet make sure that a stable tag is on `main` or that a release candidate tag is on `staging`. Add that guard before the first public release.

## Links

- [../engineering.md](../engineering.md) section 5
- [../testing.md](../testing.md) section 4

# Basa documentation

This directory is the knowledge base for Basa. It explains the language, the implementation, the engineering process, the security model, and governance. Each file has one purpose. The root files hold project identity. This directory holds policy details and the rest of the knowledge base.

## Reading paths

| Goal | Start here |
|---|---|
| Start as a beginner | [../README.md](../README.md) quick start, [../examples/](../examples), then [design.md](design.md) sections 3 to 7 |
| Understand why Basa exists | [charter.md](charter.md) |
| Understand decisions and roles | [governance.md](governance.md) |
| Learn the language | [design.md](design.md), then [grammar.ebnf](grammar.ebnf) |
| Contribute | [engineering.md](engineering.md) sections 1 to 5, [architecture.md](architecture.md), [testing.md](testing.md), and [../AGENTS.md](../AGENTS.md) |
| Understand the code | [architecture.md](architecture.md) |
| Build, test, or release | [engineering.md](engineering.md) and [testing.md](testing.md) |
| Embed Basa in another program | [embedding.md](embedding.md) and [../SECURITY.md](../SECURITY.md) |
| Troubleshoot a failure | [engineering.md](engineering.md) section 13 |
| Plan future work | [roadmap.md](roadmap.md) |
| Read a past decision | [decisions/README.md](decisions/README.md) |
| Operate as an AI agent | [../AGENTS.md](../AGENTS.md) |

## Document map

| File | Purpose | Audience |
|---|---|---|
| [charter.md](charter.md) | Purpose, users, identity, success metrics, non-goals, and priority order | Users, contributors, and maintainers |
| [governance.md](governance.md) | Roles, proposals, feature budget, releases, support, security response, and amendments | Maintainers and contributors |
| [design.md](design.md) | Language semantics, syntax rules, error standard, limits, and deferred decisions | Language users and implementers |
| [grammar.ebnf](grammar.ebnf) | Normative production syntax in EBNF (Extended Backus-Naur Form) | Parser implementers and reviewers |
| [architecture.md](architecture.md) | Pipeline, package map, data flow, and enforcement points | Maintainers and reviewers |
| [engineering.md](engineering.md) | Setup, build, branch strategy, release process, and troubleshooting | Maintainers |
| [testing.md](testing.md) | Test levels, commands, CI matrix, and known gaps | Maintainers and reviewers |
| [roadmap.md](roadmap.md) | Direction, sequence, and proposed language work | Users and maintainers |
| [embedding.md](embedding.md) | In-process Go API, subprocess integration, and isolation | Embedders |
| [decisions/README.md](decisions/README.md) | Decision record index and process | Maintainers and historians |

Root files:

| File | Purpose |
|---|---|
| [../README.md](../README.md) | Public cover, quick start, and project status |
| [../AGENTS.md](../AGENTS.md) | Operating rules and knowledge base entry point for AI agents |
| [../CHANGELOG.md](../CHANGELOG.md) | Version history and unreleased changes |
| [../SECURITY.md](../SECURITY.md) | Vulnerability reporting and security scope |
| [../LICENSE](../LICENSE) | Apache License 2.0 |

## Source of truth

The source-of-truth order and the rule for a disagreement are in [../AGENTS.md](../AGENTS.md) section 2.

## Documentation rules

The documentation rules are in [../AGENTS.md](../AGENTS.md) section 15. This index does not repeat them.

## Status

The implementation is version 0.1.0. The language specification is version 1.1 and has no public release yet. The charter and governance are approved. The public Go API is available on the development branch in `pkg/basa` and is experimental. See [../README.md](../README.md) for the public status and [embedding.md](embedding.md) for integration.

Do not run untrusted programs in a host process. The language is not a sandbox. See [../SECURITY.md](../SECURITY.md) for the security policy.

# 0011. Charter and governance

- Status: Accepted
- Date: 2026-11-04

## Context

Basa has a language design, an implementation, a public API, tests, and a playground. It does not have a single written charter or a consolidated governance document. Without those rules, popularity can add too many features, exhaust maintainers, make the user experience inconsistent, and create security work that is never finished.

## Decision

The project will adopt two documents before it adds another large language feature:

- [../charter.md](../charter.md) defines the purpose, users, identity, success metrics, non-goals, priority order, scope layers, and feature gates.
- [../governance.md](../governance.md) defines the bootstrap authority, roles, feature budget, proposal process, issue handling, releases, security response, maintainer growth, and amendments.

The owner approved both documents on 2026-11-04.

The first policy rules are:

- Learner clarity comes before feature count.
- The core stays small.
- A feature needs a documented problem, a design record, tests, and documentation. A feature that touches a security boundary also needs a security review.
- One minor release has a limited feature budget.
- File, network, process, executable-content, and package features need a threat model and a security review.
- The project can reject a popular request.
- The owner holds final authority during bootstrap.

## Consequences

The project accepts fewer features at once. It gains a clear reason to say no, a stable user experience bar, and a path to add maintainers without hiding authority. The first public release must adopt a code of conduct and a support policy, and it must formalize the existing security response process in SECURITY.md.

## Links

- [../charter.md](../charter.md)
- [../governance.md](../governance.md)
- [../roadmap.md](../roadmap.md)
- [../engineering.md](../engineering.md) section 5

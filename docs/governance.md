# Basa governance

- Status: Approved
- Approved: 2026-11-04
- Date: 2026-11-04

This document explains how Basa makes decisions, accepts work, releases versions, handles security reports, and grows maintainers. The charter explains why the project exists. This document explains how the project operates.

## 1. Bootstrap phase

Basa has no public release and no external maintainers yet. The project owner holds final decision authority during this phase. This document describes bootstrap governance. It does not claim community governance.

The owner can appoint maintainers after the work justifies it. Until then, the owner decides the roadmap, releases, security response, and changes to the charter or this document.

## 2. Roles

| Role | Responsibility | Authority |
|---|---|---|
| Owner | Protects the charter, appoints maintainers, and makes final decisions during bootstrap | Final decision on scope, releases, security, and governance |
| Maintainer | Reviews changes, triages issues, and owns an area | Merge rights in the owned area after appointment |
| Area maintainer | Owns language, standard library, tooling, documentation, or security | Routine decisions in the area under owner delegation. A conflict goes to the owner |
| Contributor | Sends issues, proposals, documentation, tests, or code | No merge rights until appointed |
| Security responder | Handles private reports and coordinates fixes | Private security workflow and disclosure. The owner acts in this role during bootstrap |
| Release manager | Runs the release checklist and publishes the release | Appointed by the owner. The owner can hold this role |
| Backup reviewer | Runs the release checklist once as an independent check | A different person from the release manager |
| Moderator | Enforces the code of conduct in community spaces | Moderation actions under the code of conduct |

A person can hold more than one role. A role does not override the charter.

## 3. Process principles

These principles guide process. The charter priority order governs conflicts between goals.

1. The problem comes before the solution. A proposal must name the user, the problem, and the current workaround.
2. Learner clarity comes before feature count.
3. Safety and predictable behavior come before convenience.
4. Compatibility comes before novelty.
5. Evidence comes before opinion. Tests, benchmarks, user reports, and threat models count more than popular demand.
6. The core stays small. A library or tool can solve a problem without new syntax.
7. No person is a single point of failure. Decisions and knowledge must be written down.
8. The project can say no. A request is not an obligation.

A vote can show community interest. A vote does not override the charter, security, compatibility, or maintenance cost.

## 4. Feature budget

The project limits work in progress to protect quality and user experience. The default budget for one minor release is:

- One new syntax feature.
- Two new standard library modules.
- One large tooling change.
- No new runtime dependency without the dependency process in [engineering.md](engineering.md) section 9.
- No new security boundary without a threat model and a security review.
- Every core change must include documentation, tests, examples, and an error path.

The owner approves an exception after maintainer input. The exception must state the cost, the owner, the migration path, and the maintenance plan.

A new keyword, method, type, or file capability consumes budget even with a small implementation.

## 5. Proposal process

A language, standard library, tooling, security, or governance change starts as a proposal. A proposal must include:

- The problem and the affected user.
- The current workaround and its cost.
- The proposed behavior with examples.
- The alternatives and the reason for rejection.
- The compatibility impact.
- The security impact and threat model, where relevant.
- The performance impact with a measurement plan.
- The documentation, tests, examples, and migration plan.
- The maintenance owner and expected cost.

Proposal stages:

1. Draft. The author writes the proposal and asks for early feedback.
2. Review. Maintainers and users examine the problem, design, risks, and evidence.
3. Decision. The owner decides during bootstrap. After maintainers are appointed, area maintainers give input and the owner decides. If the owner and an area maintainer disagree, the owner decides.
4. Implementation. The accepted proposal becomes code, tests, documentation, and examples in one change.
5. Stabilization. The feature stays under observation for one release before it becomes part of the stable core.

A rejected or deferred proposal stays in the public record with the reason. A proposal that returns needs new evidence, not only a new request.

## 6. Issues and pull requests

The project uses these labels:

- `security`: use the private advisory channel. Do not discuss details in public.
- `bug`: behavior that contradicts the specification or documentation.
- `regression`: behavior that worked in an earlier release.
- `documentation`: incorrect, missing, or unclear documentation.
- `proposal`: a design request that needs the proposal process.
- `good first issue`: a small, well-scoped task with a guide.
- `needs evidence`: the report lacks a reproduction, measurement, or clear problem.
- `not planned`: the project decided not to do the work.

Pull requests must be small and have one purpose. A feature or behavior change must link to an existing issue or proposal. A small documentation, test, or formatting fix needs a clear description. The project splits or returns a pull request that mixes unrelated changes.

The project does not promise a response time for community issues. Security reports have priority. Maintainers close stale reports only after a clear notice. A closed issue can be reopened with new evidence.

## 7. Releases and compatibility

The implementation and the language specification have separate versions. Only an additive language change ships in a minor implementation release. It must keep valid programs working. A breaking language change needs a major specification version and a decision record. See [design.md](design.md) section 10.

For the language specification 1.x, the compatibility surface covers syntax, semantics, built-in names, output format, and error kinds. The implementation 0.x series is experimental. CLI flags, exit codes, REPL details, and the `pkg/basa` API can change before implementation version 1.0. See [decisions/0007-public-api-contract.md](decisions/0007-public-api-contract.md).

The branch roles are:

- `main`: stable releases.
- `staging`: release candidate and full verification.
- `dev`: integration.

A normal change reaches `dev` by pull request. A hotfix starts from `main`, then returns to `staging` and `dev`. A release reaches `staging` and then `main` only after the release checks pass. Temporary branches merge into `dev` and are deleted after merge. The step-by-step release process is in [engineering.md](engineering.md) section 8.

Release rules:

- A feature freeze starts before a release candidate. Only fixes, documentation, and release work continue.
- A release candidate must pass the normal and shuffled test suites, fuzz targets, security checks, cross-builds, and documentation checks. The CI documentation job for the tagged commit must pass. See [testing.md](testing.md).
- After implementation version 1.0, a valid program keeps its behavior across minor releases. Before 1.0, a breaking change needs a decision record and a migration note. Removing behavior or changing semantics after 1.0 requires a major language version and a decision record.
- A deprecated feature has a public notice, a replacement, and a migration note. Removal happens only in a major version.
- A release must have a changelog, checksums, a supported-version note, and a security note.
- A bad release stays published. The project never rewrites a tag. It marks the release, publishes a fixed patch release, and updates the advisory.

Before implementation version 1.0, the project does not promise long-term support. The first public release needs a support policy before it ships.

## 8. Security response

Security reports go through a private channel. The project does not discuss an unpatched issue in public. The security responder must:

1. Acknowledge the report privately.
2. Reproduce the issue and identify the affected versions.
3. Prepare a fix and a regression test in a private branch.
4. For an issue that affects a public release, request a CVE identifier.
5. Publish an advisory after a fixed release or a documented mitigation is available.
6. Credit the reporter after agreement.

After the first public release, the project supports the latest stable release. [../SECURITY.md](../SECURITY.md) owns the support window. Older versions receive a notice, not an indefinite patch stream.

The project uses the Go standard library only unless the dependency process approves a dependency. Every release records checksums and build provenance. A software bill of materials (SBOM), a signed artifact, and a reproducible build are goals for the first public release. The roadmap records them.

The interpreter is not a sandbox. File, network, process, executable-content, and package features need a capability model, a threat model, and a security review before they enter the core. The trigger list is in [../AGENTS.md](../AGENTS.md) section 12.

## 9. Maintainer growth

A contributor becomes a maintainer through sustained work in an area. The path requires:

- A record of accepted changes with tests and documentation.
- Reviews that show good judgment and respect for the charter.
- Clear communication in issues and proposals.
- Knowledge of the security and compatibility rules.
- Nomination by a maintainer and approval by the owner during bootstrap.

Maintainers must write down decisions and avoid hidden knowledge. Before a public release, the owner appoints a release manager and a backup reviewer. The release manager can be the owner. The backup reviewer must be a different person from the release manager and must run the release checklist once. The owner acts as security responder and appoints a second responder before the public release.

Funding can come from sponsorship, grants, or donations. A funding source cannot buy a language change, a security exception, or priority over a security fix. The project publishes any funding policy before accepting money.

## 10. Code of conduct

Before it opens public community spaces, the project adopts a code of conduct and appoints moderators. The owner names the moderator and the appeal route. The code covers harassment, discrimination, disclosure of private information, and abuse of the issue tracker. A maintainer with a conflict does not decide the case.

## 11. Changes to this document

A change to this document or the charter follows the proposal process. During bootstrap, the owner approves the change. After maintainers are appointed, a change needs approval from the owner and two thirds of appointed maintainers. The owner can reject a change that weakens learner clarity or safety. The project publishes the change and the reason.

This document is approved. The source-of-truth map and document index in [../AGENTS.md](../AGENTS.md) include it. [design.md](design.md), [engineering.md](engineering.md), and [../SECURITY.md](../SECURITY.md) own their areas. The approval is recorded in [decisions/0011-charter-and-governance.md](decisions/0011-charter-and-governance.md).

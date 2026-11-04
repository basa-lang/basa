# Basa charter

- Status: Approved
- Approved: 2026-11-04
- Date: 2026-11-04

## 1. Purpose

Basa is a bridge language for people who are learning programming in Indonesia. It gives them a small text-based language with Indonesian keywords, English type names, and familiar C-family symbols. The learner uses Basa to build a clear mental model, then moves to a mature language such as Python, Go, or C.

Basa is not a destination. It is a first step that must transfer knowledge.

## 2. The problem

A beginner in Indonesia often meets four barriers at the same time:

1. Programming concepts such as variables, control flow, functions, and data structures.
2. English syntax and English technical vocabulary.
3. English error messages and documentation.
4. Tool installation, editors, package managers, and environment setup.

Visual tools such as Scratch remove the syntax barrier, but they do not teach text-based code. Python is a strong beginner language, but it still adds English syntax, a large ecosystem, and several installation paths. Basa reduces the first load without hiding the concepts.

The project does not claim that Indonesian keywords make programming easy by themselves. The design, error messages, examples, limits, and tooling must also reduce confusion.

## 3. Who Basa serves

The primary user is a beginner in Indonesia who wants to learn programming with text-based code. The beginner can have no programming experience and limited English.

The secondary users are:

- Teachers who need a small language for a class.
- Tool builders who need an embeddable interpreter with clear limits.
- Go hosts that need to run Basa in process.
- Learners who want a browser playground without installing Basa.

An expert can read and change the implementation. The language must stay small enough for one person to understand the core.

## 4. Mission

Basa must make these outcomes possible:

- A learner writes and runs a first program without a long setup.
- A learner understands the core concepts instead of memorizing syntax.
- A learner reads an error and knows the next action.
- A learner moves to Python, Go, or C with the concepts intact.
- A teacher can explain the language with the examples and one binary. An Indonesian learner guide is planned before public 1.0.
- A host can embed the interpreter with clear limits and a small API.

## 5. Identity

Basa has these fixed identity choices:

- Keywords are Indonesian.
- Type names are English: `number`, `string`, `boolean`, and `list`.
- Operators and grouping use C-family symbols.
- Public documentation is English.
- Learner materials for beginners can be Indonesian. They are companion materials, not normative documentation. The English documents remain the source of truth.
- User-facing errors are formal Indonesian.
- Source code and code comments are English.
- The core language stays small.
- The implementation uses the Go standard library only.
- The CLI is one native binary with no runtime dependency.
- The browser playground runs in the browser with WebAssembly.
- The language is not a sandbox.

The Indonesian keywords are a temporary aid. English type names, C-family symbols, English documentation, and a path to other languages keep the knowledge useful after the learner moves on.

## 6. What success means

Success is not the number of stars, downloads, or features. Success means:

- A beginner can explain core programming concepts after using Basa.
- A beginner can move to another language without starting over.
- A teacher can use Basa in a class without private setup.
- A new user can reach a working program in a short time.
- An error message leads to a concrete repair.
- The implementation stays small, testable, and auditable.
- Performance is predictable for lessons, scripts, and small tools.
- Security limits are documented and tested.

A large feature set with a confusing install, slow feedback, or fragile runtime is a failure.

## 7. Non-goals

Basa has these permanent boundaries:

- Replace Python, Go, C, C++, or JavaScript.
- Become an operating-system language.
- Support full object-oriented programming with inheritance.
- Support generics, operator overloading, implicit coercion, or async/await in the core.
- Guarantee absolute security from hardware to application.
- Run untrusted code in a host process without isolation.
- Accept every popular request.

Basa defers this work:

- A native compiler in the early stable releases.
- A package registry before modules, versions, and security policy are stable.
- Frameworks before the language, standard library, and tooling are stable.

A permanent boundary change needs a decision record and the amendment rule in governance section 11. A deferred item can move after it passes the feature rule.

## 8. Priority order

When goals conflict, use this order:

1. Learner clarity.
2. Safety and predictable behavior.
3. Compatibility for valid programs.
4. Performance and fast feedback.
5. Feature growth.
6. Ecosystem size.

This order is the only conflict order. Governance principles explain process, not a second ranking. If a popular feature harms a higher priority, it does not enter the core.

## 9. Scope layers

Basa work has five layers:

- Core language: syntax, semantics, checker, interpreter, errors, and limits.
- Standard library: text, list, map, math, file, time, random, JSON, arguments, and tests. The roadmap sets the order.
- Tooling: CLI, REPL, formatter, test runner, documentation generator, language server, and playground. The roadmap sets the order.
- Experimental work: a branch, Go package, or decision record outside the core. It is not a language feature flag.
- Ecosystem: packages, registry, frameworks, and community projects.

The core stays small. When possible, a feature starts as experimental work. It enters the core only after evidence, review, and a compatibility decision.

## 10. Feature rule

A feature must pass all six gates before it enters Basa:

1. Problem gate: the project names a real user problem and the current workaround.
2. Simplicity gate: the project first tries a library, tooling, or documentation solution.
3. Safety gate: file, network, process, executable content, and package features need a threat model and a security review.
4. UX gate: installation, first use, error recovery, and the number of new concepts stay acceptable.
5. Quality gate: tests, fuzzing where relevant, documentation, examples, and an error path exist in the same change.
6. Performance gate: the project measures the effect and explains any regression.

A feature that fails one gate is not complete. A feature that has no owner, no maintenance plan, or no migration path stays out.

## 11. Amendment

The amendment rule is in [governance.md](governance.md) section 11. During bootstrap, the owner approves a change. After maintainers are appointed, a change needs owner approval and two thirds of appointed maintainers. The owner can reject a change that weakens learner clarity or safety.

This charter is approved. The source-of-truth map and document index in [../AGENTS.md](../AGENTS.md) include it. [design.md](design.md), [engineering.md](engineering.md), and [../SECURITY.md](../SECURITY.md) own their areas.

The governance document explains roles, proposals, releases, support, and security. This charter explains why the project exists. The governance document explains how the project makes decisions.

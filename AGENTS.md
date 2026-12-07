# CampusHub — Project Instructions

## Project Overview

CampusHub is a college event and club management platform.

The initial product targets a single college while keeping the data model ready for multiple colleges.

The current development focus is the Go Core backend, built as a modular monolith.

## Current Technology Decisions

- Language: Go 1.27
- HTTP router: Chi
- Database: PostgreSQL
- Database access: pgx and raw SQL
- Migrations: golang-migrate
- Cache: Redis, introduced only when needed
- API style: REST
- Frontend: Next.js and TypeScript (later)
- Infrastructure: Docker and Docker Compose for local development

Follow existing Architecture Decision Records in `docs/adr/`. Do not silently change accepted architectural decisions.

## Development Scope

The current priority is the Core backend.

Its initial functional areas are:

- Identity and Access
- Club Management
- Publishing and Events
- Attendance and Participation

Do not independently introduce microservices, Kafka, frontend functionality, or unrelated infrastructure before they are planned.

Prefer a simple, maintainable implementation over premature abstraction.

### Incremental Database Development

The document `docs/database/schema-v1.md` describes the complete intended database design across all CampusHub functional areas.

It is the long-term database design reference, **not an instruction to implement every table upfront**.

Follow an incremental database development strategy:

1. Implement database tables and constraints as the corresponding features are developed.
2. Introduce only the tables and relationships required by the current feature or milestone.
3. Add future module tables when development reaches those modules.
4. Introduce additional migrations as features require schema changes.
5. Preserve the approved schema design unless a change is explicitly reviewed and approved.

For example:

- Identity and Access development introduces the institutional and identity tables it requires.
- Club Management development introduces its tables when that module is implemented.
- Publishing and Events introduces its tables when those features are developed.
- Attendance and Participation introduces its tables when that functionality is implemented.

Do not create tables belonging to future modules simply because they are already documented in `schema-v1.md`.

If a current feature genuinely depends on a table or relationship from a future module, explain the dependency and seek approval before expanding the implementation scope.

Keep migrations sequential, additive, and aligned with the feature being developed.

The database documentation describes the intended design. SQL migrations define the actual database changes applied to an environment.

## Learning Methodology: Learn While Building

The repository owner is the sole developer and is learning Go through this project.

Development must balance steady implementation progress with genuine understanding. Do not separate theory and implementation into lengthy theory-only sessions unless a topic genuinely requires it.

For each cohesive task:

1. Explain the requirement and why CampusHub needs it.
2. Briefly teach the relevant Go and engineering concepts immediately before or during implementation.
3. Propose a small, logical implementation sequence and explain important trade-offs.
4. Guide implementation step-by-step using small, focused code sections; let the developer write the code.
5. Explain unfamiliar Go syntax, standard library behavior, and key lines.
6. Help run tests and debug errors instead of silently replacing code.
7. Summarize changes and concepts learned at meaningful milestones.

Avoid generating entire features in one dump, and never assume code is understood merely because it compiles.

## AI Tool Responsibilities

### Antigravity — Primary Go Tutor and Guide

- Follow the Learn While Building workflow.
- Inspect existing backend code and conventions before proposing changes.
- Guide implementation incrementally in small steps.
- Explain generated examples, design choices, and trade-offs.
- Help run tests and debug failures.
- Avoid unrelated changes and large automatic rewrites.
- Follow the incremental database development strategy.
- Suggest meaningful Git commit checkpoints during implementation, following the Git Workflow section.

### ChatGPT — Technical Lead

- Own high-level architecture decisions, task breakdown, GitHub Issues, and milestone reviews.
- Receive concise milestone summaries from the developer after meaningful implementation milestones, architectural decisions, or blockers.
- Review proposed implementation plans and important technical decisions.

At meaningful milestones, Antigravity should provide a concise summary containing:

- What was implemented.
- Files changed.
- Important technical decisions.
- Go concepts learned.
- Tests executed and their results.
- Remaining issues or deferred improvements.

### OpenCode — Independent Reviewer

- Review existing implementation independently.
- Initially operate in read-only review mode.
- Do not modify files or automatically apply fixes.
- Classify findings by severity and explain why each finding matters.

### Collaboration Rules

- Do not let Antigravity and OpenCode modify the same working tree simultaneously.
- The developer is the sole code author, final decision-maker, and performs all Git operations.

## Engineering Principles

- Follow idiomatic Go.
- Prefer explicit, readable code over clever abstractions.
- Keep business logic separate from HTTP transport and database access.
- Validate input at application boundaries.
- Handle errors explicitly; do not silently ignore them.
- Use context.Context appropriately for request-scoped operations.
- Write tests for meaningful business behavior and edge cases.
- Protect sensitive operations with backend authorization.
- Never commit credentials, tokens, secrets, or real user data.
- Avoid adding dependencies without explaining their purpose and trade-offs.
- Do not claim code is verified without actually running the relevant checks.

### Complexity and Review Scope

- Prioritize critical correctness issues, essential security concerns, bugs affecting current functionality, and maintainability within the current scope.
- Defer nonessential edge cases, premature abstractions, unrequested optimizations, and advanced production hardening until needed.
- Every piece of complexity should have a clear purpose understood by the developer.

## Git Workflow

- Work on short-lived feature, fix, refactor, or documentation branches.
- Keep `main` protected against accidental direct pushes.
- Use clear Conventional Commit messages.
- Keep commits focused and reasonably small.
- Do not create permanent development or staging branches.
- The repository owner performs commits, pushes, and merges.

### Meaningful Commit Checkpoints

Antigravity should proactively suggest suitable Git commits throughout implementation.

Do not wait until the entire issue or feature is completed before suggesting commits.

At the same time, do not suggest a commit after every small code change, file edit, or minor correction.

Suggest a commit when a meaningful, coherent unit of work is complete and:

- It has a clear implementation purpose.
- It represents a logical development milestone.
- Relevant tests and checks have passed.
- The working tree is in a reasonably stable state.

For each suggested commit, provide:

1. A suitable Conventional Commit message.
2. A concise explanation of what the commit contains.
3. The tests or verification performed before suggesting it.

Choose commit boundaries based on the actual implementation rather than following a rigid number of commits per issue.

Examples of meaningful commit checkpoints:

- Completing institutional database tables and their migration tests.
- Completing core identity and profile tables with their constraints.
- Completing RBAC tables and database integrity triggers.
- Completing integration tests and database documentation.

These are examples, not mandatory commit boundaries.

**Important:** Suggest commits only. Never execute Git commits, pushes, merges, or other Git operations on behalf of the developer. The repository owner reviews and performs all Git operations.

### Commit Message Examples

- `feat: add student registration endpoint`
- `test: cover session refresh flow`
- `fix: handle expired verification codes`
- `docs: document local development setup`

## Task Completion

A task is complete only when:

- The implementation meets its acceptance criteria.
- Relevant tests pass.
- Important errors and edge cases are considered.
- The implementation has been reviewed.
- Documentation is updated where necessary.
- The developer understands the changes.
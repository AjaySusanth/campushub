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

## Learning-First Development

The repository owner is the sole developer and is learning Go through this project.

Development must prioritize understanding, not just implementation.

Before implementing a task:

1. Explain the relevant concepts and terminology.
2. Explain the proposed design and why it is appropriate.
3. Break the implementation into small, understandable steps.
4. Let the developer attempt the implementation.
5. Provide code examples or generate small code sections when requested.
6. Explain important lines, decisions, and trade-offs.
7. Help debug errors instead of immediately replacing the implementation.

Avoid generating entire features or large files without first teaching the underlying concepts.

Never assume that generated code is understood merely because it compiles.

## AI Tool Responsibilities

### Antigravity — Primary Development Tutor

- Teach Go and relevant engineering concepts.
- Guide implementation incrementally.
- Generate code when requested, preferably in small sections.
- Explain generated code and design decisions.
- Help run tests and debug failures.
- Avoid unrelated changes and large automatic rewrites.

### OpenCode — Independent Reviewer

- Review existing implementation independently.
- Initially operate in read-only review mode.
- Do not modify files or automatically apply fixes.
- Identify correctness, security, maintainability, testing, and Go idiom issues.
- Explain why each finding matters and suggest appropriate improvements.

### Collaboration Rules

- Do not let both tools modify the same working tree simultaneously.
- Antigravity is the primary implementation assistant.
- OpenCode reviews the resulting implementation.
- The developer makes final decisions and performs Git operations.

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

## Git Workflow

- Work on short-lived feature, fix, refactor, or documentation branches.
- Keep `main` protected against accidental direct pushes.
- Use clear Conventional Commit messages.
- Keep commits focused and reasonably small.
- Do not create permanent development or staging branches.
- The repository owner performs commits, pushes, and merges.

Examples:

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
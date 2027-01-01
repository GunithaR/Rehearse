# ADR-001: Write the engine in Go, using pgx

Status: Accepted
Date: 2027-01-01

## Context

The engine starts a Postgres database in Docker, fills it with fake data, and runs a migration while simulated users query it. During the run it also checks the database for locks every 100 ms.

This means it has to do many things at the same time. It also has to be easy to run on a developer's laptop and in GitHub Actions.

## Decision

Write the engine in Go. Use `pgx` to talk to Postgres.

- **Many users at once:** each simulated user can be a goroutine, a lightweight task managed by Go. Running hundreds of them is cheap.
- **Easy to install:** Go builds one executable file for each operating system. Users don't need to install Go or any packages.
- **Postgres features:** `pgx` is built for Postgres. It supports `COPY`, which loads large amounts of fake data quickly, and gives access to Postgres error codes, such as the one for a lock timeout.

I also chose Go because I want to learn it.

## Alternatives considered

- **Python:** I already know it, and its `asyncio` could handle this many users, because they mostly wait for the database. I would have started faster. I rejected it mainly because users would need the right Python version and packages, or a larger bundled build.
- **Node.js:** it also handles many waiting connections well, but it has the same installation problem.

## Consequences

- Installing the tool means downloading one file, both on a laptop and in CI.
- Users still need Docker, because the test database runs in it.
- I am new to Go, so the first weeks will be slower and I will make beginner mistakes.
- Goroutines that share data can cause race conditions, so the tests need to run with Go's race detector (`go test -race`).
- Goroutines are cheap, but Postgres connections are not. The simulated users must share a limited connection pool, as they would in a real app.

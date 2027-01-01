# ADR-005: Run on the user's machine or CI, with no hosted backend

Status: Accepted
Date: 2027-01-01

## Context

Rehearse needs a schema, a migration and a database to run them on. A hosted service would have to receive each team's schema, run SQL from strangers safely, and be paid for every month.

## Decision

Run the whole engine on the user's laptop or in their CI. The website is a static site that only displays saved reports. When someone opens their own `report.json`, the browser reads it locally and doesn't upload it.

## Alternatives considered

- **Hosted service:** easier for users to try, but it costs money, needs strong isolation between users, and asks teams to trust it with their schema.
- **Small backend that only stores reports:** makes sharing links easy, but adds accounts, storage, privacy duties and cost.

## Consequences

- The project costs nothing to host on free tiers.
- Teams don't send their schema to a server run by this project.
- If a team chooses a cloud AI provider, the migration is sent to that provider. AI must be optional, and the docs must say this clearly. Ollama can keep it on their own machine.
- Users need Docker and enough disk space, and speed depends on their machine.
- There is no central place to store reports. How a pull request comment links to its report must be solved without a backend in weeks 5 and 6.
- In a public repository, uploaded reports may be public, including table and column names.

# ADR-008: Put the AI provider behind an interface

Status: Accepted
Date: 2027-01-01

## Context

ADR-004 uses AI to suggest safer migrations. Teams have different needs: some want everything to stay on their machine, and others already pay for a cloud provider. AI models and prices also change often.

The public demo must work without an API key and without costing money.

## Decision

Define one small Go interface for asking for a safer migration. The rest of the engine uses only that interface and doesn't know which provider is behind it.

- **Ollama** runs a model on the user's own machine.
- **One cloud provider** works with the user's own API key.
- **Saved answers** are used in the demo and in tests. The demo must label them as recorded.

AI is off unless the user configures it. API keys come from environment variables and are never written to logs or reports.

## Alternatives considered

- **One provider, called directly:** less code, but hard to replace and forces every user to use that company.
- **A key paid for by this project:** easiest for users, but it costs money, can be abused and needs a backend to protect the key.
- **A large AI framework:** supports many providers, but adds a big dependency for one simple request.

## Consequences

- Users can choose between privacy, quality and cost.
- Tests can use saved answers, so they are fast, free and repeatable.
- Answer quality will differ between models. The check in ADR-004 applies to all of them.
- Local models need enough memory and may be slow or give weaker suggestions.
- The interface supports only what all providers share, so special features of one provider may go unused.

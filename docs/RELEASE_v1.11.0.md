# Perplexity Go SDK v1.11.0

Targets the [official Python SDK 0.51.1](https://github.com/perplexityai/perplexity-py/releases/tag/v0.51.1).

- Use `responses.NewToolFromProgrammaticToolCalling` for Code Mode. Control which callers may invoke tools, provide function output schemas, and replay programs and results across turns.
- Configure prompt cache lifetime and breakpoints, request maximum reasoning effort, and pin web search and URL fetching to a point in time. Read finance and people search results, per-tool costs, durations and reasoning token usage.
- Create agent monitors, configure backfill and judge thresholds, and decode agent updates and monitor creation events.
- Use `web_grounding` and `MaxStaleness` in Decisions requests and read the returned search and fetched sources.

The rebuilt source distribution matched all 118 Python modules in the published wheel. Validation uses local HTTP fixtures and JSON round trips.

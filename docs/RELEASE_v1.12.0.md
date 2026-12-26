# Perplexity Go SDK v1.12.0

Targets the [official Python SDK 0.52.0](https://github.com/perplexityai/perplexity-py/releases/tag/v0.52.0).

- Pass coordinates and `chat.SearchContextSizeFull` to Search. Supply highlight subqueries and control inline Markdown links in Context.
- Read optional input, output and cache prices per million tokens from model responses.
- Add a browser tool with `responses.NewToolFromBrowser`, send explicit null approval settings and handle sandbox creation and result events in response streams.

All 118 Python modules in the rebuilt wheel matched the published wheel. The source build required temporarily omitting the obsolete Apache license classifier in the Python package metadata.

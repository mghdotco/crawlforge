# Contributing to CrawlForge

Contributions, bug reports, and new analyzer ideas are welcome!

## Local Setup

1. Install Go `1.24+`.
2. Fork and clone the repository.
3. Run the verification suite:
   ```bash
   make fmt-check
   make vet
   make race
   make build
   ```

## Guidelines

- Keep runtime dependencies at zero unless there is a compelling, widely reviewed need.
- Every new analyzer rule should include a clear `ID`, `Category`, `Severity`, actionable `Recommendation`, and unit/integration test coverage.
- Run `gofmt -w .` before opening a pull request.

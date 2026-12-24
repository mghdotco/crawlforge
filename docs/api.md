# REST API & CI/CD Integration

When launched with `crawlforge serve`, CrawlForge exposes a JSON REST API alongside the embedded dashboard UI.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Engine readiness, version, and SSRF guard status |
| `GET` | `/api/audits` | List saved audits (newest first) |
| `POST` | `/api/audits` | Execute a new audit and persist its report |
| `GET` | `/api/audits/{id}` | Fetch the complete `SiteReport` JSON |
| `GET` | `/api/audits/{id}/report/{format}` | Export report as `text`, `json`, `markdown`, `html`, or `sarif` |
| `POST` | `/api/diff` | Compare two saved reports (`baselineId`, `currentId`, `maxDrop`) |

### Create Audit Example

```bash
curl -X POST http://127.0.0.1:8080/api/audits \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com","maxPages":25,"maxDepth":3}'
```

### Diff Request Example

```bash
curl -X POST http://127.0.0.1:8080/api/diff \
  -H "Content-Type: application/json" \
  -d '{"baselineId":"cf-abc123","currentId":"cf-def456","maxDrop":5}'
```

## Security Default

`crawlforge serve` blocks private, loopback, link-local, multicast, and cloud metadata IP ranges by default (`allowPrivate=false`). Requests targeting disallowed hosts return `HTTP 400`.

Only enable `--allow-private` inside isolated local development environments.

## GitHub Actions & SARIF

See [examples/github-actions.yml](../examples/github-actions.yml) for a ready-to-use CI workflow that fails pull requests when the overall score drops below a threshold and uploads SARIF v2.1.0 findings to GitHub Code Scanning.

# Security Policy

## Reporting a Vulnerability

Please report suspected security issues privately via GitHub Security Advisories for `mghdotco/crawlforge` or contact us via [mghdotco.ir](https://mghdotco.ir). Do not open public issues for active vulnerabilities.

## Security Model

- **SSRF Protection:** CrawlForge validates schemes (`http`/`https` only) and resolves DNS before dialing to block loopback, RFC 1918 private, link-local, multicast, and cloud metadata IP ranges unless `--allow-private` is explicitly passed.
- **No Remote Code Execution:** CrawlForge never executes remote JavaScript or shell commands.
- **Response Size Bounds:** Fetched payloads are truncated using `MaxBodyBytes` (5 MB default).
- **Dashboard & Report Escaping:** HTML reports use Go's `html/template` auto-escaping; the embedded dashboard escapes all untrusted values before DOM insertion.
- **Local Binding by Default:** `crawlforge serve` defaults to `127.0.0.1:8080`. Place it behind TLS and authentication before exposing it to shared or public networks.

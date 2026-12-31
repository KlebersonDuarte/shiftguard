# ShiftGuard

![security](https://github.com/KlebersonDuarte/shiftguard/actions/workflows/security.yml/badge.svg)

A security gate for CI (DevSecOps) plus a web pentest lab. ShiftGuard runs
secret scanning and static analysis on every push and pull request, uploads the
findings, and **fails the build on real problems** — so insecure code is caught
before it reaches the main branch instead of in production.

The name is a play on *shift left*: moving security to the start of the
development cycle, not the end.

## Why this exists

Most vulnerabilities are cheap to fix while the code is still a pull request and
expensive to fix in production. ShiftGuard makes that gate automatic and
reproducible, and pairs it with hands-on exploitation of training targets so the
same person who writes the pipeline understands what it is defending against.

## How the gate works

```
push / pull request
      │
      ├─ Secret scan (Gitleaks)      → fails on committed credentials
      └─ SAST (Semgrep)              → fails on OWASP Top 10 patterns + custom rules
                                       uploads SARIF (build artifact + code scanning)
```

- `main` is always expected to be **green**.
- A pull request that introduces an insecure pattern or a secret is **blocked**
  by the gate. See the demonstration pull request in this repository.

## Delivery in parts

1. **Repository foundation + SAST/secret gate** (Gitleaks + Semgrep with a custom
   rule), proven by a deliberately insecure demonstration pull request.
2. [OWASP Juice Shop lab](writeups/): 5 challenges solved, each with a write-up
   mapped to the OWASP Top 10.
3. Dependency scanning (Trivy SCA) wired into the gate. Image scanning is
   deferred until the sample ships a container to build.
4. Dynamic analysis (OWASP ZAP baseline) against a running sample app in CI.
5. SARIF findings aggregator in Go that merges every tool's output into one
   report and job summary.
6. Apply the pipeline to a real project and fix the findings.
7. Threat modeling (STRIDE) of the pipeline — see
   [THREAT_MODEL.md](THREAT_MODEL.md). ← current

## Scope and ethics

Security tooling in this repository is used only against **targets built for
training** (OWASP Juice Shop, DVWA, PortSwigger Web Security Academy) or against
the author's own code. Never against third-party systems. See [ETHICS.md](ETHICS.md).

## Status

- **Part 1 complete:** `main` is green, and the demonstration pull request is
  blocked by the gate — Semgrep flags the SQL injection and Gitleaks flags the
  secret.
- **Part 2 complete:** five OWASP Juice Shop challenges solved and documented in
  [`writeups/`](writeups/), covering A01, A03, A04 and A07 of the OWASP Top 10
  (2021). Each solve was verified against the application's own challenge API.
- **Part 3 complete:** a Trivy dependency-scanning (SCA) stage now blocks the
  build on HIGH/CRITICAL vulnerable dependencies (covering OWASP A06:2021). The
  demonstration pull request trips all three stages — Gitleaks, Semgrep and
  Trivy — and `main` stays green.
- **Part 4 complete:** an OWASP ZAP baseline (DAST) stage scans a running,
  zero-dependency sample app (`src/server.js`) and blocks the build on missing
  security headers, tuned by `.zap/rules.tsv`. The demonstration pull request now
  trips **all four** stages — Gitleaks, Semgrep, Trivy and ZAP — while `main`
  stays green. This adds dynamic coverage that the static stages cannot give.
- **Part 5 complete:** a Go SARIF aggregator (`tools/sarif-aggregator`, standard
  library only) merges the scanners' SARIF outputs into one document and a
  Markdown summary, surfaced by a `report` job in the GitHub job summary. It is
  reporting-only, so it runs green on the demonstration pull request while the
  four gates still block it. The deliberate language-diversity component.
- **Part 6 complete:** the gate was applied to a real project,
  [weather-currency-api](https://github.com/KlebersonDuarte/weather-currency-api)
  (a separate Node/Express repo), via its own `security.yml` plus an added Trivy
  **image** scan. The code, dependencies and DAST came back clean; the real,
  fixable finding was in the container image (npm-bundled `tar` and Alpine
  packages with HIGH CVEs), fixed in the Dockerfile — image scan then reported
  zero HIGH/CRITICAL. A clean result on good code, with one genuine fix.
- **Part 7 complete:** a STRIDE [threat model](THREAT_MODEL.md) of the pipeline
  itself (supply chain), grounded in the repo's real configuration. It credits
  the existing controls (SHA/digest pinning, least-privilege token, `pull_request`
  not `pull_request_target`), and the hardening it surfaced was applied: per-job
  `timeout-minutes` and a `concurrency` cap. Its top residual risk is now closed:
  `main` is a protected branch requiring all five security checks (admins
  included), so the gate is enforced, not advisory.

This completes the planned MVP (Parts 1–7).

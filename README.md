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
   rule), proven by a deliberately insecure demonstration pull request. ← current
2. OWASP Juice Shop lab: 5 challenges solved, each with a write-up mapped to the
   OWASP Top 10.
3. Dependency and image scanning (Trivy).
4. Dynamic analysis (OWASP ZAP baseline) in CI.
5. SARIF findings aggregator (planned in Go) that merges every tool's output into
   one report.
6. Apply the reusable pipeline to a real project and fix the findings.
7. Threat modeling (STRIDE) of one project.

## Scope and ethics

Security tooling in this repository is used only against **targets built for
training** (OWASP Juice Shop, DVWA, PortSwigger Web Security Academy) or against
the author's own code. Never against third-party systems. See [ETHICS.md](ETHICS.md).

## Status

Part 1 complete: `main` is green, and the demonstration pull request is blocked
by the gate — Semgrep flags the SQL injection and Gitleaks flags the secret.
Next: the OWASP Juice Shop lab (Part 2).

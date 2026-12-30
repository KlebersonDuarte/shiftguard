# OWASP Juice Shop — Write-ups

Hands-on exploitation of the intentionally vulnerable
[OWASP Juice Shop](https://owasp.org/www-project-juice-shop/) (**v17.1.1**),
run locally in Docker as a training target. Each finding is reproduced against
`http://localhost:3000` and mapped to the OWASP Top 10 (2021).

> **Scope & ethics.** Every test here runs against a local, intentionally
> vulnerable application made for security training. Only authorized or
> training targets are tested. See [`../ETHICS.md`](../ETHICS.md).

## Run the target

```bash
docker run -d --name juice-shop -p 3000:3000 bkimminich/juice-shop:v17.1.1
# open http://localhost:3000
```

## Findings

| # | Finding | OWASP Top 10 (2021) | Juice Shop category |
|---|---------|---------------------|---------------------|
| 1 | [SQL injection — admin login bypass](01-sql-injection-login-admin.md) | A03 Injection | Injection |
| 2 | [Broken access control — IDOR on baskets](02-broken-access-control-view-basket.md) | A01 Broken Access Control | Broken Access Control |
| 3 | [Confidential document exposure](03-confidential-document-exposure.md) | A01 / A05 | Sensitive Data Exposure |
| 4 | [Weak administrator password](04-weak-admin-password.md) | A07 Identification & Authentication Failures | Broken Authentication |
| 5 | [Missing server-side validation (zero-star review)](05-zero-stars-improper-input-validation.md) | A04 Insecure Design | Improper Input Validation |

Each write-up follows the same structure: vulnerability, reproducible
exploitation, impact, root cause, fix, and a regression-test idea.

# 3 — Confidential document exposure

| | |
|---|---|
| **Target** | OWASP Juice Shop v17.1.1 — `http://localhost:3000` |
| **OWASP Top 10 (2021)** | A01 Broken Access Control / A05 Security Misconfiguration |
| **Juice Shop challenge** | Confidential Document (difficulty 1) |
| **Status** | Verified `solved` via `/api/Challenges` |

## Vulnerability

The application serves an `/ftp` static folder that contains files never meant
to be public. There is no access control on the directory, so a confidential
file can be downloaded by anyone who knows (or guesses) its path.

> **OWASP mapping note.** Juice Shop labels this "Sensitive Data Exposure"
> (the 2017 category). In the 2021 list that concept was split: the *data
> sensitivity* side moved into A02 Cryptographic Failures, while the *root
> cause here* — an unprotected, over-exposed folder — is A01 Broken Access
> Control, driven by A05 Security Misconfiguration. I map it to A01/A05.

## Exploitation

```bash
curl -s http://localhost:3000/ftp/acquisitions.md
```

**Observed:** HTTP 200 returning the document, which opens with:

```
# Planned Acquisitions
> This document is confidential! Do not distribute!
```

## Impact

Disclosure of confidential business information (here, M&A plans) to any
anonymous visitor. Depending on the file, this can leak secrets, PII, or
internal planning. Confidentiality breach.

## Root cause

A publicly served directory mixes public and confidential assets, with no
authorization layer in front of it.

## Fix

- Do not serve confidential files from a public static route. Keep them outside
  the web root / object storage, behind an authenticated, authorized endpoint.
- If a static folder must exist, allow-list only the file types/paths intended
  to be public and deny everything else; disable directory listing.

## Regression test idea

A test that requests known-sensitive paths (`/ftp/acquisitions.md`,
`/ftp/*.bak`, `/ftp/*.md.bak`) and asserts **403/404**. Pair it with a repo
secret-scan (ShiftGuard's Gitleaks job) so confidential files never reach the
build in the first place.

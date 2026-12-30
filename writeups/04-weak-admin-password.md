# 4 — Weak administrator password

| | |
|---|---|
| **Target** | OWASP Juice Shop v17.1.1 — `http://localhost:3000` |
| **OWASP Top 10 (2021)** | A07:2021 — Identification and Authentication Failures |
| **Juice Shop challenge** | Password Strength (difficulty 2) |
| **Status** | Verified `solved` via `/api/Challenges` |

## Vulnerability

The administrator account uses a weak, guessable password (`admin123`). No
password-strength policy, rate limiting, or lockout stops an attacker from
simply logging in with a common credential — no injection needed.

## Exploitation

A normal, well-formed login with the guessed credential:

```bash
curl -s -X POST http://localhost:3000/rest/user/login \
  -H 'Content-Type: application/json' \
  --data '{"email":"admin@juice-sh.op","password":"admin123"}'
```

**Observed:** HTTP 200 with a valid admin `authentication.token`.

> Note how this differs from finding #1: there we *bypassed* authentication via
> SQL injection; here authentication works exactly as designed, but the
> credential itself is trivially weak. Same outcome, different root cause — and
> different fix.

## Impact

Administrator account takeover via credential guessing/brute force. Trivial to
automate against any account with a weak password.

## Root cause

No password policy on privileged accounts; no throttling or lockout to make
guessing expensive.

## Fix

- Enforce a password policy (length + breach-list check, e.g. HaveIBeenPwned
  k-anonymity) and reject known-weak passwords at registration and change.
- Add rate limiting and account lockout/backoff on repeated failures.
- Prefer MFA for administrative accounts.

## Regression test idea

A test that attempts to set or log in with a password from a small weak-list
(`admin123`, `password`, `123456`) and asserts it is rejected (policy) or
throttled (lockout) — covering the whole weak-credential class, not one value.

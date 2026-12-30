# 1 — SQL Injection: administrator login bypass

| | |
|---|---|
| **Target** | OWASP Juice Shop v17.1.1 — `http://localhost:3000` |
| **OWASP Top 10 (2021)** | A03:2021 — Injection |
| **Juice Shop challenge** | Login Admin (difficulty 2) |
| **Status** | Verified `solved` via `/api/Challenges` |

## Vulnerability

The login endpoint builds its SQL query by concatenating the user-supplied
`email` field directly into the statement, so input is interpreted as SQL
rather than data. The query is roughly:

```sql
SELECT * FROM Users
WHERE email = '<email>' AND password = '<md5(password)>' AND deletedAt IS NULL
```

## Exploitation

Sending `' OR 1=1--` as the email turns the `WHERE` clause into
`email = '' OR 1=1 --'...`, which matches every row. The `--` comments out the
password check, so the first user (the administrator) is returned and
authenticated.

```bash
curl -s -X POST http://localhost:3000/rest/user/login \
  -H 'Content-Type: application/json' \
  --data '{"email":"'"'"' OR 1=1--","password":"anything"}'
```

**Observed:** HTTP 200 with an `authentication.token` (a valid admin JWT) and
`bid: 1` — logged in as the administrator without knowing any password.

## Impact

Full account takeover of the first/administrator account with no credentials.
From there: access to every order, user management, and all data the admin can
reach. Critical.

## Root cause

String concatenation of untrusted input into a SQL statement.

## Fix

Use parameterized queries / an ORM binding so input can never change the query
structure:

```js
// Sequelize — bind the value, never interpolate it
const user = await User.findOne({
  where: { email, password: hash(password), deletedAt: null },
});
```

## Regression test idea

An automated test that posts `' OR 1=1--` (and `admin@juice-sh.op'--`) to
`/rest/user/login` and asserts the response is **401**, not a token. This is
exactly the class of bug the ShiftGuard CI gate blocks at the source level
(`semgrep-rules/express-sql-concatenation.yml`).

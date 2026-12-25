# src

Minimal sample code whose only job is to give the security pipeline something
real to scan. `db.js` shows the **safe** way to query a database (parameterized
statements). The demonstration pull request introduces the unsafe version so the
Semgrep rule and the gate can be seen catching it.

# Ethics, scope and privacy

## Authorized targets only

Every offensive technique, scan or exploit demonstrated in this project is run
**only** against:

- targets purpose-built for training: OWASP Juice Shop, DVWA, PortSwigger Web
  Security Academy;
- the author's own applications and infrastructure.

Never against third-party systems, networks or accounts. Unauthorized access to
a computer system is a crime in Brazil (Código Penal, art. 154-A). A bug bounty
program only authorizes testing of the specific assets listed in its scope, under
its rules — and that testing is performed by the researcher on their own account,
never automated against arbitrary targets.

## Data protection (LGPD — Lei 13.709/2018)

- No real personal data is used anywhere in this repository. All users, emails
  and records in samples and tests are **synthetic**.
- No secrets, credentials, tokens or `.env` files are committed. The secret
  scanner in the pipeline exists partly to enforce this.
- Any credential-looking string present on purpose (for example in the
  demonstration pull request) is a well-known public example value, non-functional.

This document is engineering guidance, not legal advice.

# Threat model — ShiftGuard CI/CD security gate

STRIDE threat model of the pipeline itself: the GitHub Actions workflow that
scans every push and pull request. The asset being protected is the **integrity
of `main`** and of the application code it guards. This document is evidence-based
— each control below is one actually present in [`.github/workflows/security.yml`](.github/workflows/security.yml),
and each residual risk was verified against the repository's real configuration.

## System and trust boundaries

A change travels from a developer (or an untrusted fork) through GitHub into an
ephemeral Actions runner, which pulls third-party actions and scanner images from
external registries, runs the scanners, and reports back. Merging to `main` is the
trust decision the whole pipeline exists to inform.

```mermaid
flowchart LR
  dev[Developer] -->|push / PR| repo[(GitHub repo + Actions)]
  fork[Untrusted fork PR] -->|PR| repo
  repo -->|triggers| runner[Ephemeral Actions runner]
  runner -->|pulls, pinned| actions[Third-party actions<br/>checkout, setup-go, upload/download-artifact, codeql]
  runner -->|pulls, pinned| images[Scanner images<br/>Trivy, ZAP, Semgrep, Gitleaks]
  reg[(External registries<br/>ghcr.io, docker.io, releases, Semgrep rules)] --> actions
  reg --> images
  runner -->|SARIF / exit code| checks[Checks + code scanning]
  checks -->|informs| merge{Merge to main}
  merge --> main[(Protected asset: main)]

  subgraph TB1[Trust boundary: GitHub platform]
    repo
    runner
    checks
  end
  subgraph TB2[Trust boundary: external supply chain]
    reg
  end
```

## STRIDE analysis

| # | Category | Threat | Control in ShiftGuard | Residual risk / recommendation |
|---|----------|--------|-----------------------|--------------------------------|
| 1 | **Spoofing** | A third-party action or scanner image is swapped for a malicious one (tag hijack, typosquat). | Every action is pinned by **commit SHA** and every scanner image by **digest**, so a moved tag cannot change what runs. | Trust-on-first-pin remains. Add Dependabot for GitHub Actions to review pinned-SHA bumps. |
| 2 | **Spoofing** | Forged commit authorship. | GitHub account authentication. | Commit signing is not enforced — recommend required signed commits. |
| 3 | **Tampering** | A pull request edits the workflow to disable the gate or add an exfiltration step. | Fork PRs run under `pull_request` with a **read-only** `GITHUB_TOKEN` and **no secrets**; the change is visible in the diff. | **`main` is not a protected branch**, so a red or gate-removing PR can still be merged, or code pushed straight to `main`. **Top risk — enable branch protection** requiring these checks + a review. |
| 4 | **Tampering** | Dependency or base-image poisoning. | Trivy **SCA** + **image** scan, Gitleaks, Semgrep all block on findings. | Semgrep rules are fetched from its registry at run time — a registry compromise is out of scope; consider vendoring critical rules. |
| 5 | **Repudiation** | No record of who merged a failing build or changed the gate. | Git history, the pull-request record, and Actions run logs. | Required reviews (see #3) make attribution enforceable, not just observable. |
| 6 | **Information disclosure** | Secrets leaked in logs or to a fork PR. | No custom secrets in the gate; `GITHUB_TOKEN` is least-privilege (`contents: read`, `security-events: write`); Gitleaks runs with `--redact`; fork PRs cannot read secrets. | Keep it that way: never echo environment, never add `pull_request_target` with a checkout of PR head. |
| 7 | **Denial of service** | A fork PR triggers runaway or crypto-mining jobs; a job hangs and ties up minutes. | `pull_request` from first-time contributors needs maintainer approval to run. | **No `timeout-minutes` and no `concurrency`** on the gate — added in this change (caps each job, cancels superseded runs). |
| 8 | **Denial of service** | An external registry or the Semgrep rule endpoint is unavailable, breaking the gate. | Digest-pinned images reduce surprise pulls. | A hard outage still fails the run; acceptable for a gate (fail closed), but note it. |
| 9 | **Elevation of privilege** | A fork PR obtains write access to the repo or a privileged token. | The gate uses **`pull_request`**, never `pull_request_target`, so fork runs get no write token; `permissions` are minimized. | Preserve this invariant in every future workflow; a `pull_request_target` that checks out PR head would break it. |
| 10 | **Elevation of privilege** | A compromised action runs with the job token. | Least-privilege `permissions` block + SHA pinning limit blast radius. | Scope any new permission to the single job that needs it. |

## Residual-risk summary

1. **Branch protection (highest).** Without it the gate is advisory: its value —
   blocking bad merges — is not enforced. Recommended control: require the
   security checks and at least one review on `main`. Left as an offered
   follow-up because it changes repository settings and affects direct pushes.
2. **Timeouts / concurrency (fixed in this change).** Each job now has a
   `timeout-minutes` cap and the workflow cancels superseded runs.
3. **Supply-chain freshness.** Pinning is a point-in-time trust decision;
   Dependabot for Actions keeps the pins reviewed.
4. **Signed commits** and **vendored critical Semgrep rules** are sensible next
   controls, not blockers for this MVP.

## Scope

Models the pipeline, not every application it may scan. A per-application threat
model (e.g. of weather-currency-api's request/cache/provider data flow) is a
natural follow-on.

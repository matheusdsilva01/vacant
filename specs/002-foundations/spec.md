# 002: Foundations: architecture, runtime and release

> Status: v0 (ADR-001 accepted, approved by the maintainers) | Date: 2026-11-30
> Protected file: changes only in a commit signed by a maintainer.
> Paths that start with `contracts/` are relative to this folder.

## 1. Why

One clean base that every other feature builds on: a hexagonal Go module, a
tested dependency table, validated configuration, a health check and a
release. Milestones: M1 and M5.

## 2. Architecture

- **Style (accepted in ADR-001):** hexagonal, inside one Go module at
  the repository root (`go.mod`, `cmd/` and `internal/`). The dependency
  table is in `config/architecture/dependencies.yaml` (protected) and a test
  enforces it (R-027).
  - `internal/domain`: job, salary, catalogs, language policy, fingerprint.
    Standard library only; no I/O, no clock, no randomness.
  - `internal/app`: use cases (`CollectJobs`, `PublishJob`, `SearchJobs`,
    `SyncTags`, `Health`) and the ports they need: `JobSource`,
    `JobRepository`, `Publisher`, `Clock`, `Probe`, `RateLimiter`.
  - `internal/adapters`: `discord`, `sources/<name>`, `storage`,
    `scheduler`, `config`, `logging`, `httpserver`.
  - `internal/testkit`: fakes and fixture helpers; imported by tests only.
  - `cmd/vacant`: the composition root with a testable `run()`.
- **Repository layout:** `cmd/` and `internal/` (the Go module is at the
  root, with `go.mod` and `go.sum`), `docs/` (adr, reviews, runbooks),
  `infra/`, `specs/` (one folder per feature, each with its own
  `contracts/`), and the pipeline files at the root (`.devsecops/`,
  `hooks/`, `config/`, `.github/`).
- **Rules enforced by tooling:** `gofmt` or its stricter variant, `go vet`,
  golangci-lint without suppression, ast-grep rules (R-028), the dependency
  table, coverage, secret scan, vulnerability scan, SBOM, Markdown lint.
  The tool set is decided in ADR-003.

## 3. Technical plan

- **Language:** Go. The toolchain version comes from `go.mod` and
  `.devsecops/tools.lock`, never from this document.
- **Libraries:** the HTTP layer, the Discord client, the storage engine and
  the scheduler are decided in ADRs. "Use no library" is a valid outcome of
  each ADR; the standard library is the baseline to beat.
- **Testing:** unit tests on the domain; use cases with fakes; golden files
  for rendered posts; fixtures for every source; an in-process end-to-end
  test with a fake source and a fake Discord (R-020).
- **CI:** one Linux job runs `ci` mode. Developers can work on Linux, macOS
  or WSL.

## 4. Requirements

### R-016 — Configuration and secrets

- **Requirement:** Configuration comes from environment variables, validated
  at start. Secrets use a type that prints as redacted. The bot fails fast on
  missing required settings.
- **Variables:** `DISCORD_TOKEN` is required and is a secret.
  `DISCORD_FORUM_CHANNEL_ID` and `DISCORD_APPLICATION_ID` are required, are
  not secrets and each holds a positive Discord id. No variable holds a role
  for the administrative commands: R-015 of
  `specs/004-publish-jobs/spec.md` limits them by the Administrator
  permission. `MESSAGE_LOCALE` is optional, defaults to `pt-BR` and
  accepts `pt-BR` or `en` (R-018); changing it after the forum setup makes
  the tag display names new tags (ADR-005), and the old tags stay as
  extras because the sync never deletes a tag (R-008).
  `DISCORD_NOTIFY_ROLES` is optional and holds the ids of the notification
  roles (R-037 of `specs/004-publish-jobs/spec.md`) in one value: pairs
  `<kind>:<value>=<id>` separated by commas, where `<kind>` is `area` or
  `level`, `<value>` is a catalog value and `<id>` is a positive Discord id,
  for example `area:backend=111,level:senior=222`. It is not a secret. A
  value with no pair, an empty variable and an absent variable all mean no
  mention for that value. A pair with an unknown kind or value, a bad id or
  a repeated key stops the start with an error that names the variable.
  `GONE_AFTER_MISSED_RUNS` is optional, defaults to 3 and holds an integer
  of at least 1: the number of consecutive successful collections of a
  source that must miss a job before it is gone (R-039 of
  `specs/005-collect-jobs/spec.md`). A value that is not an integer of at
  least 1 stops the start with an error that names the variable.
  A missing or invalid variable stops the start with an error that names
  it.
- **Acceptance:**
  - Given a missing token, then the process exits non-zero with a message
    naming the variable and never printing a secret.
  - Given `DISCORD_TOKEN`, `DISCORD_FORUM_CHANNEL_ID` and
    `DISCORD_APPLICATION_ID` and no other variable, then the configuration
    loads.
  - Given `DISCORD_NOTIFY_ROLES` with `area:backend=111,level:senior=222`,
    then the configuration holds the role 111 for the area `backend` and the
    role 222 for the level `senior` and none for any other value.
  - Given no `DISCORD_NOTIFY_ROLES`, then the process starts and no post
    mentions a role.
  - Given `DISCORD_NOTIFY_ROLES` with `area:cooking=1`, `level:senior=0` or
    the same pair twice, then the process exits non-zero naming the
    variable.
  - Given no `GONE_AFTER_MISSED_RUNS`, then the setting is 3. Given
    `GONE_AFTER_MISSED_RUNS` of 5, then it is 5. Given `0`, `-1` or `three`,
    then the process exits non-zero naming the variable.

### R-017 — Health check

- **Requirement:** `GET /health` is declared in `contracts/openapi.yaml`, backed
  by a use case and a probe port, and reports liveness and readiness (Discord
  session and storage). It is permanent, not an example.
- **Acceptance:** Given both probes up, then the answer is 200. Given one
  down, then 503 naming the dependency.

### R-027 — Architecture as tests

- **Requirement:** `config/architecture/dependencies.yaml` lists the allowed
  package edges: `cmd` to `adapters`, `app` and `domain`; `adapters` to `app`
  and `domain`; `app` to `domain`; `testkit` to `app` and `domain`; `domain`
  to nothing outside the standard library. A Go test enforces it.
- **Acceptance:** Given an import that crosses an edge, then the test fails.

### R-034 — Release

- **Requirement:** A tag builds Linux binaries (amd64, arm64) with sha256
  checksums and an SBOM, and a container image build passes a scan.
- **Acceptance:** Given the tag `v0.1.0`, then the release has the binaries,
  the checksums and the SBOM.

## 5. Decisions as ADRs

- ADR-001: Go layout that enforces the hexagon.
- ADR-008: HTTP layer (standard library, chi, Gin or other).
- ADR-017: where the bot runs (Discloud Free plan, deployed as a zip, with a
  gateway connection for now). It shapes the Dockerfile and the release.

## 6. Contracts

- `contracts/openapi.yaml`: the health endpoint (R-017).

## 7. Open questions

None. Q5 (where the bot runs) is answered by ADR-017.

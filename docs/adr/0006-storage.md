# ADR-006: Storage engine

Status: proposed
Date: 2026-12-15

## Question

Which storage keeps the jobs, fingerprints, forum thread ids and
rejections of R-013, and answers the filtered and sorted search of
R-014, for a small bot run by beginners? The options are an embedded SQL
database, PostgreSQL and a key-value store, with the standard library
alone as the baseline.

## Context

What the storage must hold, from the specs:

- Jobs with structured fields, a short excerpt and the source link, but
  never the full posting text (R-013 of `specs/005-collect-jobs/spec.md`).
- The fingerprint of each job, so a restart publishes nothing twice
  (R-013), and the forum thread id of each post.
- Rejections, with their reason.
- The gone mark and its time, and the count of missed collections per
  job (R-039 of `specs/005-collect-jobs/spec.md`).
- One record of setup (guild id, forum id, locale) and the role records
  (kind, catalog value, id). `specs/004-publish-jobs/spec.md` R-008 and
  R-037 ask this ADR to cover both.

What the search needs (R-014 of `specs/006-search-jobs/spec.md`): filters
on nine fields, gone jobs left out, pages of ten, and a sort by three
keys: priority languages first, then the salary kind (`fixed`, `range`,
`none`), then newest first.

Constraints from other decisions and rules:

- The bot runs as one process on Discloud Free (ADR-017). The host must
  keep files across deploys and restarts; Discloud documents the
  `/home/discloud` volume in the Dockerfile flow (ADR-017 [S22]). A
  managed database is offered only on Diamond and above, BRL 24.00 a
  month (ADR-017 [S6]). The Free plan has 100 MB of RAM (ADR-017 [S6]).
- The image is a CGO-free linux binary, `CGO_ENABLED=0 GOOS=linux`
  (ADR-004, ADR-017).
- Tests never use the network or the real clock (R-020, ER-004).
- A new module needs an entry in `docs/DEPENDENCIES.md` (ER-003).
- The volume is low: one guild and a few sources.

### How the evidence was gathered

Pages were read on 2026-12-15 (see Sources). The module versions and
dates come from the Go module proxy (`go list -m -json`) on the same day.

The cgo claims were checked with a probe in a temporary directory outside
the repository, with Go 1.27.5 on linux/amd64:

1. A program that imports `modernc.org/sqlite` v1.64.0,
   `github.com/jackc/pgx/v5/stdlib` v5.13.0 and `go.etcd.io/bbolt` v1.5.1
   built with `CGO_ENABLED=0` for linux/amd64 and linux/arm64.
   `go list -deps` with `CGO_ENABLED=0` listed no package with cgo files.
2. The amd64 binary opened `file::memory:` with the `sqlite` driver,
   created a table, inserted three rows, set and read back
   `PRAGMA user_version`, and ran
   `ORDER BY CASE salary_kind WHEN 'fixed' THEN 0 WHEN 'range' THEN 1
   ELSE 2 END, published_at DESC`. It printed
   `sqlite 3.54.1 user_version 1 order [b c a]`, the order R-014 asks for.
3. A program that imports `github.com/mattn/go-sqlite3` v1.14.55, built
   with `CGO_ENABLED=0`, compiled but printed at run time: "Binary was
   compiled with 'CGO_ENABLED=0', go-sqlite3 requires cgo to work. This is
   a stub".

PostgreSQL was not run: no server was set up. Memory use was not measured
for any option.

## Options

### A. SQLite, embedded, through `database/sql`

Three Go drivers exist. Only the first is a candidate.

- **A1. `modernc.org/sqlite`** v1.64.0, published 2026-12-01,
  BSD-3-Clause [S1]. "a CGo-free port of the C SQLite3 library" [S1], and
  the probe built and ran it with `CGO_ENABLED=0` (steps 1 and 2). It
  lists linux/amd64 and linux/arm64 among its platforms, with SQLite
  3.54.1 [S1]. Driver name `sqlite` [S1]. Its `go.mod` requires eleven
  modules, among them `modernc.org/libc`; the page warns that the libc
  dependency is fragile and asks for the exact libc version of the
  driver's own `go.mod` [S1].
- **A2. `github.com/mattn/go-sqlite3`** v1.14.55, MIT. "_go-sqlite3_ is
  _cgo_ package. If you want to build your app using go-sqlite3, you need
  gcc." [S2]. The probe confirmed it does not work with `CGO_ENABLED=0`
  (step 3). Rejected: it breaks the CGO-free image.
- **A3. `github.com/ncruces/go-sqlite3`**, MIT. "a `cgo`-free SQLite
  wrapper" that translates a Wasm build of SQLite to Go [S3]. Not chosen:
  its README says "memory usage will be higher than alternatives" [S3],
  and the host has 100 MB. It was not built in the probe.

On the criteria, for A1:

- **Setup cost:** none. The database is one file in the volume, opened by
  the bot. No server, account or plan.
- **Filtering and sorting:** SQL `WHERE`, `ORDER BY` and `LIMIT`/`OFFSET`
  cover R-014. The three-key sort ran in the probe (step 2).
- **Migrations:** numbered `.sql` files embedded with `embed`, applied in
  one transaction each, with the schema version kept in
  `PRAGMA user_version`. SQLite reserves that integer for the application
  and does not use it itself [S7]. The probe set and read it (step 2). No
  migration library is needed.
- **Backups:** `VACUUM INTO` writes "a consistent snapshot of the
  original database" to a new file, and SQLite names it "an alternative to
  the backup API for generating backup copies of a live database" [S5].
  The target file must not exist or must be empty [S5]. ADR-017 asks for a
  copy outside the host; that copy is the snapshot file.
- **Tests without a server:** an in-memory database opened with
  `:memory:` or `file::memory:` [S4]. "Every :memory: database is distinct
  from every other" [S4], so each test gets a clean database. A
  connection pool would give each connection its own empty database, so
  tests either cap the pool at one connection or use a named shared
  database `file:<name>?mode=memory&cache=shared` [S4]. A file under
  `t.TempDir()` also works and also needs no network.
- **Concurrency:** WAL mode lets readers and one writer run together, but
  "there can only be one writer at a time" and all processes must be on
  the same host [S6]. The bot is one process on one host. The driver page
  notes that `database/sql` opens connections without limit by default
  and advises `SetMaxOpenConns` [S1].
- **Fit for a beginner:** high. Plain SQL, one file, the `sqlite3` shell
  can open a copy of it, and the code uses the standard `database/sql`.

### B. PostgreSQL with `github.com/jackc/pgx/v5`

- **Driver:** pgx v5.13.0, published 2026-11-11, MIT. "pgx is a pure Go
  driver and toolkit for PostgreSQL" [S8], and it has a `database/sql`
  adapter in its `stdlib` package [S8]. The probe built it with
  `CGO_ENABLED=0` (step 1). It supports PostgreSQL 14 and higher [S8].
- **Setup cost:** high. A server is needed; `initdb` "creates a new
  PostgreSQL database cluster" [S10]. On Discloud a database needs Diamond,
  BRL 24.00 a month (ADR-017 [S6]). Render's free Postgres expires 30 days
  after creation (ADR-017 [S5]). An external database adds a second
  account, a connection secret and network latency.
- **Filtering and sorting:** full SQL, the same as A1.
- **Migrations:** the same embedded files, with the version in a table.
- **Backups:** `pg_dump` generates "a file with SQL commands" that
  recreate the database [S9]. It needs the client tools and access to the
  server.
- **Tests without a server:** PostgreSQL has no in-memory mode.
  `embedded-postgres` runs a real server in a test, but "The first start
  downloads PostgreSQL" [S12], which uses the network (R-020). A container
  needs Docker in the pipeline. So the adapter could be tested only
  against fakes, and its SQL would go untested.
- **Fit for a beginner:** medium. Same SQL, but a server to run, secure,
  upgrade and back up.

### C. Key-value store: `go.etcd.io/bbolt`

- **Driver:** v1.5.1, published 2026-12-07, MIT. "An embedded key/value
  database for Go" [S11], a fork of Bolt, which "is a pure Go key/value
  store" [S11]. The probe built it with `CGO_ENABLED=0` (step 1).
- **Setup cost:** none. One file, like A1.
- **Filtering and sorting:** none built in. Keys are stored "in
  byte-sorted order within a bucket" and a cursor moves through them
  [S11]. R-014 would need either a scan of every job with the filters and
  the three-key sort written in Go, or secondary index buckets kept by hand
  in every write.
- **Migrations:** none built in. A change of a stored value means code
  that rewrites every record.
- **Backups:** `Tx.WriteTo()` writes "a consistent view of the database",
  and from a read-only transaction it is a hot backup [S11].
- **Tests without a server:** a file under `t.TempDir()`. The README
  shows only file paths.
- **Concurrency:** "only one read-write transaction at a time", many
  readers, and a file lock keeps out a second process [S11].
- **Fit for a beginner:** low for this data. Encoding, indexes and the
  query logic become project code.

### D. Standard library only

A JSON file rewritten on each change, loaded whole at start. It needs no
module (README of `docs/adr/`: the standard library is the baseline).
Filtering and sorting run in Go over the loaded slice. A crash during a
rewrite can leave a broken file unless the code writes a temporary file
and renames it. There is no schema, no migration and no concurrent access
control; every rule falls to project code. Rejected: R-013 makes the file
the guard against double posts, and a hand-written store is the riskiest
place for a beginner to get it wrong.

### Comparison

| Criterion          | A1 SQLite      | B PostgreSQL    | C bbolt      | D JSON     |
| ------------------ | -------------- | --------------- | ------------ | ---------- |
| Setup cost         | none           | server, BRL 24+ | none         | none       |
| cgo needed         | no (probe)     | no (probe)      | no (probe)   | no         |
| Filter and sort    | SQL            | SQL             | hand-written | hand-made  |
| Migrations         | `user_version` | version table   | hand-written | none       |
| Backups            | `VACUUM INTO`  | `pg_dump`       | `WriteTo`    | file copy  |
| Tests, no server   | `:memory:`     | not possible    | temp file    | temp file  |
| Beginner fit       | high           | medium          | low          | low        |

## Decision

Use **SQLite through `modernc.org/sqlite`** (option A1) behind
`database/sql`, in one file under the Discloud volume.

It is the only option that gives SQL filtering and sorting for R-014
without a server, builds with `CGO_ENABLED=0`, and runs its tests in
memory with no network. PostgreSQL costs a plan or a second provider and
cannot be tested without a server. bbolt and a JSON file push the query
logic into project code.

### What is stored

The setup record and the role records of R-008 and R-037 live in the same
file as the jobs, so they survive a restart together. The tables are a
sketch for the adapter issue, not a contract:

- `job`: fingerprint (primary key), the structured fields of
  `specs/003-job-model/spec.md`, excerpt, source link, thread id, state,
  missed-run count, gone time and published time. No column holds the
  full posting text (R-013).
- `rejection`: source, source link, reason and time.
- `setup`: at most one row with guild id, forum id and locale.
- `role`: kind (`area` or `level`), catalog value and Discord id.

### How it is used

- **Adapter:** `internal/adapters/storage` implements the ports of
  `internal/app`, such as `JobRepository`. Only that package imports the
  driver; the composition root opens the database.
- **Pool:** one open connection (`SetMaxOpenConns(1)`), so every write is
  serialized in the process and an in-memory test database is not split
  across connections. The load is a few writes per collection.
- **Time:** times are passed in from the injected `Clock`. The SQL never
  calls `datetime('now')` or `CURRENT_TIMESTAMP`, which read the real
  clock (R-020).
- **Migrations:** numbered `.sql` files embedded in the adapter, applied
  at start in order, each in a transaction with its
  `PRAGMA user_version` update.
- **Backups:** a scheduled `VACUUM INTO` to a new file, then a copy of
  that file outside the host, as ADR-017 asks. A maintainer tests one
  restore.

### How tests run without a real server

- Adapter tests open `file::memory:` with the `sqlite` driver and one
  connection, run the migrations and exercise the real SQL. Each test gets
  its own empty database [S4]. No network, no Docker and no real clock.
- A restart test (R-013, R-039) uses a file under `t.TempDir()`, closes
  the database and opens it again.
- Use case tests in `internal/app` keep using fakes from
  `internal/testkit`; they do not need the driver.

### Entry text for `docs/DEPENDENCIES.md`

To add, under `## Go modules`, in the pull request that first requires
the module. The `dependencies` step rejects an entry for a module that is
not yet a direct requirement, so it is not added now.

```text
### modernc.org/sqlite

- **What it solves:** the embedded SQL database of R-013 and R-014
  (v1.64.0, BSD-3-Clause), chosen in ADR-006. `internal/adapters/storage`
  opens it through `database/sql` with the driver name `sqlite` and keeps
  jobs, fingerprints, thread ids, rejections, the setup record and the
  role records in one file.
- **Why not the standard library:** the standard library has
  `database/sql` but no database engine. A hand-written file store would
  need its own atomic writes, indexes, filters and three-key sort for
  R-014, and it guards against double posts (ADR-006, option D).
- **Maintenance cost:** a CGo-free port of SQLite that compiles eleven
  more modules, among them `modernc.org/libc`, which must stay at the
  exact version the driver's `go.mod` names. Each bump changes the bundled
  SQLite version; read its release notes and run the adapter tests. Watch
  advisories with `govulncheck` and the SBOM.
```

## Consequences

- Easier: no server, no extra plan and no secret for the database. The
  adapter's SQL is tested in memory in the pipeline.
- Easier: R-014 is a `WHERE` and an `ORDER BY`, not project code.
- Harder: the database file lives on one host. Losing the volume loses
  the data since the last copy outside the host.
- Harder: one writer at a time [S6]. Moving to several processes or
  hosts needs a new ADR (PostgreSQL is the documented alternative).
- Watch: memory use was not measured. The first-deploy checklist of
  ADR-017 checks that the bot fits in 100 MB; if it does not, the driver
  is a suspect to measure.
- Watch: `modernc.org/libc` must not be bumped apart from the driver
  [S1].
- Watch: the file must be in the volume that survives a rebuild
  (`/home/discloud`, ADR-017 [S22]); the first-deploy checklist of
  ADR-017 tests it.

Follow-ups for issues:

- The storage adapter, its migrations and the restart test.
- The scheduled backup with `VACUUM INTO` and the restore runbook under
  `docs/runbooks/`.

## Sources

Accessed 2026-12-15, except the ADR-017 sources, accessed 2026-12-02.

- [S1] modernc.org/sqlite, package documentation:
  <https://pkg.go.dev/modernc.org/sqlite>
- [S2] mattn/go-sqlite3, README:
  <https://github.com/mattn/go-sqlite3>
- [S3] ncruces/go-sqlite3, README:
  <https://github.com/ncruces/go-sqlite3>
- [S4] SQLite, in-memory databases:
  <https://www.sqlite.org/inmemorydb.html>
- [S5] SQLite, VACUUM: <https://www.sqlite.org/lang_vacuum.html>
- [S6] SQLite, write-ahead logging: <https://www.sqlite.org/wal.html>
- [S7] SQLite, PRAGMA user_version:
  <https://www.sqlite.org/pragma.html#pragma_user_version>
- [S8] jackc/pgx, README: <https://github.com/jackc/pgx>
- [S9] PostgreSQL, SQL dump:
  <https://www.postgresql.org/docs/current/backup-dump.html>
- [S10] PostgreSQL, initdb:
  <https://www.postgresql.org/docs/current/app-initdb.html>
- [S11] etcd-io/bbolt, README: <https://github.com/etcd-io/bbolt>
- [S12] fergusstrange/embedded-postgres, README:
  <https://github.com/fergusstrange/embedded-postgres>
- Module versions and dates: Go module proxy, `go list -m -json`.
- ADR-017 sources [S5] Render free, [S6] Discloud plans and [S22]
  Discloud Dockerfile, as listed in `docs/adr/0017-hosting.md`.

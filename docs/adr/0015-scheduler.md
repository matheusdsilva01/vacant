# ADR-015: Scheduler

Status: accepted
Date: 2026-12-15

## Question

How does collection run periodically per source: a loop written with the
standard library inside the process, a scheduling library, or a scheduler
outside the process? R-035 of `specs/005-collect-jobs/spec.md` asks for
an interval per source, jitter, backoff after failures, the injected clock
and a clean stop on shutdown. Its acceptance test runs on a fake clock.

## Context

- The bot is one long-running process that collects on a schedule
  (ADR-017, "What the bot needs"). It stays connected to the Discord
  gateway (ADR-004) and keeps its state in one SQLite file (ADR-006).
- `cmd/vacant` already builds a context with `signal.NotifyContext` for
  `os.Interrupt` and `SIGTERM`. Shutdown starts when that context is
  cancelled.
- `internal/app` declares the `Clock` port (`Now() time.Time`), and
  `internal/testkit` has a `FakeClock` with `Advance`. The per-host rate
  limiter in `internal/adapters/sources/etiquette` already takes the clock
  and a `Sleep func(ctx, d) error`, so tests replace the wait.
- `CollectJobs.Run` takes a list of sources and returns one
  `SourceReport` per source. `SourceReport.Err` holds a failure of the
  source (fetch or extraction). A publish failure is reported apart, and
  R-010 says it must never trigger the backoff of a source.
- `specs/002-foundations/spec.md` names a `scheduler` adapter, and the
  package `internal/adapters/scheduler` exists with no code yet.
- No test may use the real clock or the network (R-020, ER-004). Time and
  randomness enter through ports (AGENTS.md, design rules).

### How the evidence was gathered

Observations were made on 2026-12-15. Repository metadata comes from
`gh api repos/<owner>/<repo>`, release dates from the module proxy
(`proxy.golang.org/<module>/@latest`), and every claim about an API
comes from the source file at the release tag, read with
`gh api repos/<owner>/<repo>/contents/<path>?ref=<tag>`. The
`testing/synctest` text comes from `go doc` of the installed toolchain,
Go 1.27.5 on linux/amd64. The module count and binary size were measured
by the author with that toolchain, as described below. Nothing here comes
from memory.

## Options

### A. Standard library loop

One goroutine in `internal/adapters/scheduler` keeps the next due time
of each source. It waits until the earliest one with a timer and a
`select` on the context, runs that source, and computes the next due time
from the interval, the jitter and the count of consecutive failures.

- **Clock:** reads `app.Clock`, and waits through an injected `Sleep`,
  the same pattern as the rate limiter. Nothing reads `time.Now` directly.
- **Jitter and backoff:** written in the project, a few lines of pure
  arithmetic on `time.Duration`. The random part comes from an injected
  function, so a test fixes it.
- **Stop:** the wait returns when the context is cancelled, and the run
  receives the same context.
- **Cost:** no module. The code and its tests are the project's to keep.

### B. robfig/cron v3

- **State:** v3.0.1, released 2020-01-04 [S1]. The last commit on
  `master` is from 2021-01-06. MIT, not archived.
- **Interval:** supports `@every <duration>` next to cron expressions
  [S2].
- **Clock:** `Cron.now` calls `time.Now().In(c.location)`, and the run
  loop waits on `time.NewTimer` [S3]. There is no option to inject a clock,
  so a test can only wait in real time or run inside a `synctest` bubble.
- **Jitter and backoff:** none in the library. Both would be written in
  the job function, which runs on the library's timer.
- **Stop:** `Stop` returns a context that is done when running jobs end
  [S3]. Jobs get no context of their own, so a run cannot be cancelled
  through the library.
- **Cost:** one module with no dependencies (its `go.mod` has no
  `require`), but no release in almost six years.

### C. go-co-op/gocron v2

- **State:** v2.23.2, released 2026-11-18 [S4]. MIT, not archived, pushed
  on 2026-12-15.
- **Interval and jitter:** `DurationJob` runs on a fixed interval, and
  `DurationRandomJob(min, max)` picks a random interval between two values
  [S5]. The random value comes from `rand.Int64N` of the package
  `math/rand/v2` [S5], so it cannot be injected and a test cannot fix it.
- **Clock:** `WithClock(clockwork.Clock)` replaces the clock [S6], and
  the README points to `clockwork.FakeClock` for tests [S7]. The fake
  clock comes from `github.com/jonboulle/clockwork`, a second interface
  next to `app.Clock`.
- **Backoff:** none. The options at the tag cover limits, singleton mode,
  start and stop times, events and distributed locks, but no retry or
  backoff [S5] [S6]. Backoff would mean updating the job definition after
  each failure.
- **Stop:** `Shutdown` cancels the context passed to each task and waits
  for running jobs up to `WithStopTimeout`, ten seconds by default [S6].
- **Cost:** its `go.mod` requires `google/uuid`, `jonboulle/clockwork`,
  `robfig/cron/v3`, `stretchr/testify` and `go.uber.org/goleak` [S4]. The
  author's build of one job (below) compiled four third-party modules.

### D. Scheduler outside the process

A platform cron or a separate process starts a collection run on a
timetable.

- The bot must stay running anyway for the gateway and `GET /health`
  (ADR-017), so a second process would share the SQLite file with the
  running bot.
- Interval, jitter and backoff state would live outside the code that the
  fake clock reaches, so the acceptance test of R-035 could not run.
- ADR-017 records no cron feature of the chosen host, and this ADR did not
  look for one.

### Measured cost

The author built the same small program twice with Go 1.27.5: one
`DurationRandomJob` with gocron v2.23.2 started and shut down, and the
standard library wait (a timer and a `select` on a context). Commands:
`go build -o app .`, then
`go list -deps -f '{{with .Module}}{{.Path}}{{end}}' .` to count the
compiled modules, not counting the module of the program.

| | Standard library | gocron v2.23.2 |
| --- | --- | --- |
| Third-party modules compiled | 0 | 4 |
| Binary size (bytes) | 2,587,766 | 3,750,921 |

The four modules are gocron, `google/uuid`, `jonboulle/clockwork` and
`robfig/cron/v3`. The size gap is small for the bot; the module count is
what the `dependencies` step and ER-003 must cover.

### Summary

| Need of R-035 | A. stdlib | B. robfig | C. gocron | D. outside |
| --- | --- | --- | --- | --- |
| Interval per source | yes | yes | yes | yes |
| Jitter | own code | no | yes | no |
| Backoff | own code | no | no | no |
| `app.Clock` | yes | no | adapter | no |
| Fixed random in tests | yes | n/a | no | no |
| Run gets a context | yes | no | yes | n/a |
| New modules | 0 | 1 | 4 | 0 |

"adapter" means gocron needs a `clockwork.Clock`, so the project would
wrap or replace `app.Clock` to use it.

## Decision

Use the standard library (option A). `internal/adapters/scheduler` runs
one loop in one goroutine that the composition root starts with the
signal context. No module is added, so there is no entry for
`docs/DEPENDENCIES.md`.

The deciding fact is backoff: no candidate library has it, so the project
writes it either way, and with gocron it would also fight the library's
own timing and its random source. The loop needs `app.Clock`, which
neither library takes.

### Shape of the loop

- **Inputs:** `app.Clock`, a `Sleep func(ctx, d) error`, a random
  function for jitter, and for each source a name, a run function and its
  settings (interval, jitter, backoff base and cap). The composition root
  builds one `CollectJobs` per source with a one-element source list, so
  the use case needs no change.
- **One source at a time:** the loop runs the source whose due time is
  the earliest; on a tie, the first by name. Sources never run at the
  same time, so the SQLite file and the Discord publisher see one writer,
  and the order is fixed in tests. A slow run delays the others; the HTTP
  timeout and the rate limit of R-011 bound how long a run takes.
- **Next due time:** after a run with no `SourceReport.Err`, the failure
  count is reset and the next run is `now + interval + jitter`. After a
  run with `SourceReport.Err`, the count goes up and the next run is
  `now + min(base * 2^(count-1), cap) + jitter`. A publish failure does
  not count (R-010). The jitter is drawn in `[-jitter, +jitter]` from the
  injected random function, and the result is never below zero.
- **Randomness:** production passes a function over `math/rand/v2`;
  tests pass a fixed one.

Note, 2026-12-16: R-035 of specs/005-collect-jobs/spec.md draws the jitter
in [0, +J] after a success or a start, so that a source is never called
faster than its interval, and in [-J, +J] after a failure. The ADR gives
one range for every delay.

### How tests control time

- **The loop:** tests pass `testkit.FakeClock` and a fake `Sleep` that
  records each duration and advances the fake clock by it. The loop has no
  goroutine of its own beyond the caller's, so a test runs it until a
  fake run function or the fake `Sleep` cancels the context after a set
  number of calls, then reads the order and the times of the runs. This
  covers the acceptance of R-035: two sources with different intervals
  run at their own times, and a failing source backs off and returns to
  its interval after a success.
- **The real wait:** the one function that uses `time.NewTimer` is tested
  in a `testing/synctest` bubble, where the `time` package uses a fake
  clock that moves only when every goroutine in the bubble is blocked
  [S8]. The test checks that the wait ends after the duration and ends at
  once when the context is cancelled. The package is in the standard
  library, so it adds no module, and no test touches the real clock.

### What happens on shutdown during a run

1. `SIGTERM` or `os.Interrupt` cancels the signal context.
2. If the loop is waiting, `Sleep` returns at once and the loop returns
   with no error.
3. If a run is in progress, it holds the same context. The HTTP request
   of the fetch is cancelled, `CollectJobs.Run` stops before the next
   source, and the repository and publisher calls receive a cancelled
   context.
4. When a job is cancelled between the Discord post and `RecordThread`,
   R-010 already applies: the job stays `pending` and the log names the
   thread id, so a maintainer can remove the extra post.
5. The loop never starts a new run after the context is done. It returns
   after the current run returns, and the composition root waits for it
   before the process exits. The loop adds no timeout of its own, because
   every call in a run takes the context and the HTTP client has a
   timeout (R-011).

## Consequences

- **Dependencies:** none added. `docs/DEPENDENCIES.md` is unchanged.
- **Code to keep:** the loop, the next-due-time function and the real
  `Sleep` are project code. The next-due-time function is pure and is
  tested with tables. The real `Sleep` can reuse the shape of
  `etiquette.SleepContext`.
- **Spec values (open, for a maintainer):** R-035 and R-016 do not give
  the interval per source, the jitter, the backoff base and cap, or
  whether a source runs at start or waits one interval after a restart.
  The implementation issue needs these values in a spec first (ER-001).
  This ADR proposes no edit to a protected file.
- **What to watch:** a run cancelled between the post and `RecordThread`
  can leave an extra post (step 4 above). A later spec change could let
  the job in hand finish with `context.WithoutCancel` and a short timeout
  [S9]; that is a change of R-010 behavior, so it starts in the spec.
- **When to revisit:** if sources must run at the same time, or if cron
  expressions on wall-clock times are needed, write a new ADR. gocron is
  the candidate that is maintained today.

## Sources

Accessed 2026-12-15.

- S1: robfig/cron v3 on the module proxy (latest v3.0.1, 2020-01-04):
  <https://proxy.golang.org/github.com/robfig/cron/v3/@latest>
- S2: robfig/cron v3.0.1, `parser.go` (`@every` descriptor):
  <https://github.com/robfig/cron/blob/v3.0.1/parser.go>
- S3: robfig/cron v3.0.1, `cron.go` (`now`, timer, `Stop`):
  <https://github.com/robfig/cron/blob/v3.0.1/cron.go>
- S4: gocron v2.23.2, release and `go.mod`:
  <https://github.com/go-co-op/gocron/releases/tag/v2.23.2>
- S5: gocron v2.23.2, `job.go` (`DurationRandomJob`, `rand.Int64N`, job
  options):
  <https://github.com/go-co-op/gocron/blob/v2.23.2/job.go>
- S6: gocron v2.23.2, `scheduler.go` (`WithClock`, `WithStopTimeout`,
  `Shutdown`):
  <https://github.com/go-co-op/gocron/blob/v2.23.2/scheduler.go>
- S7: gocron v2.23.2, README (testing with `clockwork.FakeClock`):
  <https://github.com/go-co-op/gocron/blob/v2.23.2/README.md>
- S8: Go standard library, package `testing/synctest`:
  <https://pkg.go.dev/testing/synctest>
- S9: Go standard library, `context.WithoutCancel`:
  <https://pkg.go.dev/context#WithoutCancel>

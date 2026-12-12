# ADR-012: LinkedIn as a source

Status: accepted
Date: 2026-12-12

## Question

Do the LinkedIn terms or any official program allow a community bot to
collect job listings? If not, what are the legal alternatives? This ADR
follows the gates of ADR-007 in order and stops at the first that fails. It
satisfies R-012 of `specs/005-collect-jobs/spec.md`, which expects LinkedIn
to be rejected unless its terms allow a route. No scraping code was written
and no LinkedIn page or post was read.

## Evidence

Access date: 2026-12-12. Every request was unauthenticated, used the
User-Agent of ADR-007, and was sent at least 5 seconds after the previous
one. No token or account was used (ER-009).

### Gate 1: robots.txt

| Host | Status | Effect under section 2 of ADR-007 |
| --- | --- | --- |
| `www.linkedin.com` | 200 [S1] | Group `*` is `Disallow: /`: no path |
| `learn.microsoft.com` | 200 [S3] | No rule against the pages read |

The `Vacant` token has no group of its own in the file, so group `*` applies
and every path of `www.linkedin.com` is disallowed [S1]. Named agents such
as `LinkedInBot` and the search engines have groups of their own. Under
section 2 of ADR-007 a disallowed path is never requested. The first gate
fails.

The file also opens with a notice, quoted in short: the use of robots or
other automated means to access LinkedIn without the express permission of
LinkedIn is strictly prohibited; it points to the User Agreement and to the
Crawling Terms, and it offers an application for permission whose stated
purpose is including content in approved publicly available search engines
[S1]. A community bot is not a search engine, so that route is not open to
Vacant.

### Gate 2: terms

The User Agreement and the Crawling Terms were not fetched. Both pages live
under `www.linkedin.com`, which robots.txt closes to this bot, so requesting
them would break the gate that ADR-007 sets. The position of LinkedIn is
already stated in its own robots.txt notice above [S1], and it needs no
more evidence to reject the route. A maintainer may read the two pages by
hand if the terms are needed for another purpose; the decision below does
not depend on them.

### Official programs

The developer documentation of LinkedIn for talent products [S2], read on
the access date, describes programs for customers and partners: connecting
an applicant tracking system, applying with LinkedIn, and a job posting
route in which jobs created on an ATS, a company site or a job board are
ingested by LinkedIn. The direction is toward LinkedIn. This overview lists
no program in which a third-party community bot reads job listings out of
LinkedIn. The page was read for its program names only, and nothing on it
is a promise of access.

### Volume

Not measured. Counting listings needs a request to LinkedIn, which the gate
closes. No count of postings, of salary figures with a currency and a
period, of remote jobs or of jobs open to Brazil exists for LinkedIn, and
none is claimed. Examples of postings: none read.

## Options

- **Build an adapter that reads LinkedIn.** Rejected: robots.txt disallows
  every path for this bot, and the notice forbids automated access without
  permission.
- **Ask LinkedIn for permission.** The only permission route in the file is
  for search engines. A different request would be outside this ADR and
  would need the written permission quoted in a new ADR.
- **Do not build, and offer a legal alternative.** No request to LinkedIn
  and no risk. The alternatives are listed below.

## Decision

Do not build an adapter for LinkedIn, because its robots.txt disallows every
path for this bot and forbids automated access without permission, so no
route is open.

The access method, the rate limit and the fields were not studied: with the
gate failed there is nothing for them to serve. This is not a judgment of
the volume.

Legal alternatives, none of them built or specified by this ADR:

1. **Members enter a job by hand.** A member sends the fields of R-001 and
   the link through a Discord command or form. The bot stores the link and
   the fields the member typed and never requests the LinkedIn page. It
   needs its own spec (R-001 fields, validation, who may post) and its own
   issue (ER-001), and it is the "paste a link" idea of the issue, with the
   fields typed, not fetched.
2. **Other sources.** Jobs that are open to Brazil come from the sources
   that pass ADR-007: the GitHub repositories of ADR-010 and the other
   kinds of global source named there. LinkedIn is not needed for them.
3. **Company career pages** (milestone M6) can carry the jobs that a company
   also posts on LinkedIn, each under its own ADR.

## Consequences

- **Easier.** Milestone M3 drops a source whose route is closed. Issue #86
  (the LinkedIn adapter) has no work to do, and a maintainer closes it.
  `README.md` and the spec need no change: R-012 expected this result.
- **Harder.** The largest job network in the world is out of reach, and
  members who find jobs there must post them by hand or not at all.
- **To watch.** The robots.txt of `www.linkedin.com`, which can change, and
  any official program that opens listings to community tools. Either is a
  reason for a new ADR that supersedes this one.
- **Spec.** `specs/005-collect-jobs/spec.md` lists LinkedIn as a candidate
  and needs no change. This ADR proposes no edit to a protected file.

## Checklist (ADR-007, section 10)

```text
Source:            LinkedIn (www.linkedin.com)
Host(s):           www.linkedin.com
Access date:       2026-12-12

Terms
[ ] Terms page found: not fetched, the host is closed by robots.txt
[x] Quote that allows or forbids automated access: the robots.txt notice
    forbids robots or other automated means without express permission
[ ] Public API exists: no program found that lets a community bot read
    listings (developer overview of talent products, S2)
[ ] No login, key form or bypass is needed: not decided, gate failed

robots.txt
[x] Fetched www.linkedin.com/robots.txt on the access date: 200
[ ] Paths needed by the adapter are allowed for "Vacant": no,
    group "*" is "Disallow: /"
[x] Crawl-delay: none

Collection
[ ] Not studied: the gate failed before collection

Decision
[x] Rejected: robots.txt disallows every path and forbids automated access
[x] How to stop the source: not applicable, no source is built
```

## Sources

Accessed 2026-12-12.

- S1: robots.txt of `www.linkedin.com`:
  <https://www.linkedin.com/robots.txt>
- S2: LinkedIn talent solutions, developer documentation overview:
  <https://learn.microsoft.com/en-us/linkedin/talent/>
- S3: robots.txt of learn.microsoft.com:
  <https://learn.microsoft.com/robots.txt>

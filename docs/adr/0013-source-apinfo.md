# ADR-013: APInfo as a source

Status: proposed
Date: 2026-12-12

## Question

Can Vacant collect job posts from APInfo within its terms? This ADR follows
the gates of ADR-007 in order and stops at the first that fails. It
satisfies R-012 of `specs/005-collect-jobs/spec.md`. The terms gate failed,
so the volume was not measured: reading the job lists to count them would
have been the collection that the terms forbid.

## Evidence

Access date: 2026-12-12. Every request was unauthenticated, used the
User-Agent of ADR-007, and was sent at least 5 seconds after the previous
one. No token or account was used (ER-009). No job list and no posting was
read. The site is in Portuguese; the passages below are paraphrased in
English by the author, and nothing is quoted from a posting (ER-002).

### Gate 1: robots.txt

| Host | Status | Effect under section 2 of ADR-007 |
| --- | --- | --- |
| `www.apinfo.com` | 200 [S1] | Group `*` blocks four paths; the rest is open |
| `apinfo.com` | 200 | Same file as `www.apinfo.com` |

Group `*`, which covers the `Vacant` token, disallows `/assets`,
`/inc/roteador.cfm`, `/cgi-bin/` and `/cgi/` and nothing else [S1]. The
job search pages are not on that list. The file blocks a long list of named
agents completely, among them several AI crawlers, but `Vacant` is none of
them. The first gate passes. The home page links some pages on a second
host, `www.apinfo2.com`, whose robots.txt was not fetched because the next
gate failed.

### Gate 2: terms

The site has no terms-of-use page that was found. Its footer links an
"About", a contact page, a guestbook, a privacy policy and a cookie policy
[S2]. The sentences that decide, translated:

- The privacy policy forbids the use of any software or mechanism such as
  robots, crawlers, reverse engineering, data mining and scraping [S2].
- The same policy says that all information on the site is protected by
  copyright and must not be used anywhere else without express written
  authorization [S2].
- The footer of the home page says the same about the content: reproducing
  it in any medium, electronic or printed, is forbidden without written
  authorization [S3].

Does the bot break these clauses? Plainly: yes. The bot is a software
mechanism that reads the pages on a schedule, and it posts the title and a
summary of each job in a Discord forum, which is use of the content
somewhere else. Both the ban on automated access and the ban on reuse apply,
and robots.txt does not override them (R-011: a source whose terms forbid
automated access is not implemented). This is a reading, not legal advice,
and the maintainers decide.

The privacy policy also lists the personal data that the site collects from
its users (name, e-mail, phone, CPF or CNPJ, salary and others) [S2]. The
postings may carry such data, which is one more reason for the bot not to
copy them.

### Feed or API

The home page links no feed, RSS or API [S3]. The search for jobs is a page
of the site. None of the three routes of the issue (API, feed, page parsing)
is allowed: the first two were not found, and page parsing is what the terms
forbid.

### Volume

Not measured, by design. Listing the 30 newest postings means reading the
job pages, which the terms forbid. No count of postings, of salary figures
with a currency and a period (R-003), of remote jobs or of jobs open to
Brazil exists for APInfo, and none is claimed. Examples of postings: none
read.

## Options

- **Build an adapter that reads the pages.** Rejected: the terms forbid
  robots, crawlers and scraping, and forbid use of the content elsewhere
  without written authorization.
- **Ask APInfo for written authorization.** The terms name this route. It is
  a request of the maintainers, outside this ADR. If APInfo grants it, a new
  ADR quotes the permission and sets the limits, and starts from section 10
  of ADR-007.
- **Do not build.** No request to the job pages and no risk.

## Decision

Do not build an adapter for APInfo, because its privacy policy forbids robots,
crawlers and scraping and forbids reuse of its content without written
authorization, so no route is open.

The rate limit and the fields were not studied: with the gate failed there is
nothing for them to serve. This is not a judgment of the volume.

## Consequences

- **Easier.** Milestone M3 drops a source that the terms forbid. Issue #85
  (the APInfo adapter) has no work to do, and a maintainer closes it.
- **Harder.** A Brazilian job site is out of reach unless it authorizes the
  use. Jobs open to Brazil come from the sources that pass ADR-007, such as
  the repositories of ADR-010 and the other kinds of global source named
  there.
- **To watch.** The privacy policy and the footer can change, and a written
  authorization from APInfo reopens the question. Either is a reason for a new
  ADR that supersedes this one.
- **Spec.** `specs/005-collect-jobs/spec.md` lists APInfo as a candidate and
  needs no change. This ADR proposes no edit to a protected file.

## Checklist (ADR-007, section 10)

```text
Source:            APInfo (www.apinfo.com)
Host(s):           www.apinfo.com
Access date:       2026-12-12

Terms
[x] Terms page found: https://www.apinfo.com/apinfo/inc/politica_privacidade.cfm
[x] Quote that allows or forbids automated access: robots, crawlers and
    scraping are forbidden; reuse needs written authorization
[ ] Public API, feed or export exists: none found on the home page
[ ] No login, key form or bypass is needed: not decided, gate failed

robots.txt
[x] Fetched www.apinfo.com/robots.txt on the access date: 200
[x] Paths needed by the adapter are allowed for "Vacant": yes, group "*"
    blocks only /assets, /inc/roteador.cfm, /cgi-bin/ and /cgi/
[x] Crawl-delay: none

Collection
[ ] Not studied: the terms gate failed before collection

Decision
[x] Rejected: the terms forbid automated access and reuse of the content
[x] How to stop the source: not applicable, no source is built
```

## Sources

Accessed 2026-12-12.

- S1: robots.txt of `www.apinfo.com`: <https://www.apinfo.com/robots.txt>
- S2: APInfo privacy policy:
  <https://www.apinfo.com/apinfo/inc/politica_privacidade.cfm>
- S3: APInfo home page, footer and links: <https://www.apinfo.com/apinfo/>

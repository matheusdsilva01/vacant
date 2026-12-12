# ADR-011: GitLab as a source

Status: accepted
Date: 2026-12-12

## Question

Does GitLab hold job posts worth collecting, and does an official route allow
Vacant to collect them? This ADR follows the gates of ADR-007 in order and
stops at the first that fails. It satisfies R-012 of
`specs/005-collect-jobs/spec.md`. A gate failed, so the volume was not
measured: any request to measure it would have broken the gate. The
maintainer confirmed the reading of clause 1.3.9, and the decision already
stands on robots.txt alone (`Disallow: /api/v*`), which ADR-007 treats as a
closed gate.

## Evidence

Access date: 2026-12-12. Every request was unauthenticated, used the
User-Agent of ADR-007, and was sent at least 5 seconds after the previous
one. No token was used (ER-009). No post of any kind was read.

### Gate 1: robots.txt

| Host | Status | Effect under section 2 of ADR-007 |
| --- | --- | --- |
| `gitlab.com` | 200 [S1] | Group `*` has `Disallow: /api/v*` |
| `docs.gitlab.com` | 200 | Group `*` blocks only review and version paths |
| `about.gitlab.com` | 200 | Group `*` blocks search, API and experiment paths |
| `handbook.gitlab.com` | 200 | Group `*` has no rule: all paths allowed |

The REST API of GitLab.com lives under `/api/v4/`, so the rule `Disallow:
/api/v*` of group `*` blocks every call to it. The bot uses the token
`Vacant`, which falls under group `*` [S1]. Under section 2 of ADR-007 a
disallowed path is never requested. The first gate fails for the API.

The issue pages of public projects (`/<group>/<project>/-/issues`) are not
disallowed by `gitlab.com`, which leaves reading pages as the only route
robots.txt leaves open. ADR-007 prefers an API or a feed over reading pages,
and the terms below close that route too.

### Gate 2: terms

The terms read were the index of GitLab legal terms [S2], the GitLab API
Terms of Use [S3] and the GitLab Acceptable Use Policy [S4]. The sentence
that decides, in the API Terms (clause 1.3.9 as numbered on the page):

- "Not to use the GitLab APIs for the bulk collection or scraping of
  information, including for repeated or systematic bulk exporting GitLab
  API Data, except where permitted by applicable law." [S3] The terms define
  "GitLab API Data" as any data obtained from the APIs, "including code, and
  epic, issue, and merge request content" [S3].
- GitLab alone decides what is abuse or excessive use of the API, and the
  user must not exceed its limits [S3, clause 1.3.5].
- The Acceptable Use Policy forbids obtaining information to send
  unsolicited messages or to sell users' personal data [S4]. The bot does
  neither, so this clause is not what blocks the source.

A bot that reads the issues of public projects on a schedule is a repeated,
systematic collection of issue content through the API. Plainly: on a plain
reading the bot would break the clause, whatever the schedule. The second
gate fails for the API too. This is a reading, not legal advice, and the
maintainers decide.

The AUP clause on bulk export covers "your GitLab data" [S4] and does not
decide whether reading public pages is allowed. That route was not studied,
for the reasons in the decision.

### Volume

Not measured. The 30 newest items of a project could only be listed through
the API, which both gates close. No count of postings, of salary figures
with a currency and a period, of remote jobs or of jobs open to Brazil
exists for GitLab, and none is claimed. Examples of job postings: none read.

## Options

- **Build the adapter on the API.** Rejected: robots.txt disallows the path
  and the terms forbid bulk collection of the data.
- **Read the pages of public projects.** Not studied. The terms treat the
  same content as protected API data, the volume is unknown, and ADR-007
  asks to prefer an official route. It would need the written permission of
  GitLab or a new reading of its terms by a maintainer.
- **Do not build.** Nothing breaks and nothing is lost: no GitLab project is
  known to hold a stream of job postings, because none was looked for.

## Decision

Do not build an adapter for GitLab, because robots.txt disallows the API and
its terms forbid the bulk collection of its data, so the only official route
is closed.

The access method, the rate limit and the fields were not studied: with both
gates failed there is nothing for them to serve. This is not a judgment of
the volume. A new ADR supersedes this one if GitLab allows the use in
writing (a statement of permission quoted in the ADR) or changes its
robots.txt and its terms. Until then GitLab is out of the source list, and
the other kinds of global source named in ADR-010 stay the route for jobs
that are open to Brazil.

## Consequences

- **Easier.** Milestone M3 drops a source whose route is closed. Issue #84
  (the GitLab adapter) has no work to do, and a maintainer closes it.
- **Harder.** If good job lists exist on GitLab, the bot cannot read them.
  Nobody looked, so this is a risk and not a measured loss.
- **To watch.** Both clauses can change: the `Disallow: /api/v*` rule and
  clause 1.3.9 of the API Terms. A maintainer may ask GitLab for permission
  in writing; that request is outside this ADR.
- **Spec.** `specs/005-collect-jobs/spec.md` lists GitLab as a candidate and
  needs no change: R-012 asks for an ADR with a decision, and this is it.
  This ADR proposes no edit to a protected file.

## Checklist (ADR-007, section 10)

```text
Source:            GitLab (gitlab.com)
Host(s):           gitlab.com
Access date:       2026-12-12

Terms
[x] Terms page found: https://handbook.gitlab.com/handbook/legal/api-terms/
[x] Quote that allows or forbids automated access: bulk collection or
    scraping through the API is forbidden (clause 1.3.9)
[x] Public API exists: yes, /api/v4, but see robots.txt
[ ] No login, key form or bypass is needed: not decided, gate failed

robots.txt
[x] Fetched gitlab.com/robots.txt on the access date: 200
[ ] Paths needed by the adapter are allowed for "Vacant": no,
    "Disallow: /api/v*"
[x] Crawl-delay: none (a commented line only)

Collection
[ ] Not studied: the gates failed before collection

Decision
[x] Rejected: robots.txt disallows the API and the terms forbid bulk
    collection of API data
[x] How to stop the source: not applicable, no source is built
```

## Sources

Accessed 2026-12-12.

- S1: robots.txt of gitlab.com: <https://gitlab.com/robots.txt>
- S2: GitLab terms, index: <https://about.gitlab.com/terms/>
- S3: GitLab API Terms of Use:
  <https://handbook.gitlab.com/handbook/legal/api-terms/>
- S4: GitLab Acceptable Use Policy:
  <https://handbook.gitlab.com/handbook/legal/acceptable-use-policy/>

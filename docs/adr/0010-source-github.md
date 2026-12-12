# ADR-010: GitHub as a source

Status: proposed
Date: 2026-12-12

## Question

Can Vacant collect jobs from GitHub within its terms, and how? GitHub is not
one source. The real sources are public community repositories where jobs
are posted as issues, so the unit of a source is a repository and the
decision is about a method plus a short list of approved repositories. This
ADR follows the gates and the checklist of ADR-007 and satisfies R-012 of
`specs/005-collect-jobs/spec.md`.

## Evidence

Access date: 2026-12-12. Every request was unauthenticated, used the
User-Agent of ADR-007, and was sent at least 5 seconds after the previous
one. No token or credential was used (ER-009). Issue bodies were read only
to find the structure of the posts, never in bulk, and nothing quoted from a
post is kept here.

### Gate 1: terms

The terms read were the GitHub Terms of Service (effective 2026-04-27) [S1]
and the Acceptable Use Policies [S2]. Section H of the Terms holds the API
terms [S1]. The sentences that decide:

- API terms: "You may not use the API to download data or Content from
  GitHub for spamming purposes, including for the purposes of selling
  GitHub users' personal information, such as to recruiters, headhunters,
  and job boards." [S1, section H]
- Same limit for any collection: information from the Service, scraped or
  collected through the API, may not be used for spamming, including
  "sending unsolicited emails to users or selling personal information,
  such as to recruiters, headhunters, and job boards", and its use must
  follow the GitHub Privacy Statement [S2, Information Usage Restrictions].
- Scraping is defined as extraction by a bot or crawler; the same page says
  scraping "does not refer to the collection of information through our
  API" [S2]. Vacant uses the API only.
- Abuse or excessively frequent API requests may lead to suspension of the
  access, and GitHub alone decides what is excessive [S1, section H].

Does the bot break these clauses? Plainly: no, on one condition. The
clauses forbid spam and the sale of personal information about users. The
bot sends no e-mail, sells nothing, and posts a short summary of a job
offer, with a link back to the issue, into a community Discord forum. The
condition is that the bot never stores or posts personal data of the author
or of a contact (section 4 of the decision): a bot that kept names, e-mails
or profile links of the people who post jobs would fall into the clause
about job boards. The word "job boards" in the clause is aimed at the sale
of personal information; a maintainer must confirm this reading when it
accepts the ADR.

### Gate 1: robots.txt

| Host | Status | Effect under section 2 of ADR-007 |
| --- | --- | --- |
| `github.com` | 200 [S3] | Group `*` with 282 `Disallow` lines; none is `/` |
| `api.github.com` | 404 | Unavailable: all paths allowed |
| `docs.github.com` | 200 | Group `*` with no rule: all paths allowed |

`github.com` says that anyone who wants to crawl should contact GitHub and
points to the API instead [S3]. The adapter therefore calls only
`api.github.com`, and never fetches a page of `github.com`: the issue URL
is stored and linked, not requested. The disallowed paths of `github.com`
(for example `/*/*/issues/new`) are not used.

### Gate 1: rate limits and good practice

| Limit | Value |
| --- | --- |
| Primary, unauthenticated | 60 requests per hour, per IP address [S4] |
| Primary, authenticated | 5,000 requests per hour for a user [S4] |
| Secondary | 100 concurrent requests, 900 points a minute [S4] |
| After a limit | 403 or 429, see the list below [S4, S5] |

- After a limit, obey `retry-after`; when `x-ratelimit-remaining` is 0, wait
  for `x-ratelimit-reset` [S4, S5].
- Requests should be serial, not concurrent [S5].
- Most endpoints return `etag`, and many `last-modified`; a `304 Not
  Modified` is free for the primary limit only when the request is
  authorized with an `Authorization` header, so unauthenticated 304s still
  count [S5].
- The issues endpoint can be used without authentication for public
  repositories [S6]. It also returns pull requests, which carry a
  `pull_request` key [S6].

The gates pass: the terms allow the API for this use, the API hosts are not
blocked, and the limits fit the plan below. No maintainer decision is
blocking, except the confirmation of the clause reading above.

### Candidates

Discovery used one repository search for names with "vagas" (Search API,
unauthenticated, two calls [S7]), then one listing of the 30 newest open
issues of each of six repositories [S6]. "New" counts non-PR issues created
since 2026-11-14. Posts were classified by title and labels. The sample is the
newest page only.

| Repository | Open | New (28 d) | Form or labels | License | Decision |
| --- | --- | --- | --- | --- | --- |
| backend-br/vagas | 30+ | 9 | Form, labels | MIT | Approve |
| DevOps-Brasil/Vagas | 8 | 5 | Form, labels | MIT | Approve |
| frontendbr/vagas | 10 | 7 | Template, labels | MIT | Defer |
| dotnetdevbr/vagas | 3 | 3 | Labels | MIT | Defer |
| soujava/vagas-java | 12 | 10 | Labels | none | Drop |
| remotejobsbr/design-ux-vagas | 15 | 0 | Labels | MIT | Drop |

- **backend-br/vagas.** An issue form fills the level, hiring regime, work
  model, location and stack labels, and has a salary-range field. The
  maintainers review posts with an automated triage, close a refused post
  with a comment, check the apply links, and add a `verificada` label [S8].
  The README has no rule on reuse of the posts beyond the MIT license of the
  repository.
- **DevOps-Brasil/Vagas.** An issue form has fields for level, work model,
  location, hiring type, currency, salary range and stack. Bots add labels
  from the content, including a label that says the salary is given. The
  salary is optional [S9].
- **frontendbr/vagas.** None of the sampled posts has a salary heading, and
  the maintainers review posts against a rule list [S10]. Deferred because
  R-003 would reject most posts; revisit if the template adds a salary.
- **dotnetdevbr/vagas.** Three new posts in four weeks and no salary label.
  Deferred for volume.
- **soujava/vagas-java.** The API shows no license, and the new posts have
  near-identical templated titles, so the origin of the posts is not clear.
  Dropped: no stated terms for reuse.
- **remotejobsbr/design-ux-vagas.** No post since 2026-07-10. Dropped as
  dead.
- Also seen and dropped without a listing: react-brasil/vagas, qa-brasil/
  vagas, vuejs-br/vagas, datascience-br/vagas and techmagiccube/vagas (last
  push in 2023 or 2024), alinebastos/vagas-junior-estagio (no open issue),
  backend-pt/vagas, frontend-pt/vagas and nodejsdevbr/vagas (one or no
  open issue), and the SouJunior repositories (applications, not posts).

### Fields of the two best candidates

Both examples are written by hand from the structure of one issue each. No
name, e-mail, phone, profile link or quoted text of a post is kept.

1. `backend-br/vagas` issue 12493, opened 2026-11-07. Labels give the level
   (junior), the hiring regime (PJ), the work model (remote) and the stack
   (JavaScript, Python, TypeScript and others). The title carries the work
   model in brackets, the role and the company after the word "na". The
   location section says Brazil, any city, so the country is BR. The salary
   section gives a reference rate in BRL per hour, so the salary, the
   currency and the period (hour) are readable. The apply section holds the
   way to apply. Area is not a field: it comes from the role words and the
   stack.
2. `DevOps-Brasil/Vagas` issue 507, opened 2026-11-18. Labels give the level
   (Pleno), the regime (CLT), the work model (remote), the state (RJ) and the
   stack. The form has a currency field with BRL and a salary-range section
   with two amounts in BRL described as gross. The period is not written, so
   a monthly period would be an assumption: R-003 needs it, and the
   extractor rejects the post unless a maintainer approves the assumption for
   a CLT job.

| Field of R-001 and R-003 | Where it is read |
| --- | --- |
| Title, company | Title; company after the word "na" or a dash |
| Source URL | `html_url` of the issue |
| Contract type | Regime label, or the form section |
| Work model | Work-model label, or the title prefix |
| Level | Level label |
| Area | Role words in the title and the stack labels |
| Salary, currency, period | Salary section; currency field if any |
| Country | Location section; the Brazilian state or city implies BR |
| Posting language | Detected from the text |
| Stack languages | Technology labels |
| Published date | `created_at` of the issue |
| Apply link | The apply section, only when it is an http or https link |
| Short summary | The first words of the job description, cut by the extractor |

Salary is the weak field. In the 30 newest issues of `backend-br/vagas`, 10
use the form, and 9 of them have a salary section. Only 2 of those 9 hold a
figure ("a combinar", an unfilled answer, a stock option offer and a
training grant are not a salary), and only one of the two has a period.
Expected yield with `REQUIRE_SALARY` on is about one accepted job in ten
posts of the best repository. In `DevOps-Brasil/Vagas`, 1 of 8 newest issues
carries the label for a stated salary.

## Options

- **Build the adapter for all candidates.** Rejected: two candidates have no
  salary field, one has no license, one is dead.
- **Build with limits.** One adapter for the method, a fixed list of two
  approved repositories, open issues only, no search. Cost: a few requests a
  day. Gain: a small, steady flow of jobs from two moderated communities,
  inside the terms.
- **Do not build.** Nothing breaks, but it drops the only public source seen
  so far with structured posts, labels and open licenses.

## Decision

Build with limits, because the gates pass and two moderated repositories
post about 14 jobs in four weeks in a fixed form, but only about one post in
ten states a salary, so the adapter starts small and is limited to two
repositories.

The model, one sentence each:

1. **Unit and name.** A source is one repository, named `github:<owner>/
   <repo>` (for example `github:DevOps-Brasil/Vagas`); the name must fit the
   40 characters of R-001, so owner and repository together are at most 33
   characters.
2. **List.** The approved repositories are a fixed list in the configuration,
   in priority order: `backend-br/vagas` and `DevOps-Brasil/Vagas`. The bot
   never searches GitHub, and a new repository needs its own entry in this
   ADR through a checklist of ADR-007.
3. **Switch.** Each repository has an `enabled` flag in the configuration,
   which is the switch of section 8 of ADR-007: disabling it ends all
   requests for that repository.
4. **What is read.** Open issues only (`state=open`), skipping every item
   with a `pull_request` key. Fields read: number, URL, title, labels, body,
   creation date. Never read: the author, assignees, comments, reactions.
5. **Requests.** `GET /repos/{owner}/{repo}/issues?state=open&sort=created&
   direction=desc&per_page=50`, with `since` set to the time of the last
   good run and `If-None-Match` with the last `etag`. The first run reads up
   to 2 pages, then it stops. The calls are serial, 1 per 5 seconds, and
   only to `api.github.com`. A page of 50 is about 440 KB by the size of the
   30-issue page of `backend-br/vagas` (263 KB), under the 2 MiB limit.
6. **Token.** Not needed to start: 2 repositories need 2 calls per run, far
   under 60 per hour. A token is recommended because unauthenticated 304s
   count, and the IP address of a host is shared. If used, it is a
   fine-grained personal access token with read-only access to public
   repositories and no other permission [S6]. Its value lives only in the
   configuration, and a new configuration key will be needed; this ADR edits
   no protected spec, and a maintainer adds the key.
7. **Personal data.** The extractor reads the labels, the title and the
   named sections, and builds the candidate from those only. It does not
   copy the author, mentions, e-mail addresses, phone numbers or links to
   profiles, and it keeps an apply link only when it is an http or https
   link. Contact data in a section is dropped before the candidate exists.
8. **Duplicates.** A job posted in two repositories is handled by the
   fingerprint of R-009: the first repository in the configuration order
   keeps the job and the second is counted as a duplicate.
9. **Budget.** At steady state a run costs 2 requests, 10 seconds at 1 per
   5 seconds, for an interval of at least 1 hour: 2 calls an hour against 60
   unauthenticated. The first run costs up to 4 requests, 20 seconds.
10. **Rate-limit answers.** A 403 or 429 with `x-ratelimit-remaining` 0 or a
    `retry-after` header is a rate limit, not a refusal: it follows section
    6 of ADR-007 (the run ends, no request until the time stated). Any other
    401 or 403 follows the three-run rule of section 6.

## Consequences

- **Easier.** Two moderated repositories, MIT-licensed, give structured posts
  at a cost of 2 requests per run, and nothing is stored beyond ADR-007
  section 7. Issue #81 (the GitHub adapter) can start from this model.
- **Harder.** The yield is low: salary is mandatory and about one post in ten
  states it. A maintainer may decide to relax `REQUIRE_SALARY` for these
  sources or to approve a monthly period for CLT posts, but this ADR does not
  change R-003. The extractors need one parser for the form of each
  repository, and they break when a repository changes its form.
- **To watch.** The clause about job boards in the terms (confirm the
  reading); the count is one page of 30 issues on one date; the 5 second
  rate leaves a wide margin, but a shared IP address can exhaust the 60 per
  hour of unauthenticated calls, which is the trigger to add a token. A
  maintainer may later approve `frontendbr/vagas` if its template adds a
  salary field.
- **Spec.** `specs/005-collect-jobs/spec.md` lists GitHub as a candidate and
  needs no change. The configuration key for the token and the list of
  repositories need a spec change before code (ER-001): this ADR proposes it
  and edits no protected file.

## Checklist (ADR-007, section 10)

```text
Source:            github:backend-br/vagas, github:DevOps-Brasil/Vagas
Host(s):           api.github.com
Access date:       2026-12-12

Terms
[x] Terms page found: https://docs.github.com/en/site-policy/github-terms/github-terms-of-service
[x] Quote that allows or forbids automated access: API use is allowed;
    spam and sale of personal data to job boards are forbidden (section H)
[x] Public API exists: https://docs.github.com/en/rest
[x] No login, key form or bypass is needed

robots.txt
[x] Fetched api.github.com/robots.txt on the access date: 404 (allowed)
[x] Paths needed by the adapter are allowed for "Vacant": /repos/*/issues
[x] Crawl-delay: none

Collection
[x] Requests per run, at 1 per 5 s, fit the interval: 2 per run
[x] Responses fit the 2 MiB limit: about 440 KB for 50 issues (estimate
    from a measured 263 KB for 30)
[x] Responses give ETag: yes
[x] Fields of section 7 can be filled without storing the full text
[x] No personal data is read, or it is dropped by the extractor
[ ] Fixture is hand-written, with no personal data: to do in issue #81

Decision
[x] Accepted with limits: two repositories, open issues only
[x] How to stop the source: set `enabled` to false for the repository
```

## Sources

Accessed 2026-12-12.

- S1: GitHub Terms of Service, effective 2026-04-27, section H:
  <https://docs.github.com/en/site-policy/github-terms/github-terms-of-service>
- S2: GitHub Acceptable Use Policies, Information Usage Restrictions:
  <https://docs.github.com/en/site-policy/acceptable-use-policies/github-acceptable-use-policies>
- S3: robots.txt of github.com, api.github.com and docs.github.com:
  <https://github.com/robots.txt>
- S4: Rate limits for the REST API:
  <https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api>
- S5: Best practices for using the REST API:
  <https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api>
- S6: REST API endpoints for issues:
  <https://docs.github.com/en/rest/issues/issues>
- S7: Search API, repositories (one call for discovery):
  <https://api.github.com/search/repositories?q=vagas+in:name>
- S8: README of `backend-br/vagas`: <https://github.com/backend-br/vagas>
- S9: README of `DevOps-Brasil/Vagas`:
  <https://github.com/DevOps-Brasil/Vagas>
- S10: README of `frontendbr/vagas`: <https://github.com/frontendbr/vagas>

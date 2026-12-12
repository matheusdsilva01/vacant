# ADR-009: TabNews as a source

Status: proposed
Date: 2026-12-12

## Question

Can Vacant collect job posts from TabNews within its terms, and is there
enough volume to justify an adapter? This ADR follows the checklist of
ADR-007 and satisfies R-012 of `specs/005-collect-jobs/spec.md`. It is
short on purpose: a maintainer lead said TabNews has few or no job
postings, so the volume was measured first and the research stopped there.

## Evidence

Access date: 2026-12-12. All requests used the User-Agent of ADR-007, one
request every 5 seconds, and only paths that robots.txt allows.

### Terms and robots.txt

| Check | Result |
| --- | --- |
| Terms page | <https://www.tabnews.com.br/termos-de-uso> [S1] |
| Automated access | The page does not mention it: no ban, no permission |
| Closest rule | No posts with an exclusively commercial focus [S1] |
| Content rights | The author keeps the copyright of what they publish [S1] |
| robots.txt | Status 200, `User-agent: *` and `Allow: /` [S2] |

The terms were read in full. Nothing in them forbids reading public posts,
so the terms are not what stops this source. The terms do not mention job
postings and only forbid posts with an exclusively commercial focus. As
the lead said, the community treats posts that only share a job as
unwelcome, and the site has no jobs section (its navigation has
"Relevantes" and "Recentes" only).

### Volume

- **Method.** The public listing `GET /api/v1/contents` with
  `strategy=new` and `per_page=30` [S3], pages 1 to 5, five requests five
  seconds apart. The listing returns the title, the author, the date and
  counters, not the body, so each post was classified by its title. A
  post counts as a job posting when its title offers or asks for a role at
  a company. A post is in scope when it is a job posting that can reach
  the fields of R-001 and R-003 of `specs/003-job-model/spec.md`.
- **Sample.** 150 posts, published from 2026-12-09 to 2026-12-12 (about
  three days), taken from a total of 33,084 contents at the time.
- **Counts.**

| Measure | Count |
| --- | --- |
| Posts in the sample | 150 |
| Real job postings | 0 |
| Job postings in the scope of feature 003 | 0 |

- **Closest posts found.** A title search for words such as "vaga",
  "emprego" and "contratando" matched five posts. None offers a job: two
  analyze job listings from other sites, one is a pitch for a catalog of
  coding challenges, one asks about a second income and one is a security
  news item. The links are left out on purpose, because a TabNews URL
  carries the username of the author and none of these posts is an
  example worth keeping (ER-009). Examples of job postings: none found.
- **Limit of the method.** Titles only, a sample of three days. A post
  whose title hides a job offer would be missed. With 0 of 150 and a
  community rule against such posts, the author judges this risk too small
  to justify more requests.

## Options

- **Build the adapter.** It would read the listing, open every post and
  look for job offers among about 50 new posts a day, none of them in the
  sample. The cost of requests, extractors and fixtures buys no jobs.
- **Build it with limits.** The same cost with a title filter. The filter
  would have returned nothing on the sample.
- **Do not build.** No cost and no loss: there is nothing to collect.

## Decision

Do not build an adapter for TabNews, because 0 of 150 recent posts were job
postings, so the source has no usable volume.

The access method, the rate limit and the fields were not studied: with no
volume there is nothing for them to serve. If TabNews adds a jobs section
or the community starts to post jobs, a new ADR supersedes this one and
starts from section 10 of ADR-007.

## Consequences

- **Easier.** Milestone M3 drops a source that would have cost an adapter
  and fixtures and returned nothing. Issue #80 (the TabNews adapter) has no
  work to do, and a maintainer closes it.
- **Harder.** Nothing is lost, but the community cannot find TabNews jobs
  through the bot, because there are none to find.
- **To watch.** The count is one sample of three days, taken on one date.
  A visible jobs section, or a repeated request from the community, is the
  reason to measure again.
- **Spec.** `specs/005-collect-jobs/spec.md` lists TabNews as a candidate
  and needs no change: R-012 asks for an ADR with a decision, and this is
  it. This ADR proposes no edit to a protected file.

## Sources

Accessed 2026-12-12.

- S1: TabNews, Termos de Uso: <https://www.tabnews.com.br/termos-de-uso>
- S2: TabNews, robots.txt: <https://www.tabnews.com.br/robots.txt>
- S3: TabNews, public API listing (the endpoint used for the sample):
  <https://www.tabnews.com.br/api/v1/contents?strategy=new>

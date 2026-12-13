# ADR-020: aggregators and job APIs with a developer key as sources

Status: accepted
Date: 2026-12-13

## Question

Which aggregators and job APIs with an official developer key can Vacant use?
This ADR examines Jooble and Adzuna, named in the issue, and seven more found
by search: Careerjet, The Muse, Reed, Findwork, JSearch (Open Web Ninja),
WhatJobs and Talent.com. It classifies each product, then follows the gates of
ADR-007 in order and stops at the first that fails. It satisfies R-011 and
R-012 of `specs/005-collect-jobs/spec.md`.

ADR-007 allows a key that a site issues to developers for this use when its
terms allow it, with the value only in the configuration (ER-009). No product
is discarded here only because it needs a key. The research used no account
and no key, so what a key would give is read from the public pages, and what
cannot be checked without one is left to a maintainer.

## Evidence

Access date: 2026-12-13. Every request was unauthenticated, used the
User-Agent of ADR-007, and was sent at least 5 seconds after the previous
one. No token or account was used (ER-009). No job was requested from an API
and no posting was read. The only job structures seen are the examples in the
public documentation. No browser and no workaround was used: a page that
answers 403, or that needs a login, is reported as it is.

### Classification

| Product | Kind | Key | Who obtains it |
| --- | --- | --- | --- |
| Jooble | Aggregator | Not verified | A maintainer |
| Adzuna | Aggregator | Free, on sign-up [S5] | A maintainer |
| Careerjet | Aggregator | Publisher account [S10] | A maintainer |
| The Muse | Job board with an API | Not found | A maintainer |
| Reed | Job board with an API | Sign-up [S15] | A maintainer |
| Findwork | Job board with an API | Account, behind login | A maintainer |
| JSearch | Aggregator of other sites | Free tier [S21] | A maintainer |
| WhatJobs | Aggregator, publisher program | Contract [S24] | A maintainer |
| Talent.com | Aggregator | No public API found | A maintainer |

The bot never obtains or renews a key: a maintainer registers by hand and puts
the value in the configuration. The Adzuna terms speak of third parties that
provide listing content [S6]; the Careerjet API is a partner program that
sends traffic to its search site [S11]; JSearch says its data comes from
Google for Jobs and the sites behind it [S21]. Reed, The Muse and Findwork
list jobs of their own sites, judged from their developer and home pages.

### Gate 1: robots.txt of the API host

| Host | Status | Effect under section 2 of ADR-007 |
| --- | --- | --- |
| `jooble.org` | 200 [S1] | The rules allow `/api`; home and docs answer 403 |
| `api.adzuna.com` | 200 [S3] | `Disallow: /` for every agent |
| `developer.adzuna.com` | 200 [S4] | Empty file: documentation open |
| `search.api.careerjet.net` | 200 [S9] | `Disallow: /` for every agent |
| `www.themuse.com` | 200 [S12] | Blocks apply paths only |
| `www.reed.co.uk` | 200 [S14] | Blocks `/api/`, where the API lives |
| `findwork.dev` | 200 [S17] | Empty Disallow: all open |
| `api.openwebninja.com` | 403 [S20] | 403 means all paths disallowed |
| `www.whatjobs.com` | 200 [S23] | Blocks `/pub_api*` |
| `www.talent.com` | 200 [S26] | Blocks `/api/` and `/search-jobs/*` |

Six hosts fail the first gate: Adzuna and Careerjet disallow the whole API
host, Reed disallows `/api/`, WhatJobs disallows `/pub_api*`, Talent.com
disallows its API and job search paths, and the host of JSearch answers 403
to the robots.txt request. Under ADR-007 a disallowed path is never requested
and a 403 on robots.txt disallows everything. These are official APIs that a
key opens, and the files may be meant for crawlers and not for API clients;
that reading is the maintainer's to make (see the open points). Until then
each product is rejected.

The site host of Careerjet blocks its account, job view and apply pages
[S8]. Jooble's
rules do not block its API path, but the host answers 403 to the bot on the
home page and on the documentation page [S2]. The 403 is a refusal and
was not worked around, so its terms and documentation are unreadable.

### Gate 2: terms

What the terms say for the products that were readable, with the rules of
storage, display, attribution and required links:

- **Adzuna** [S6]. Permitted use is personal job search, publishing Adzuna ad
  listings, publishing salary estimates, and personal or academic research.
  Any other use needs written agreement. The free key is for evaluating the
  API. Commercial use has a 14-day trial, and a use in a product that
  generates revenue or leads needs a licence. Attribution: each displayed
  advert carries the word "Adzuna" at least 116 by 23 pixels, linked to the
  local Adzuna domain. All queries go through Adzuna, and contacting a third
  party that provides a listing revokes access. On termination all data
  acquired is removed. The description is a snippet and the result links to
  Adzuna [S7]. No cache period is stated.
- **Careerjet** [S11]. The free API is for partners that put Careerjet search
  on their websites and send candidate traffic in exchange for a revenue
  share. It must not be used to collect listings in bulk for other purposes,
  to build an independent job database or search index, to train models, or
  to make data products. Authentication needs fixed IP addresses declared in
  advance, and dynamic or serverless addresses are not supported. Every
  request must carry the IP address and user agent of the end user [S10]. A
  Discord bot that collects, stores and re-posts listings is outside these
  purposes.
- **WhatJobs** [S24]. The publisher program is a commercial contract with an
  insertion order and payment per click. It forbids passing job data to any
  job, aggregation or social media service, requires anchor text that links
  to WhatJobs and a `sponsored` or `noindex` attribute, and requires the
  publisher to block AI and data-collection crawlers. It also bans software
  that automates the job search or application. A community bot does not fit
  it. The general terms of the site were also read [S25].
- **The Muse** [S13]. The terms of the service forbid bots, spiders, scrapers
  and crawlers that aggregate or browse the services, and forbid data mining.
  No separate API terms were found, and the documentation address that was
  tried redirects to a general page.
- **JSearch** [S22]. Open Web Ninja grants a licence to use, reproduce and
  commercially exploit the API data, but not to resell it as a standalone
  data product. The same terms say the data may come from third-party sites
  and that the user alone must check the terms of the original source, the
  intellectual property and the privacy law. The original sources include
  sites whose own terms forbid automated reading, as ADR-012 and ADR-018
  record. The licence does not clear that, so the terms are unclear.
- **Reed** [S16]. The policies page has no sentence about the API, and the
  developer page links no terms [S15]. The home page answers 403 to the bot.
- **Talent.com** [S27]. The terms of service describe the job search for job
  seekers and the paid services for employers. No API terms were found.
- **Findwork.** No terms page was found: `/terms/` answers 404 [S19].
- **Jooble.** Unreadable, see gate 1.

This is a reading, not legal advice, and the maintainers decide.

### Unreadable pages

The pages below return no usable text to the bot. The content is not guessed,
and a maintainer reads them by hand:

- `https://jooble.org/api/about` answers 403 to the bot (documentation and
  terms of Jooble) [S2].
- `https://findwork.dev/developers/` sends the bot to a login page. The
  documentation of the Findwork API needs an account [S18].

### Gate 3: API, quotas, coverage and fields

Gates 1 and 2 failed for every product, so the API was not used. The public
documentation shows the following. What needs a key is left to a maintainer.

| Product | Quota | Brazil, LATAM | Fields in the docs |
| --- | --- | --- | --- |
| Adzuna | Free tier [S6] | Not stated | Salary, contract [S7] |
| Careerjet | Not stated | Not stated | Salary, currency, period [S10] |
| Reed | 100 results [S15] | UK site | Not read |
| JSearch | Plans, free tier | Not stated | Salary, period, remote [S21] |
| Others | Not read | Not read | Not read |

Adzuna shows a free tier whose limits are in the account, and a salary range
with a contract type [S6] [S7]. "Not stated" means the pages read do not say.

To be confirmed by a maintainer after the key exists: the rate limits and
quotas of each product, the countries and locales served (in particular
Brazil), the share of jobs open to Brazil or LATAM, the full field list,
whether the key allows storing results, and the volume. None of these was
measured, and none is claimed.

No product states a rule of display for a Discord forum, a rule of caching
for a bot, or a ban on reuse of descriptions, except those listed under gate
2. Adzuna and Careerjet return a snippet of the description and a link to
their own site, not the full text [S7] [S10]. The results of Careerjet carry
the end user's IP address as an input, and the postings of any product may
carry personal data. An adapter would drop it (ER-009).

### Fields of the best documented product

Careerjet documents the best structure for R-003: `salary_min`, `salary_max`,
`salary_currency_code` and `salary_type`, with the periods yearly, monthly,
weekly, daily and hourly [S10]. It has no field for country or work model,
and the contract type is a filter, not a result field. Adzuna has salary
numbers and a contract type, with no currency or period field in the example
[S7]. The two hand-written examples below are made up from the Careerjet
schema, not read from a posting.

```text
Example 1, accepted:
  salary:   min 4000, max 6000, currency "USD", type "M"
  title and company present, a link to the Careerjet page
  result:   figure, currency and period are present

Example 2, accepted with salary kind none:
  salary:   absent
  title and company present, a link to the Careerjet page
  result:   the job is accepted and ranks below jobs with a salary
```

On 2026-12-12 the maintainer decided that a job without a salary is accepted
and ranks below the others, and that the switch for requiring a salary ceases
to exist. The spec change is still pending. No product is rejected in this
ADR for lacking a salary.

## Options

- **Build an adapter for a product whose API host disallows it in
  robots.txt.** Rejected: ADR-007 never requests a disallowed path, and the
  API hosts of Adzuna, Careerjet, Reed, WhatJobs and Talent.com do disallow
  theirs.
- **Build an adapter for a product whose terms forbid bots or reuse.**
  Rejected: The Muse, Careerjet (bulk collection and independent databases)
  and WhatJobs (passing data on) forbid this.
- **Build an adapter on JSearch.** Rejected for now: the host answers 403 to
  robots.txt, and the data comes from sites whose terms forbid reading.
- **Ask for permission.** A maintainer can ask Adzuna, Careerjet or Jooble in
  writing, or decide that the robots.txt of an API host does not apply to a
  developer key, in a change to ADR-007 that is not made here.
- **Do not build.** No request to an API and no risk.

## Decision

Do not build an adapter for any of the nine products now. Each is rejected
until a maintainer decides otherwise, because its API host disallows access
in robots.txt, its terms forbid or do not fit this use, or its pages cannot be
read by the bot. No source was accepted, so this ADR proposes no issue, no
maintainer step to obtain a key and no spec change for a configuration key.

| Product | Decision | Reason |
| --- | --- | --- |
| Jooble | Do not build | Host 403; terms unreadable |
| Adzuna | Do not build | API host disallows all; licence for revenue use |
| Careerjet | Do not build | API host disallows all; bulk use forbidden |
| The Muse | Do not build | Terms forbid bots; no API terms |
| Reed | Do not build | `/api/` disallowed; no API terms |
| Findwork | Do not build | Docs behind login; no terms |
| JSearch | Do not build | Robots 403; source terms unclear |
| WhatJobs | Do not build | `/pub_api*` disallowed; paid contract |
| Talent.com | Do not build | API and search disallowed; no API |

## Consequences

- **Easier.** Milestone M3 drops nine candidate sources without a request to
  any API. No key is needed and no configuration key is added.
- **Harder.** The aggregators with the widest coverage stay out of reach, so
  jobs open to Brazil come from the sources that pass ADR-007, such as
  ADR-010 and ADR-014.
- **To watch.** A product may open its API host in robots.txt, publish terms
  for community use, or grant written permission. Each is a reason for a new
  ADR that supersedes this one.
- **Open points for the maintainer.**
  - Decide whether the robots.txt of an API host governs a key that the host
    issues to developers. Adzuna and Careerjet disallow all of their API
    host. This needs a decision recorded in ADR-007 or in a new ADR, and this
    ADR edits none.
  - Adzuna is the only product whose terms allow this use (publishing its
    listings with the Adzuna label and a link, a free key issued on sign-up,
    a licence needed for revenue use). What blocks it is the robots.txt of
    its API host and the size of the label. A written request to Adzuna
    would settle both.
  - Read by hand the pages listed under "Unreadable pages".
  - If a product is accepted later, obtain its key by hand, then confirm
    the quotas, the Brazil coverage and the fields listed under gate 3.
- **Spec.** `specs/005-collect-jobs/spec.md` needs no change now. This ADR
  edits no protected file.

## Not examined

The bound of ten products beyond the two named was not reached, and no more
were examined. These names were not examined: Himalayas, Jobicy, Remotive and
Arbeitnow (ADR-014); Indeed and Glassdoor (ADR-018); LinkedIn (ADR-012);
USAJOBS (United States federal jobs only); Greenhouse, Lever and Ashby (ATS
boards per company, no key). A maintainer can ask for a new ADR for any of
them.

## Checklist (ADR-007, section 10)

```text
Source:            Nine aggregators and job APIs (none accepted)
Host(s):           see the Gate 1 table
Access date:       2026-12-13

Terms
[x] Terms page found: Adzuna, Careerjet, WhatJobs, The Muse, JSearch
[x] Quote that allows or forbids automated access: Careerjet, The Muse and
    WhatJobs forbid it for this use; Adzuna allows ad publishing with a
    label and a link
[x] Public API, feed or export exists: with a key, for Adzuna, Careerjet,
    Reed, JSearch and WhatJobs; Jooble and Findwork could not be read
[ ] No login, key form or bypass is needed: no, each API needs a key

robots.txt
[x] Fetched on the access date: 200 for 9 hosts, 403 for the JSearch API
[ ] Paths needed by the adapter are allowed for "Vacant": no for 6 hosts
[x] Crawl-delay: none found

Collection
[ ] Not studied: gates 1 and 2 failed before collection

Decision
[x] Rejected until a maintainer decides: robots.txt, terms or 403
[x] How to stop the source: not applicable, no source is built
```

## Sources

Accessed 2026-12-13.

- S1: robots.txt of `jooble.org`: <https://jooble.org/robots.txt>
- S2: Jooble API page, answers 403: <https://jooble.org/api/about>
- S3: robots.txt of `api.adzuna.com`: <https://api.adzuna.com/robots.txt>
- S4: robots.txt of `developer.adzuna.com`:
  <https://developer.adzuna.com/robots.txt>
- S5: Adzuna API overview: <https://developer.adzuna.com/overview>
- S6: Adzuna API terms of service:
  <https://developer.adzuna.com/docs/terms_of_service>
- S7: Adzuna API, search endpoint:
  <https://developer.adzuna.com/docs/search>
- S8: robots.txt of `www.careerjet.com`:
  <https://www.careerjet.com/robots.txt>
- S9: robots.txt of `search.api.careerjet.net`:
  <https://search.api.careerjet.net/robots.txt>
- S10: Careerjet job search API: <https://www.careerjet.com/partners/api>
- S11: Careerjet API terms and conditions:
  <https://www.careerjet.com/partners/api/terms-and-conditions>
- S12: robots.txt of `www.themuse.com`: <https://www.themuse.com/robots.txt>
- S13: The Muse terms of service: <https://www.themuse.com/user/terms>
- S14: robots.txt of `www.reed.co.uk`: <https://www.reed.co.uk/robots.txt>
- S15: Reed developer page:
  <https://www.reed.co.uk/developers/jobseeker>
- S16: Reed policies page: <https://www.reed.co.uk/policies>
- S17: robots.txt of `findwork.dev`: <https://findwork.dev/robots.txt>
- S18: Findwork developer page, behind login:
  <https://findwork.dev/developers/>
- S19: Findwork terms address, answers 404: <https://findwork.dev/terms/>
- S20: robots.txt of `api.openwebninja.com`, answers 403:
  <https://api.openwebninja.com/robots.txt>
- S21: JSearch API page: <https://www.openwebninja.com/api/jsearch>
- S22: Open Web Ninja terms of use: <https://www.openwebninja.com/terms>
- S23: robots.txt of `www.whatjobs.com`:
  <https://www.whatjobs.com/robots.txt>
- S24: WhatJobs publisher program terms:
  <https://www.whatjobs.com/info/legal/publisher-program-terms/>
- S25: WhatJobs general terms:
  <https://www.whatjobs.com/info/legal/general-terms/>
- S26: robots.txt of `www.talent.com`: <https://www.talent.com/robots.txt>
- S27: Talent.com terms of service:
  <https://www.talent.com/terms-of-service>

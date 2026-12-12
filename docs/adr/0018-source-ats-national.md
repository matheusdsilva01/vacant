# ADR-018: national ATS and job platforms as sources

Status: proposed
Date: 2026-12-12

## Question

Can Vacant collect jobs from Brazilian applicant-tracking systems (ATS) and
job platforms, namely Gupy, Hire, Solides and Remotar? This ADR classifies
each product, then follows the gates of ADR-007 in order and stops at the
first that fails, product by product. It satisfies R-011 and R-012 of
`specs/005-collect-jobs/spec.md`. Every product stopped at the terms gate or
earlier, so no job list was read and no sample was counted.

For an ATS the unit of a source is a company career page, not the product.
The rule for adding a company is in the Decision, for the day a maintainer
reverses a rejection.

## Evidence

Access date: 2026-12-12. Every request was unauthenticated, used the
User-Agent of ADR-007, and was sent at least 5 seconds after the previous
one. No token or account was used (ER-009). No job list and no posting was
read, and nothing is quoted from a posting. The sites are in Portuguese; the
passages below are paraphrased in English by the author (ER-002).

### Classification

| Product | Kind | Unit of a source | Evidence |
| --- | --- | --- | --- |
| Gupy | ATS, plus a job portal | A company career page | [S3] [S4] |
| Hire | Not identified | Not known | [S12] |
| Solides | ATS, plus a job portal | A company page | [S7] [S9] |
| Remotar | Job board for remote jobs | The site | [S10] |

The portals are `portal.gupy.io` and `vagas.solides.com.br`.

Gupy sells recruitment software to companies. Its developer guide describes
a company that reads its own jobs to fill its own career page, which is the
ATS use [S4]. The portal lists the jobs of many companies in one search,
which is a job-board use. Solides sells recruitment and personnel software
and runs a job portal of its own [S7]. Remotar lists remote jobs for
visitors and links a page for companies [S10]. Whether Remotar collects
jobs from other sites, which would make it an aggregator, was not decided,
because its terms could not be read.

### Gate 1: robots.txt

| Host | Status | Effect under section 2 of ADR-007 |
| --- | --- | --- |
| `www.gupy.io` | 200 [S1] | Group `*` blocks tracking and preview URLs |
| `portal.gupy.io` | 200 [S2] | Group `*` has an empty Disallow: all open |
| `developers.gupy.io` | 200 | Group `*` allows all but login and edit paths |
| `solides.com.br` | 200 [S7] | Blocks query URLs; Crawl-delay 10 |
| `vagas.solides.com.br` | 200 [S8] | Group `*` allows all |
| `remotar.com.br` | 404 [S10] | 4xx means allowed |
| `hire.com.br` | 200, other host [S12] | The answer is from `buscaluga.com.br` |

The first gate passes for Gupy, Solides and Remotar. Solides asks for a
crawl delay of 10 seconds on its marketing host; ADR-007 already sends one
request per 5 seconds, so a Solides adapter would raise its interval to 10
seconds. For Hire, the two hosts answer with a robots.txt of an unrelated
host. The domain could not be tied to an ATS, and no request went to the
other host.

### Gate 2: terms

- **Gupy.** The page of the terms of use of the portal answers 200, but the
  response is the shell of a script-driven page: it holds the title "Terms
  of use of Gupy" and application data, and no text of the terms [S3]. The
  text needs a browser that runs scripts, which this bounded research did
  not use. The privacy notice of `www.gupy.io` has no sentence about robots
  or automated access; the only hit is about automated decisions [S13]. The
  terms are therefore unread, not allowed.
- **Solides.** The only terms page found is a service contract between
  Solides and its client company. Its clauses forbid the client from copying
  or redistributing the software and its generated data [S9]. It does not
  govern a visitor of the job portal. The portal host has no terms page
  (404), and the privacy policy lists the portal as a product but has no
  sentence about automated access [S14]. No allowing text and no forbidding
  text was found.
- **Remotar.** The pages of the terms of use and of the privacy policy answer
  200 and are linked from every page, but the response holds only the
  footer, the newsletter form and ad scripts [S11]. The text of the terms is
  not in the response.
- **Hire.** No terms page: the product was not identified.

Under the rule of this issue and R-011, terms that are unclear or unreadable
are not permission. Each product is marked rejected until a maintainer
decides otherwise. This is a reading, not legal advice.

### Gate 3: official API or feed

Gate 2 failed for every product, so the route was only mapped, not used.

- **Gupy** has a documented API, but it is not public. It needs a Bearer
  token that a company generates in the advanced settings of its own account,
  with the Jobs endpoint enabled [S4]. The guide calls it the way for a
  company to show its own jobs on its own page [S4]. Vacant would need a
  token from each company, which is a credential per source (ER-009) and
  not an open feed. The search of the portal uses an endpoint that is not in
  the documentation, and an undocumented endpoint is not an API under
  ADR-007. The documentation asks for respect of the rate limits and for
  caching [S6]; no number is given on the pages read.
- **Solides** has no public API or feed that was found: the help center has
  no result for "API", and none of three likely documentation hosts answered.
- **Remotar** was not mapped: the gate before it failed.
- **Official MCP server.** None was found for any product on the pages read.

### Fields

Only Gupy documents its fields, in the reference of the Jobs endpoint [S5].
For the other products the fields are unknown.

| Field of the model | Gupy, documented fields [S5] |
| --- | --- |
| Salary figure | `salary.startsAt` and `salary.endsAt`, numbers |
| Currency | `salary.currency`, at most 3 characters, the example is a symbol |
| Period | None: the salary has no period |
| Country | `addressCountry`, with a short code `addressCountryShortName` |
| Work model | `workplaceType`, values include remote; `remoteWorking` is old |
| Level | None as a field; only the free `roleName` |
| Contract type | `type`, such as effective, internship or freelancer |

Gupy is the best of the four, and still falls short of R-003: a salary has no
period and the currency may be a symbol, not an ISO 4217 code, so a job would
need a rule to be accepted. Two hand-written examples show this. They are made
up from the schema, not read from a posting.

```text
Example 1, accepted if the rule accepts R$ as BRL and a monthly default:
  salary:   startsAt 8000, endsAt 10000, currency "R$"
  country:  Brazil (BR)
  work:     workplaceType remote
  type:     effective (CLT)
  result:   figure and currency are present, the period is guessed

Example 2, rejected with salary-missing:
  salary:   absent
  country:  Brazil (BR)
  work:     workplaceType hybrid
  result:   no salary, so the job is rejected
```

Guessing a monthly period is not allowed by R-003. Example 1 would need a
spec change that a maintainer approves, or the job is rejected.

### Volume and personal data

Not measured, by design. Every product stopped before the job lists. No
count of salaries with a currency and a period, of remote jobs or of jobs open
to Brazil exists for these products, and none is claimed. A career page names
a recruiter in some ATS; whether the postings carry personal data was not
checked, and the adapter would drop it (ER-009).

## Options

- **Build an adapter for the Gupy portal.** Rejected: the terms are unread,
  and the only endpoint behind the search is undocumented.
- **Build an adapter that uses the Gupy API with company tokens.** Rejected:
  it needs a secret per company, and each company would have to join first.
- **Build an adapter for Solides or Remotar.** Rejected: no terms were found
  for the first and none could be read for the second, and neither shows an
  API or a feed.
- **Ask for written authorization.** For Gupy, Solides and Remotar, a
  maintainer can ask the company for permission or for the text of the terms.
  If granted, a new ADR starts from section 10 of ADR-007.
- **Do not build.** No request to the job pages and no risk.

## Decision

Do not build an adapter for any of the four products now. Each is rejected
until a maintainer decides otherwise, because its terms are unread or absent
and, for Gupy and Solides, no open API exists.

| Product | Decision | Reason |
| --- | --- | --- |
| Gupy | Do not build | Terms unread; the API needs a token per company |
| Hire | Do not build | Product not identified; a maintainer names it |
| Solides | Do not build | No terms for the portal and no public API |
| Remotar | Do not build | Terms unreadable; no feed was found |

No source was accepted, so this ADR proposes no issue to create.

**Rule for adding a company.** It applies only if a maintainer accepts an ATS
in a new ADR. A company career page is one source, and a maintainer adds it:

1. The company is named in a pull request that edits the list of companies,
   a file under `config/` that maintainers own (R-023).
2. The pull request records, for that company, the career page host, the
   result of the robots.txt gate and the terms of the ATS for that page.
3. The adapter reads only the list. It never discovers a company by itself,
   and it never reads a page of a company that is not on the list.
4. A company leaves the list in a pull request when its robots.txt blocks
   the bot, when it asks to leave, or when its page returns 404 or 410 for
   three runs in a row.

The list is kept by the maintainers. The adapter has no token and no account.

## Consequences

- **Easier.** Milestone M3 drops four sources that the terms do not open.
  Issue #83, which this issue blocks, can proceed without them. Jobs open to
  Brazil come from the sources that pass ADR-007, such as ADR-010 and
  ADR-014.
- **Harder.** The large Brazilian ATS and portals stay out of reach. A
  company that uses Gupy can still be reached through its own feed or
  repository, if it has one.
- **To watch.** The terms pages of Gupy and Remotar may become readable, or
  a maintainer may read them in a browser, and Solides may publish a portal
  terms page or a public API. Gupy may open a public jobs API. Each is a
  reason for a new ADR that supersedes this one.
- **Open point for the maintainer.** Name the product "Hire" with its URL.
  The domain hire.com.br could not be tied to an ATS.
- **Spec.** `specs/005-collect-jobs/spec.md` needs no change. This ADR edits
  no protected file.

## Checklist (ADR-007, section 10)

```text
Source:            Gupy, Hire, Solides and Remotar (none accepted)
Host(s):           portal.gupy.io, vagas.solides.com.br, remotar.com.br
Access date:       2026-12-12

Terms
[ ] Terms page found: Gupy and Remotar answer 200, text not in the response
[ ] Quote that allows or forbids automated access: none could be read
[x] Public API, feed or export exists: Gupy only, needs a token per company
[ ] No login, key form or bypass is needed: no, the Gupy API needs a token

robots.txt
[x] Fetched on the access date: 200 for Gupy and Solides, 404 for Remotar
[x] Paths needed by the adapter are allowed for "Vacant": yes where read
[x] Crawl-delay: Solides marketing host, 10 seconds

Collection
[ ] Not studied: the terms gate failed before collection

Decision
[x] Rejected until a maintainer decides: terms unread or absent
[x] How to stop the source: not applicable, no source is built
```

## Sources

Accessed 2026-12-12.

- S1: robots.txt of `www.gupy.io`: <https://www.gupy.io/robots.txt>
- S2: robots.txt of `portal.gupy.io`: <https://portal.gupy.io/robots.txt>
- S3: Gupy portal, terms of use page:
  <https://portal.gupy.io/termos-de-uso>
- S4: Gupy developer guide, external career page flow:
  <https://developers.gupy.io/docs/fluxo-de-pagina-de-carreiras>
- S5: Gupy API reference, Jobs endpoint:
  <https://developers.gupy.io/reference/findjobs>
- S6: Gupy guide to good practice in API use:
  <https://developers.gupy.io/docs/guia-de-boas-pr%C3%A1ticas-no-consumo-de-api>
- S7: robots.txt of `solides.com.br`: <https://solides.com.br/robots.txt>
- S8: robots.txt of `vagas.solides.com.br`:
  <https://vagas.solides.com.br/robots.txt>
- S9: Solides terms of use, a client service contract:
  <https://solides.com.br/termos-de-uso/>
- S10: Remotar home page and robots.txt answer:
  <https://remotar.com.br/robots.txt>
- S11: Remotar terms of use page: <https://remotar.com.br/termos-de-uso>
- S12: robots.txt answer of `hire.com.br`: <https://hire.com.br/robots.txt>
- S13: Gupy privacy notice of the site:
  <https://www.gupy.io/aviso-de-privacidade-site>
- S14: Solides privacy policy:
  <https://solides.com.br/politica-de-privacidade/>

# 004: Publish jobs to the Discord forum

> Status: v0 (draft, owner approval pending) | Date: 2026-11-30
> Protected file: changes only in a commit signed by a maintainer.
> Paths that start with `contracts/` are relative to this folder.

## 1. Why

Every accepted job reaches the community as one forum post with the same
template and a small, stable set of tags. Milestone: M2.

## 2. Requirements

### R-007 — Post template

- **Requirement:** Every post follows one template. The title is
  `[<language>][<scope>] [<level>] <area> · <languages> — <company>` and is
  at most 100 characters. The body has these fields in this order: company,
  level, area, contract, work model, salary, country and posting language,
  stack, source and date, apply link, then a short summary. The field labels
  come from the locale bundle (R-018). A job with a `language-warning`
  (R-005) shows a warning line, from the bundle, right after the stack
  field. The length of each field is bounded by R-001 of
  `specs/003-job-model/spec.md`. When the job has no apply link, the apply
  link field shows the source URL.
- **Title prefix:** `<language>` is the primary tag of the posting language
  in upper case (`EN`, `PT`). `<scope>` tells where the candidate may live:
  - an onsite or hybrid job shows its country code (`BR`);
  - a remote job open to the world shows the word from the bundle key
    `post.title.worldwide` (`Worldwide` in `en`, `Mundo` in `pt-BR`);
  - a remote job for a region shows the region name in upper case
    (`LATAM`);
  - a remote job for a list of countries shows up to three codes joined by
    `/` in the order of the job (`BR/AR/PT`), and when the list has more,
    the first three followed by `+<n>` with the number left over
    (`BR/AR/PT+2`).
  The scope is at most 12 UTF-16 code units. The prefix is never cut: only
  the company and then the languages are truncated, as ADR-005 says. The
  body line "country and posting language" shows the same two tokens, in
  the form `<scope> / <language>`.
- **Salary line:** a `fixed` salary shows the currency, the amount and the
  period (`USD 50.00 / hour`); a `range` shows the currency, the minimum, a
  hyphen, the maximum and the period (`BRL 9000.00 - 12000.00 / month`);
  a salary of kind `none` shows the text of the bundle key
  `post.salary.none` (`Not informed` in `en`; the `pt-BR` text lives only in
  its bundle, ER-002). The line is always present, so the field order never
  changes.
- **Acceptance:**
  - Given any accepted job, then a golden test shows the same structure, a
    title of at most 100 characters and a body inside the limit that
    ADR-005 records for Discord.
  - Given an onsite job in Brazil written in Portuguese, then the title is
    `[PT][BR] [junior] backend · Go, Python — Acme`.
  - Given a remote job open to the world written in English, then the title
    is `[EN][Worldwide] [senior] frontend · TypeScript — Globex`.
  - Given a remote job for Brazil, Argentina, Portugal, Chile and Peru, then
    the prefix is `[ES][BR/AR/PT+2]`, when the posting is in Spanish.
  - Given a company name that makes the title pass 100 characters, then the
    prefix, the level and the area stay whole.
  - Given a `fixed` salary, then the golden body has the line
    `Salary: USD 50.00 / hour`. Given a `range`, then it has
    `Salary: BRL 9000.00 - 12000.00 / month`. Given a salary of kind `none`
    with `en`, then it has `Salary: Not informed`, and with `pt-BR` it has
    the salary label and the text of `post.salary.none` of that bundle.

### R-008 — Forum tags

- **Requirement:** A forum channel allows at most 20 tags and a post at most
  5. Vacant uses 20: 14 areas, 3 work models and 3 contract types
  (`employee`, `contractor`, `internship`), so no slot is free. The level
  lives in the title. The bot creates missing tags idempotently and never
  deletes a tag that has posts. The sync never deletes any tag: it keeps and
  reports every tag outside the 20, and when the 20 plus the kept tags would
  pass 20 it fails before changing anything and names the extra tags.
- **Old contract tags:** A forum set up before the contract types changed
  can hold tags named `CLT` and `PJ`. They are extra tags like any other:
  the sync keeps them, never applies them to a post and never deletes them.
  Because they take two slots, setup fails and names them, and a maintainer
  removes them by hand before running setup again.
- **Acceptance:**
  - Given an empty forum, when `/vacant setup` runs twice, then the forum
    has exactly 20 tags. Given a job, then its post has at most 4 tags.
  - Given a forum with the 19 tags of the old catalog, when setup runs,
    then it changes nothing and names the tags `CLT` and `PJ`. Given the
    same forum after a maintainer removed those two, when setup runs, then
    the forum has exactly 20 tags.

### R-037 — Notification roles

- **Requirement:** The forum may have one notification role per area (14)
  and one per level (6), 20 roles at most. A maintainer creates and edits
  the roles; the bot never creates, edits or deletes a role and needs no
  permission to manage roles. A role is optional: a role whose id is not
  configured (R-016) does not exist for the bot. A post mentions the role of
  its area and the role of its level when their ids are configured, in one
  line at the start of the body, before the first field. The message sets
  `allowed_mentions` to exactly the roles it mentions and sets the other
  parse kinds (users, `@everyone`, `@here`) to none, and the bot never
  parses a mention from the text of a source. A post with no configured role
  has no mention line and an empty `allowed_mentions`.
- **Acceptance:**
  - Given the roles of `backend` and `senior`, when a backend senior job is
    published, then the body starts with the mention of both roles and
    `allowed_mentions` lists exactly those two role ids.
  - Given only the role of `backend`, then the post mentions that role and
    `allowed_mentions` lists exactly it.
  - Given no configured role, then the post has no mention line and
    `allowed_mentions` is empty.
  - Given a company name or a summary that holds `@everyone` or a role
    mention, then nobody is pinged, because `allowed_mentions` lists only
    the configured roles of the job.
  - Given any run, then the bot makes no request that creates, edits or
    deletes a role.

### R-038 — Publication order of a run

- **Requirement:** When a collection run yields several new jobs, they are
  published by salary kind: every `fixed` salary first, then every `range`,
  then every salary of kind `none`. Inside a kind, jobs keep the order in
  which the run yielded them.
- **Acceptance:** Given a run that yields, in this order, a job with no
  salary, a range, a fixed salary, a second fixed salary and a second range,
  then the posts are created in this order: the first fixed, the second
  fixed, the first range, the second range, the job with no salary.

### R-040 — The post of a job that is gone

- **Requirement:** When a job becomes gone (R-039 of
  `specs/005-collect-jobs/spec.md`) and has a post, the bot does the one
  action its source declared. A post of a job that is not gone is never
  touched, and an action never pings: every edit sets `allowed_mentions` to
  none, whatever roles are configured (R-037).
- **Action close:** in this order, (1) edit the title, (2) edit the body,
  (3) close and lock the post.
  - The title is the title of R-007 with the bundle marker and a space in
    front of it. The marker is the key `post.title.closed`: `[Closed]` in
    `en` and `[Encerrada]` in `pt-BR`. The marker is at most 12 UTF-16 code
    units, so the marker and its space take at most 13 of the 100 units of
    the title, and the rest of the template gets 87. When the title does not
    fit, the end is cut by the rule of ADR-005: first the company, then the
    languages. The marker, the prefix, the level and the area are never cut.
  - The body is rendered again from the stored job, with one line at its
    start from the key `post.notice.gone` that says the job is no longer
    available (`This job is no longer available.` in `en`; the `pt-BR` text
    lives only in its bundle, ER-002). The notice is at most 100 units. The
    rest of the body, its limit of 2000 and its truncation rules are those of
    ADR-005, and the apply link is never cut.
  - The order in the body of a closed post is: the notice line, then the
    role mention line of R-037 when the job has one, then the first field.
  - Close and lock is one request that sets the post archived and locked.
- **Action delete:** the post is deleted.
- **After the action:** in both actions the job stays stored as gone (R-039
  of `specs/005-collect-jobs/spec.md`) and is never published again. The
  job stores the state of its action: `pending`, `done` or `given-up`, and
  the number of attempts.
- **Permission:** every step of both actions needs the Manage Threads
  permission of the forum: editing a post that is already closed and locked,
  closing and locking it, and deleting it. `/vacant setup` reports Manage
  Threads as missing, like every other missing permission, and changes
  nothing (see `command.setup.missing` of the bundles).
- **Failure:** a missing permission or a Discord error does not stop the
  run, and no other job or source stops. The job stays gone and its action
  stays `pending`. Each later run of the source of the job tries the pending
  action again, once per run, until the action has failed 5 times in all
  (the first try included); then the state is `given-up`, the job stays gone
  and the bot tries no more. A step that already finished is not repeated:
  after a failure at step 3 the retry does not edit again. A Discord answer
  that says the post no longer exists makes the action `done`. Every failure
  is logged at level warn (level error for the last one) with the
  fingerprint, the source name, the thread id, the step and the Discord
  status and error code; the log holds no token, no text of the posting and
  no data of a person. A failed action is counted apart from the failures of
  the source and never triggers its backoff.
- **Acceptance:**
  - Given a gone job with a post and the action close, when the run
    handles it, then the post is edited (title, then body), then closed and
    locked, and the job is stored as gone with the action `done`.
  - Given the title `[EN][Worldwide] [senior] frontend · TypeScript —
    Globex` in `en`, then the new title is `[Closed] [EN][Worldwide]
    [senior] frontend · TypeScript — Globex`. Given the title `[PT][BR]
    [junior] backend · Go, Python — Acme` in `pt-BR`, then it is
    `[Encerrada] [PT][BR] [junior] backend · Go, Python — Acme`.
  - Given a company of 59 characters, `Global Exchange of Industrial
    Software Engineering Partners`, in the first job above, in `en`, then
    the new title is `[Closed] [EN][Worldwide] [senior] frontend ·
    TypeScript — Global Exchange of Industrial Software En…`, exactly 100
    units, with the marker, the prefix, the level, the area and the
    languages whole.
  - Given any gone job with the action close, then the body starts with the
    notice line, the golden body is at most 2000 units and its apply link is
    whole.
  - Given a gone job with the action close whose post had a role mention
    line, then the body starts with the notice line, the mention line comes
    second and the first field comes third, and nobody is pinged.
  - Given any edit of a post, then the request sets `allowed_mentions` to
    none, with or without configured roles.
  - Given a gone job with the action delete, then the post is deleted, and
    the job is stored as gone and is not published again.
  - Given a job that is not gone, then no request edits, closes, locks or
    deletes its post.
  - Given a bot without Manage Threads, then `/vacant setup` names the
    permission as missing and changes nothing. Given the same bot at run
    time, when a job is gone, then the run goes on, the job stays gone, the
    action stays `pending` and the log names the failure.
  - Given a Discord error at step 3 of close, then the run continues, the
    next run does not edit again and tries step 3, and the log has no
    token and no text of the posting.
  - Given an action that failed 5 times, then its state is `given-up`, the
    sixth run makes no request, and the job is still gone.

### R-015 — Command permissions

- **Requirement:** Administrative commands (`/vacant ...`) are limited to the
  members who have the Administrator permission in the guild. The owner of
  the guild counts as an administrator. Any administrator can run
  `/vacant setup`. The limit needs no configured role id and no gateway
  intent.
- **Registration:** The bot registers `/vacant` with
  `default_member_permissions` set to the Administrator bit (`"8"`), so by
  default Discord offers the command only to administrators. The
  administrators of a guild can change who sees a command in the settings
  of the guild, so the registration is not what guards the command.
- **Check in the bot:** The check in the bot guards the command. Each
  interaction of a command in a guild carries the permissions of the
  invoking member in `member.permissions`, computed by Discord with the
  overwrites of the channel; Discord gives the owner and every member with
  Administrator all permissions. The bot runs the command only when that
  set holds the Administrator bit. Otherwise, and when the interaction has
  no member, it answers with the text of the bundle key `command.refused`
  (R-018) and changes nothing.
- **Acceptance:**
  - Given the registration of `/vacant`, then its
    `default_member_permissions` is `"8"`.
  - Given a member whose permissions hold the Administrator bit, when the
    member runs `/vacant setup`, then the command runs.
  - Given the owner of the guild, when the owner runs `/vacant setup`, then
    the command runs.
  - Given a member without the Administrator permission, then the command
    answers with the text of `command.refused` and changes nothing, even
    when the settings of the guild let that member see the command.
  - Given an interaction with no member, then the command answers with the
    text of `command.refused` and changes nothing.
  - Given a bot that identifies with no gateway intent and a configuration
    with no role id, when an administrator runs `/vacant setup`, then the
    command runs, and when another member runs it, then it is refused.

### R-018 — Messages and locales

- **Requirement:** User-facing text lives in bundles under
  `contracts/messages/` (`pt-BR` default, `en`). Repository text stays
  English (ER-002).
- **Acceptance:** Given the bundles, then a parity test fails when a key is
  missing in one locale. A scan for accented letters finds hits only in the
  bundles. Given the keys `post.title.closed` and `post.notice.gone`, then
  the parity test fails when the marker has more than 12 UTF-16 code units
  or the notice has more than 100.

## 3. Decisions

- Q4 (2026-11-30): repository text is English; the bot speaks pt-BR, and the
  bundles are ready for English and Spanish (R-018).

## 4. Decisions as ADRs

- ADR-004: Discord library or none.
- ADR-005: forum tags and post limits (verified against Discord's
  documentation).

## 5. Contracts

- `contracts/messages/`: the locale bundles (`pt-BR` default, `en`; room
  for `es`). Accented text lives only here.

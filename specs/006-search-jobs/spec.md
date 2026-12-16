# 006: Search jobs with a command

> Status: v0 (draft, owner approval pending) | Date: 2026-11-30
> Protected file: changes only in a commit signed by a maintainer.
> Paths that start with `contracts/` are relative to this folder.

## 1. Why

A member finds jobs with one command instead of scrolling the forum.
Milestone: M4.

## 2. Requirements

### R-014 — Search command

- **Requirement:** `/jobs search` filters by area, level, work model,
  contract, programming language, currency, country, minimum salary and
  keyword. Results are ephemeral, limited to ten per page, and link to the
  forum posts. They are sorted by three keys in this order: priority
  languages first, then the salary kind (`fixed`, then `range`, then
  `none`), then newest first. A job that is gone (R-039 of
  `specs/005-collect-jobs/spec.md`) is never returned, whatever the filters.
  A per-user cooldown applies.
- **Names:** the command follows the locale recorded by `/vacant setup`,
  like every command (R-018 of `specs/004-publish-jobs/spec.md`): it is
  `/jobs search` in `en`, and without a record, and `/vagas buscar` in
  `pt-BR`. The names and the descriptions of its options come from the
  bundles of the same locale. The rest of this spec names it by its `en`
  name.
- **Acceptance:**
  - Given stored jobs, when a member searches with two filters, then only
    matching jobs return, in the documented order.
  - Given three jobs that all match, A with no priority language and a fixed
    salary, B with a priority language and no salary, C with a priority
    language and a fixed salary, then the results are C, B, A.
  - Given two matching jobs with the same priority and a `range` salary, the
    second newer, then the newer comes first. Given a job with a `range`
    and one with a `fixed` salary, both with a priority language and the
    range newer, then the fixed one comes first.
  - Given a gone job that matches every filter of a search, and an open job
    that matches too, then only the open job is returned.
  - Given a record in `pt-BR`, then the command is registered as `vagas`
    with the subcommand `buscar`. Given a record in `en`, or no record,
    then it is `jobs` with the subcommand `search`. In both, the names and
    the descriptions of the options are the texts of their keys in the
    bundle of that locale.
  - Given a record in `pt-BR` and a member whose client is in English, then
    the command is `/vagas buscar` and the results come from the `pt-BR`
    bundle.

## 3. Contracts

None yet.

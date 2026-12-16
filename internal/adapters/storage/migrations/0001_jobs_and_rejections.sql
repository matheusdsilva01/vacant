-- Jobs, fingerprints, forum thread ids and rejections (R-013, ADR-006).
-- Only structured fields, a short excerpt and the source link are kept: no
-- column holds the full text of a posting. Times are unix seconds passed in
-- from the injected clock; nothing here reads the clock.

CREATE TABLE job (
    fingerprint     TEXT PRIMARY KEY,
    title           TEXT NOT NULL,
    company         TEXT NOT NULL,
    source_name     TEXT NOT NULL,
    source_url      TEXT NOT NULL,
    apply_link      TEXT NOT NULL DEFAULT '',
    summary         TEXT NOT NULL DEFAULT '' CHECK (length(summary) <= 300),
    contract_type   TEXT NOT NULL,
    work_model      TEXT NOT NULL,
    area            TEXT NOT NULL,
    level           TEXT NOT NULL,
    salary_kind     TEXT NOT NULL CHECK (salary_kind IN ('fixed', 'range', 'none')),
    salary_currency TEXT,
    salary_min      INTEGER,
    salary_max      INTEGER,
    salary_period   TEXT CHECK (salary_period IN ('hour', 'month', 'year')),
    country         TEXT,
    remote_scope    TEXT CHECK (remote_scope IN ('worldwide', 'region', 'countries')),
    remote_region   TEXT,
    remote_countries TEXT,
    language        TEXT NOT NULL,
    stack_languages TEXT NOT NULL DEFAULT '',
    published_at    INTEGER NOT NULL,
    state           TEXT NOT NULL CHECK (state IN ('pending', 'published')),
    thread_id       TEXT UNIQUE,
    CHECK ((state = 'published') = (thread_id IS NOT NULL)),
    CHECK (
        (salary_kind = 'none'
            AND salary_currency IS NULL AND salary_min IS NULL
            AND salary_max IS NULL AND salary_period IS NULL)
        OR (salary_kind = 'fixed'
            AND salary_currency IS NOT NULL AND salary_period IS NOT NULL
            AND salary_min IS NOT NULL AND salary_max IS NOT NULL
            AND salary_max = salary_min)
        OR (salary_kind = 'range'
            AND salary_currency IS NOT NULL AND salary_period IS NOT NULL
            AND salary_min IS NOT NULL AND salary_max IS NOT NULL
            AND salary_max > salary_min)
    ),
    CHECK (
        (country IS NOT NULL AND remote_scope IS NULL
            AND remote_region IS NULL AND remote_countries IS NULL)
        OR (country IS NULL AND remote_scope IS 'worldwide'
            AND remote_region IS NULL AND remote_countries IS NULL)
        OR (country IS NULL AND remote_scope IS 'region'
            AND remote_region IS NOT NULL AND remote_countries IS NULL)
        OR (country IS NULL AND remote_scope IS 'countries'
            AND remote_region IS NULL AND remote_countries IS NOT NULL)
    )
);

CREATE TABLE rejection (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    source_name TEXT NOT NULL,
    source_url  TEXT NOT NULL,
    reason      TEXT NOT NULL CHECK (reason <> ''),
    rejected_at INTEGER NOT NULL
);

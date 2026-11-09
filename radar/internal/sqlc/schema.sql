CREATE TABLE IF NOT EXISTS "roblox_charts_run" (
    id         BIGINT      NOT NULL PRIMARY KEY,
    event_id   TEXT        NOT NULL,
    event_ts   TIMESTAMPTZ NOT NULL,
    session_id TEXT        NOT NULL,
    completed  BOOLEAN     NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS "roblox_charts_sort" (
    id                BIGINT  NOT NULL PRIMARY KEY,
    run_id            BIGINT  NOT NULL,

    sort_id           TEXT    NOT NULL,
    sort_display_name TEXT    NOT NULL,
    completed         BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_charts_sort_idx" ON "roblox_charts_sort" (run_id, sort_id);

CREATE TABLE IF NOT EXISTS "roblox_charts_game" (
    id               BIGINT      NOT NULL PRIMARY KEY,
    run_id           BIGINT      NOT NULL,

    universe_id      BIGINT      NOT NULL,
    name             TEXT        NOT NULL,
    playing          BIGINT      NOT NULL,
    total_up_votes   BIGINT      NOT NULL,
    total_down_votes BIGINT      NOT NULL,
    genre            TEXT        NOT NULL,
    genre_l1         TEXT        NOT NULL,
    genre_l2         TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_charts_game_idx" ON "roblox_charts_game" (run_id, universe_id);

CREATE TABLE IF NOT EXISTS "roblox_charts_sort_game" (
    run_id  BIGINT NOT NULL,
    sort_id BIGINT NOT NULL,
    game_id BIGINT NOT NULL,
    PRIMARY KEY(run_id, sort_id, game_id)
);

CREATE TABLE IF NOT EXISTS "roblox_watched_run" (
    id         BIGINT      NOT NULL PRIMARY KEY,
    event_id   TEXT        NOT NULL,
    event_ts   TIMESTAMPTZ NOT NULL,
    completed  BOOLEAN     NOT NULL DEFAULT FALSE
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_watched_run_idx" ON "roblox_watched_run" (event_id);

CREATE TABLE IF NOT EXISTS "roblox_watched_game" (
    id          BIGINT  NOT NULL PRIMARY KEY,
    universe_id BIGINT  NOT NULL,
    disabled    BOOLEAN NOT NULL DEFAULT FALSE,
    deployed    BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_watched_game_idx" ON "roblox_watched_game" (universe_id);

CREATE TABLE IF NOT EXISTS "roblox_watched_game_snapshot" (
    id     BIGINT NOT NULL PRIMARY KEY,
    run_id BIGINT NOT NULL,

    universe_id        BIGINT NOT NULL,
    name               TEXT   NOT NULL,
    playing            BIGINT NOT NULL,
    visits             BIGINT NOT NULL,
    total_up_votes     BIGINT NOT NULL,
    total_down_votes   BIGINT NOT NULL,
    favorited_count    BIGINT NOT NULL,
    genre              TEXT   NOT NULL,
    genre_l1           TEXT   NOT NULL,
    genre_l2           TEXT   NOT NULL,
    canonical_url_path TEXT   NOT NULL,

    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_watched_game_snapshot_idx" ON "roblox_watched_game_snapshot" (run_id, universe_id);
CREATE INDEX IF NOT EXISTS "roblox_watched_game_snapshot_universe_id_idx" ON "roblox_watched_game_snapshot" (universe_id);

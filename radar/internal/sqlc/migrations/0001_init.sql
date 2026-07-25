-- +goose Up
CREATE TABLE IF NOT EXISTS "roblox_charts_run" (
    id         TEXT NOT NULL PRIMARY KEY,
    event_id   TEXT NOT NULL,
    event_ts   TEXT NOT NULL,
    session_id TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS "roblox_charts_sort" (
    id                TEXT   NOT NULL PRIMARY KEY,
    run_id            TEXT   NOT NULL,

    sort_id           TEXT   NOT NULL,
    sort_display_name TEXT   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_charts_sort_idx" ON "roblox_charts_sort" (run_id, sort_id);

CREATE TABLE IF NOT EXISTS "roblox_charts_game" (
    id               TEXT   NOT NULL PRIMARY KEY,
    run_id           TEXT   NOT NULL,

    universe_id      BIGINT NOT NULL,
    name             TEXT   NOT NULL,
    playing          BIGINT NOT NULL,
    total_up_votes   BIGINT NOT NULL,
    total_down_votes BIGINT NOT NULL,
    gerne            TEXT   NOT NULL,
    gerne_l1         TEXT   NOT NULL,
    gerne_l2         TEXT   NOT NULL,
    created_at       TEXT   NOT NULL,
    updated_at       TEXT   NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS "roblox_charts_game_idx" ON "roblox_charts_game" (run_id, universe_id);

CREATE TABLE IF NOT EXISTS "roblox_charts_sort_game" (
    run_id  TEXT NOT NULL,
    sort_id TEXT NOT NULL,
    game_id TEXT NOT NULL,
    PRIMARY KEY(run_id, sort_id, game_id)
);

-- +goose Down
DROP TABLE IF EXISTS "roblox_charts_sort_game";
DROP INDEX IF EXISTS "roblox_charts_game_idx";
DROP TABLE IF EXISTS "roblox_charts_game";
DROP INDEX IF EXISTS "roblox_charts_sort_idx";
DROP TABLE IF EXISTS "roblox_charts_sort";
DROP TABLE IF EXISTS "roblox_charts_run";

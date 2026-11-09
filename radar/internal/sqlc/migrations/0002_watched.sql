-- +goose up
CREATE TABLE IF NOT EXISTS "roblox_watched_run" (
    id         BIGINT      NOT NULL PRIMARY KEY,
    event_id   TEXT        NOT NULL,
    event_ts   TIMESTAMPTZ NOT NULL
);

DROP INDEX IF EXISTS "roblox_game_idx";
ALTER TABLE "roblox_game" RENAME TO "roblox_watched_game_snapshot";
CREATE UNIQUE INDEX IF NOT EXISTS "roblox_watched_game_snapshot_idx" ON "roblox_watched_game_snapshot" (run_id, universe_id);

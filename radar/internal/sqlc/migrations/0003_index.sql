-- +goose up
CREATE UNIQUE INDEX IF NOT EXISTS "roblox_watched_run_idx" ON "roblox_watched_run" (event_id);

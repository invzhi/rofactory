-- +goose up
CREATE INDEX IF NOT EXISTS "roblox_watched_game_snapshot_universe_id_idx" ON "roblox_watched_game_snapshot" (universe_id);

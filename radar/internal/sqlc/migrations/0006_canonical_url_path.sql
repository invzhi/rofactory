-- +goose up
ALTER TABLE "roblox_watched_game_snapshot"
ADD COLUMN canonical_url_path TEXT NOT NULL DEFAULT '';

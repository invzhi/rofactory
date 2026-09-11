-- +goose up
ALTER TABLE "roblox_watched_game_snapshot"
ADD COLUMN visits BIGINT NOT NULL DEFAULT 0;

-- +goose up
ALTER TABLE "roblox_watched_game_snapshot"
ADD COLUMN favorited_count BIGINT NOT NULL DEFAULT 0;

-- +goose up
ALTER TABLE "roblox_watched_game"
ADD COLUMN disabled BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE "roblox_watched_game"
SET disabled = FALSE;

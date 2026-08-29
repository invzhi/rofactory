-- +goose up
ALTER TABLE "roblox_watched_game"
ADD COLUMN deployed BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE "roblox_watched_game"
SET deployed = FALSE;

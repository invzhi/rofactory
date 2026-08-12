-- +goose up
ALTER TABLE "roblox_watched_run"
ADD COLUMN completed BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE "roblox_watched_run"
SET completed = TRUE;

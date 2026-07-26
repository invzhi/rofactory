-- +goose Up
ALTER TABLE "roblox_charts_run"
ADD COLUMN completed BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE "roblox_charts_sort"
ADD COLUMN completed BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE "roblox_charts_run"
SET completed = TRUE;

UPDATE "roblox_charts_sort"
SET completed = TRUE;

-- +goose Down
ALTER TABLE "roblox_charts_sort"
DROP COLUMN completed;

ALTER TABLE "roblox_charts_run"
DROP COLUMN completed;

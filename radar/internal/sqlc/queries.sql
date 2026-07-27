-- name: CreateRobloxChartsRun :one
INSERT INTO "roblox_charts_run" (id, event_id, event_ts, session_id)
VALUES (?, ?, ?, ?) RETURNING *;

-- name: CreateRobloxChartsSort :one
INSERT INTO "roblox_charts_sort" (id, run_id, sort_id, sort_display_name)
VALUES (?, ?, ?, ?) RETURNING *;

-- name: CreateRobloxChartsGame :one
INSERT INTO "roblox_charts_game" (
    id,
    run_id,
    universe_id,
    name,
    playing,
    total_up_votes,
    total_down_votes,
    gerne,
    gerne_l1,
    gerne_l2,
    created_at,
    updated_at
)
VALUES (
    ?,
    ?,
    ?,
    ?,
    ?,
    ?,
    ?,
    ?,
    ?,
    ?,
    ?,
    ?
) RETURNING *;

-- name: CreateRobloxChartsSortGame :exec
INSERT INTO "roblox_charts_sort_game" (run_id, sort_id, game_id)
VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;

-- name: GetRobloxChartsGame :one
SELECT *
FROM "roblox_charts_game"
WHERE run_id = ? AND universe_id = ?;

-- name: CompleteRobloxChartsSort :exec
UPDATE "roblox_charts_sort"
SET completed = true
WHERE id = ?;

-- name: GetRobloxChartsSorts :many
SELECT *
FROM "roblox_charts_sort"
WHERE run_id = ?;

-- name: CompleteRobloxChartsRun :execrows
UPDATE "roblox_charts_run"
SET completed = true
WHERE id = ? AND completed = false;

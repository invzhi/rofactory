-- name: CreateRobloxChartsRun :one
INSERT INTO "roblox_charts_run" (id, event_id, event_ts, session_id)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: CreateRobloxChartsSort :one
INSERT INTO "roblox_charts_sort" (id, run_id, sort_id, sort_display_name)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: CreateRobloxChartsGame :one
INSERT INTO "roblox_charts_game" (
    id,
    run_id,
    universe_id,
    name,
    playing,
    total_up_votes,
    total_down_votes,
    genre,
    genre_l1,
    genre_l2,
    created_at,
    updated_at
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12
) ON CONFLICT (run_id, universe_id) DO UPDATE
SET universe_id = EXCLUDED.universe_id
RETURNING *;

-- name: CreateRobloxChartsSortGame :exec
INSERT INTO "roblox_charts_sort_game" (run_id, sort_id, game_id)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: CreateRobloxWatchedRun :one
INSERT INTO "roblox_watched_run" (id, event_id, event_ts)
VALUES ($1, $2, $3) RETURNING *;

-- name: CreateRobloxWatchedGame :execrows
INSERT INTO "roblox_watched_game" (id, universe_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: CreateRobloxWatchedGameSnapshot :one
INSERT INTO "roblox_watched_game_snapshot" (
    id,
    run_id,
    universe_id,
    name,
    playing,
    visits,
    total_up_votes,
    total_down_votes,
    favorited_count,
    genre,
    genre_l1,
    genre_l2,
    canonical_url_path,
    created_at,
    updated_at
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13,
    $14,
    $15
) RETURNING *;

-- name: GetRobloxChartsGame :one
SELECT *
FROM "roblox_charts_game"
WHERE run_id = $1 AND universe_id = $2;

-- name: GetRobloxChartsGamesInRun :many
SELECT *
FROM "roblox_charts_game"
WHERE run_id = $1;

-- name: GetRobloxChartsGames :many
SELECT *
FROM "roblox_charts_game"
WHERE run_id = $1 AND universe_id = ANY(sqlc.slice(universe_ids));

-- name: GetRobloxChartsRun :one
SELECT *
FROM "roblox_charts_run"
WHERE id = $1;

-- name: CompleteRobloxChartsSort :exec
UPDATE "roblox_charts_sort"
SET completed = true
WHERE id = $1;

-- name: GetRobloxChartsSorts :many
SELECT *
FROM "roblox_charts_sort"
WHERE run_id = $1;

-- name: CompleteRobloxChartsRun :execrows
UPDATE "roblox_charts_run"
SET completed = true
WHERE id = $1 AND completed = false;

-- name: GetRecentRobloxChartsRuns :many
SELECT *
FROM "roblox_charts_run"
WHERE id < sqlc.arg(until_id) AND event_ts >= sqlc.arg(since_event_ts) AND completed = true
ORDER BY id DESC;

-- name: GetRobloxChartsGameUniverseIDsInRuns :many
SELECT DISTINCT universe_id
FROM "roblox_charts_game"
WHERE run_id = ANY(sqlc.slice(run_ids));

-- name: GetRobloxChartsGameSorts :many
SELECT roblox_charts_sort.*
FROM "roblox_charts_sort_game"
JOIN "roblox_charts_sort" ON roblox_charts_sort_game.sort_id = roblox_charts_sort.id
WHERE roblox_charts_sort_game.run_id = $1 AND roblox_charts_sort_game.game_id = $2;

-- name: GetRobloxChartsGameSortDisplayNames :many
SELECT DISTINCT roblox_charts_sort.sort_display_name
FROM "roblox_charts_sort_game"
JOIN "roblox_charts_sort" ON roblox_charts_sort_game.sort_id = roblox_charts_sort.id
JOIN "roblox_charts_game" ON roblox_charts_sort_game.game_id = roblox_charts_game.id
WHERE roblox_charts_game.universe_id = $1;

-- name: DisableRobloxWatchedGame :execrows
UPDATE "roblox_watched_game"
SET disabled = true
WHERE universe_id = ANY(sqlc.slice(universe_ids));

-- name: GetRobloxWatchedGames :many
SELECT *
FROM "roblox_watched_game"
WHERE disabled = false
ORDER BY id ASC;

-- name: GetAllRobloxWatchedGames :many
SELECT *
FROM "roblox_watched_game"
ORDER BY id ASC;

-- name: CompleteRobloxWatchedRun :one
UPDATE "roblox_watched_run"
SET completed = true
WHERE id = $1
RETURNING *;

-- name: GetRobloxWatchedRun :one
SELECT *
FROM "roblox_watched_run"
WHERE event_id = $1;

-- name: GetRobloxWatchedGameSnapshotsInRun :many
SELECT *
FROM "roblox_watched_game_snapshot"
WHERE run_id = $1;

-- name: GetRobloxWatchedGameSnapshotInLatestRun :one
SELECT *
FROM "roblox_watched_game_snapshot"
WHERE run_id = (
    SELECT id
    FROM "roblox_watched_run"
    WHERE completed = TRUE
    ORDER BY id DESC LIMIT 1
) AND universe_id = $1;

-- name: SearchRobloxWatchedGameSnapshotsInLatestRun :many
SELECT *
FROM "roblox_watched_game_snapshot"
WHERE run_id = (
    SELECT id
    FROM "roblox_watched_run"
    WHERE completed = TRUE
    ORDER BY id DESC LIMIT 1
) AND name ILIKE $1;

-- name: GetRobloxWatchedGameUpdateHistory :many
SELECT DISTINCT updated_at
FROM "roblox_watched_game_snapshot"
WHERE universe_id = $1
ORDER BY updated_at DESC
LIMIT $2;

-- name: UpdateRobloxWatchedGameToDeployed :execrows
UPDATE "roblox_watched_game"
SET deployed = true
WHERE universe_id = $1;

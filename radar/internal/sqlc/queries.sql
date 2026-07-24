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
VALUES (?, ?, ?);

-- name: GetRobloxChartsGame :one
SELECT *
FROM "roblox_charts_game"
WHERE run_id = ? AND universe_id = ?;

---- name: CreateUser :one
--INSERT INTO "user" (id, email, name)
--VALUES (?, ?, ?) RETURNING *;
--
---- name: GetUser :one
--SELECT *
--FROM "user"
--WHERE email = ?;
--
---- name: CreateQuestionSet :one
--INSERT INTO "question_set" (id, name)
--VALUES (?, ?) RETURNING *;
--
---- name: UpdateQuestionSet :exec
--UPDATE "question_set"
--SET name = ?
--WHERE id = ?;
--
---- name: GetQuestionSetList :many
--SELECT *
--FROM "question_set"
--ORDER BY id DESC;
--
---- name: GetQuestionSet :one
--SELECT *
--FROM "question_set"
--WHERE id = ?;
--
---- name: CreateQuestion :exec
--INSERT INTO "question" (id, question_set_id, question_set_order_id, title, text)
--VALUES (?, ?, ?, ?, ?);
--
---- name: UpdateQuestion :exec
--UPDATE "question"
--SET revision = revision+1, updated_at = CURRENT_TIMESTAMP, title = ?, text = ?
--WHERE id = ?;
--
---- name: GetQuestionList :many
--SELECT *
--FROM "question"
--WHERE question_set_id = ?
--ORDER BY question_set_order_id ASC;
--
---- name: GetQuestion :one
--SELECT *
--FROM "question"
--WHERE id = ?;
--
---- name: CreateArchivedQuestion :exec
--INSERT INTO "archived_question" (id, revision, created_at, updated_at, question_set_id, question_set_order_id, title, text)
--VALUES (?, ?, ?, ?, ?, ?, ?, ?);
--
---- name: GetArchivedQuestion :one
--SELECT *
--FROM "archived_question"
--WHERE id = ? AND revision = ?;
--
---- name: CreateStockResearch :one
--INSERT INTO "stock_research" (id, ticker)
--VALUES (?, ?) RETURNING *;
--
---- name: GetStockResearch :one
--SELECT *
--FROM "stock_research"
--WHERE id = ?;
--
---- name: CreateStockResearchAnswer :one
--INSERT INTO "stock_research_answer" (id, stock_research_id, question_set_id, question_set_order_id, question_id, question_revision, title, question_text, status)
--VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING *;
--
---- name: UpdateStockResearchAnswer :exec
--UPDATE "stock_research_answer"
--SET text = ?, status = ?
--WHERE id = ?;
--
---- name: UpdateStockResearchAnswerStatus :exec
--UPDATE "stock_research_answer"
--SET status = ?
--WHERE id = ?;
--
---- name: GetStockResearchAnswer :one
--SELECT *
--FROM "stock_research_answer"
--WHERE id = ?
--

-- Model SQL
-- Reference documentation: https://docs.rilldata.com/developers/build/models

SELECT universe_id, name
FROM roblox_watched_game_snapshot
WHERE run_id IN (SELECT id FROM roblox_watched_run WHERE completed = TRUE ORDER BY id DESC LIMIT 1)

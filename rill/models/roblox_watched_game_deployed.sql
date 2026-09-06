-- Model SQL
-- Reference documentation: https://docs.rilldata.com/developers/build/models

SELECT snapshot.*, run.event_ts
FROM roblox_watched_game_snapshot AS snapshot
JOIN roblox_watched_run AS run ON run.id = snapshot.run_id
WHERE snapshot.universe_id IN (
  SELECT universe_id
  FROM roblox_watched_game
  WHERE deployed = TRUE
)

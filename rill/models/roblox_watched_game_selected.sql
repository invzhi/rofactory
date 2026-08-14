-- Model SQL
-- Reference documentation: https://docs.rilldata.com/developers/build/models

SELECT snapshot.*, run.event_ts
FROM roblox_watched_game_snapshot AS snapshot
JOIN roblox_watched_run AS run ON run.id = snapshot.run_id
WHERE snapshot.universe_id IN (
  SELECT universe_id
  FROM roblox_watched_game_snapshot
  WHERE
    run_id = (SELECT id FROM roblox_watched_run WHERE completed = TRUE ORDER BY id DESC LIMIT 1) AND
    playing > 500 AND
    total_up_votes / (total_up_votes + total_down_votes) > 0.85 AND
    created_at > date_add(current_date, INTERVAL '-2 months')
)

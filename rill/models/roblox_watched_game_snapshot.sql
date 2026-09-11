-- Model SQL
-- Reference documentation: https://docs.rilldata.com/developers/build/models

SELECT
  *,
  visits - LAG(visits) OVER (PARTITION BY universe_id ORDER BY run_id) AS visited,
  total_up_votes - LAG(total_up_votes) OVER (PARTITION BY universe_id ORDER BY run_id) AS up_votes,
  total_down_votes - LAG(total_down_votes) OVER (PARTITION BY universe_id ORDER BY run_id) AS down_votes,
  favorited_count - LAG(favorited_count) OVER (PARTITION BY universe_id ORDER BY run_id) AS favorited
FROM sqlite_scan('radar/db.sqlite3', 'roblox_watched_game_snapshot')

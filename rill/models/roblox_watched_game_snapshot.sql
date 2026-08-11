-- Model SQL
-- Reference documentation: https://docs.rilldata.com/developers/build/models

SELECT *
FROM sqlite_scan('radar/db.sqlite3', 'roblox_watched_game_snapshot')

package inngest

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/google/uuid"
	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"
	"github.com/jackc/pgx/v5"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/samber/lo"

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/roblox"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

const growingThreshold = 2000

type Executor struct{ *config.AppContext }

func (e *Executor) collectRobloxChartsSortGames(ctx context.Context, runID sqlc.ID, sort roblox.Sort) error {
	createdSort, err := step.Run(ctx, "collect-sort", func(ctx context.Context) (sqlc.RobloxChartsSort, error) {
		return e.Queries.CreateRobloxChartsSort(ctx, sqlc.CreateRobloxChartsSortParams{
			ID:              sqlc.NewID(),
			RunID:           runID,
			SortID:          sort.SortID,
			SortDisplayName: sort.SortDisplayName,
		})
	})
	if err != nil {
		return err
	}

	universeIDs := lo.Map(sort.Games, func(game roblox.SortGame, _ int) int64 {
		return game.UniverseID
	})
	for _, universeIDs := range lo.Chunk(universeIDs, roblox.MaxNumberOfUniverseIDs) {
		resp, err := step.Run(ctx, "get-games", func(ctx context.Context) (*roblox.GetGamesResp, error) {
			return e.Roblox.GetGames(ctx, &roblox.GetGamesReq{
				UniverseIDs: universeIDs,
			})
		})
		if err != nil {
			return err
		}

		_, err = step.Run(ctx, "collect-games", func(ctx context.Context) (any, error) {
			for _, game := range resp.Games {
				sortGame, ok := lo.Find(sort.Games, func(sortGame roblox.SortGame) bool {
					return sortGame.UniverseID == game.ID
				})
				if !ok {
					return nil, inngestgo.NoRetryError(errors.New("cannot find roblox game in sort"))
				}

				err := e.DoTx(ctx, func(q *sqlc.Queries) error {
					existedOrCreatedGame, err := q.GetRobloxChartsGame(ctx, sqlc.GetRobloxChartsGameParams{
						RunID:      runID,
						UniverseID: sortGame.UniverseID,
					})
					switch {
					case err == nil:
						// Pass.
					case errors.Is(err, pgx.ErrNoRows):
						existedOrCreatedGame, err = q.CreateRobloxChartsGame(ctx, sqlc.CreateRobloxChartsGameParams{
							ID:             sqlc.NewID(),
							RunID:          runID,
							UniverseID:     sortGame.UniverseID,
							Name:           sortGame.Name,
							Playing:        sortGame.PlayerCount,
							TotalUpVotes:   sortGame.TotalUpVotes,
							TotalDownVotes: sortGame.TotalDownVotes,
							Genre:          game.Genre,
							GenreL1:        game.GenreL1,
							GenreL2:        game.GenreL2,
							CreatedAt:      game.Created,
							UpdatedAt:      game.Updated,
						})
						if err != nil {
							return err
						}
					default:
						return err
					}

					return q.CreateRobloxChartsSortGame(ctx, sqlc.CreateRobloxChartsSortGameParams{
						RunID:  runID,
						SortID: createdSort.ID,
						GameID: existedOrCreatedGame.ID,
					})
				})
				if err != nil {
					return nil, err
				}
			}
			return nil, nil
		})
		if err != nil {
			return err
		}
	}

	_, err = step.Run(ctx, "mark-sort-completed", func(ctx context.Context) (any, error) {
		err := e.Queries.CompleteRobloxChartsSort(ctx, createdSort.ID)
		return nil, err
	})
	if err != nil {
		return err
	}

	return nil
}

type RobloxChartsRunCompleted struct {
	RunID sqlc.ID `json:"runId"`
}

func (e *Executor) CollectRobloxCharts(ctx context.Context, input inngestgo.Input[any]) (any, error) {
	run, err := step.Run(ctx, "create-run", func(ctx context.Context) (sqlc.RobloxChartsRun, error) {
		var eventID string
		if input.Event.ID != nil {
			eventID = *input.Event.ID
		}
		return e.Queries.CreateRobloxChartsRun(ctx, sqlc.CreateRobloxChartsRunParams{
			ID:        sqlc.NewID(),
			EventID:   eventID,
			EventTs:   time.UnixMilli(input.Event.Timestamp),
			SessionID: uuid.New().String(),
		})
	})
	if err != nil {
		return nil, err
	}

	var sortsPageToken string
	for {
		resp, err := step.Run(ctx, "get-sorts", func(ctx context.Context) (*roblox.GetSortsResp, error) {
			return e.Roblox.GetSorts(ctx, &roblox.GetSortsReq{
				SessionID:      run.SessionID,
				SortsPageToken: sortsPageToken,
			})
		})
		if err != nil {
			return nil, err
		}

		for _, sort := range resp.Sorts {
			if sort.ContentType != "Games" {
				continue
			}

			err = e.collectRobloxChartsSortGames(ctx, run.ID, sort)
			if err != nil {
				return nil, err
			}
		}

		if len(resp.NextSortsPageToken) == 0 {
			break
		}
		sortsPageToken = resp.NextSortsPageToken
	}

	_, err = step.Run(ctx, "mark-run-completed", func(ctx context.Context) (int64, error) {
		return e.Queries.CompleteRobloxChartsRun(ctx, run.ID)
	})
	if err != nil {
		return nil, err
	}

	_, err = step.Send(ctx, "send-run-completed", inngestgo.GenericEvent[RobloxChartsRunCompleted]{
		Name: "roblox/charts.run.completed",
		Data: RobloxChartsRunCompleted{
			RunID: run.ID,
		},
	})
	if err != nil {
		return nil, err
	}

	return nil, nil
}

func isCandidateGame(name string, createdAt time.Time) bool {
	return createdAt.After(time.Now().AddDate(0, -6, 0)) &&
		!strings.Contains(name, "ADMIN PANEL") &&
		!strings.Contains(name, "MODDED")
}

func (e *Executor) AnalyzeRobloxCharts(ctx context.Context, input inngestgo.Input[RobloxChartsRunCompleted]) (any, error) {
	games, err := step.Run(ctx, "find-new-games", func(ctx context.Context) ([]sqlc.RobloxChartsGame, error) {
		run, err := e.Queries.GetRobloxChartsRun(ctx, input.Event.Data.RunID)
		if err != nil {
			return nil, err
		}

		const duration = 24 * time.Hour
		recentRuns, err := e.Queries.GetRecentRobloxChartsRuns(ctx, sqlc.GetRecentRobloxChartsRunsParams{
			UntilID:      run.ID,
			SinceEventTs: run.EventTs.Add(-duration).Truncate(time.Hour),
		})
		if err != nil {
			return nil, err
		}

		// Skip analyze if historical data is not enough.
		if len(recentRuns) < 24 {
			return nil, nil
		}

		recentRunIDs := lo.Map(recentRuns, func(recentRun sqlc.RobloxChartsRun, _ int) sqlc.ID {
			return recentRun.ID
		})
		recentRunUniverseIDs, err := e.Queries.GetRobloxChartsGameUniverseIDsInRuns(ctx, recentRunIDs)
		if err != nil {
			return nil, err
		}

		universeIDs, err := e.Queries.GetRobloxChartsGameUniverseIDsInRuns(ctx, []sqlc.ID{run.ID})
		if err != nil {
			return nil, err
		}

		_, universeIDsOfNewGames := lo.Difference(recentRunUniverseIDs, universeIDs)
		return e.Queries.GetRobloxChartsGames(ctx, sqlc.GetRobloxChartsGamesParams{
			RunID:       run.ID,
			UniverseIds: universeIDsOfNewGames,
		})
	})
	if err != nil {
		return nil, err
	}

	if len(e.Conf.MattermostWebhookURL) > 0 {
		for _, game := range games {
			if !isCandidateGame(game.Name, game.CreatedAt) || game.Playing < growingThreshold {
				continue
			}

			_, err = step.Run(ctx, "send-to-mattermost", func(ctx context.Context) (any, error) {
				name := fmt.Sprintf("%s (%d)", game.Name, game.UniverseID)

				sorts, err := e.Queries.GetRobloxChartsGameSorts(ctx, sqlc.GetRobloxChartsGameSortsParams{
					RunID:  input.Event.Data.RunID,
					GameID: game.ID,
				})
				if err != nil {
					return nil, err
				}

				sortDisplayNames := lo.Map(sorts, func(sort sqlc.RobloxChartsSort, _ int) string {
					return sort.SortDisplayName
				})

				attachments := []*model.MessageAttachment{
					{
						Fallback: "New Game in Sorts",
						Title:    "New Game in Sorts",
						Fields: []*model.MessageAttachmentField{
							{
								Title: "Name",
								Value: name,
								Short: true,
							},
							{
								Title: "Sorts",
								Value: strings.Join(sortDisplayNames, ", "),
								Short: true,
							},
							{
								Title: "Playing",
								Value: strconv.FormatInt(game.Playing, 10),
								Short: true,
							},
							{
								Title: "Genre",
								Value: fmt.Sprintf("%s/%s/%s", game.Genre, game.GenreL1, game.GenreL2),
								Short: true,
							},
							{
								Title: "Up Vote",
								Value: game.TotalUpVotes,
								Short: true,
							},
							{
								Title: "Down Vote",
								Value: game.TotalDownVotes,
								Short: true,
							},
							{
								Title: "Rating",
								Value: fmt.Sprintf("%.2f", float64(game.TotalUpVotes)/float64(game.TotalUpVotes+game.TotalDownVotes)*100),
								Short: true,
							},
							{
								Title: "Created",
								Value: game.CreatedAt.Format(time.RFC3339),
								Short: true,
							},
							{
								Title: "Updated",
								Value: game.UpdatedAt.Format(time.RFC3339),
								Short: true,
							},
						},
					},
				}

				body, err := json.Marshal(model.IncomingWebhookRequest{
					ChannelName: "roblox-radar",
					Attachments: attachments,
				})
				if err != nil {
					return nil, err
				}

				resp, err := http.Post(e.Conf.MattermostWebhookURL, "application/json", bytes.NewReader(body))
				if err != nil {
					return nil, err
				}
				defer resp.Body.Close() // nolint:errcheck

				return io.ReadAll(resp.Body)
			})
			if err != nil {
				return nil, err
			}
		}
	}

	return nil, nil
}

type AddedWatchedGame struct {
	Name                    string
	Playing                 int64
	Genre, GenreL1, GenreL2 string
	Created                 time.Time
}

func (e *Executor) sendAddedWatchedGameToMattermost(ctx context.Context, games []AddedWatchedGame) (any, error) {
	// Skip games that is still in growing stage.
	games = lo.Filter(games, func(game AddedWatchedGame, _ int) bool {
		return game.Playing >= growingThreshold
	})

	if len(games) == 0 {
		return nil, nil
	}

	return step.Run(ctx, "send-to-mattermost", func(ctx context.Context) (any, error) {
		var text strings.Builder
		text.WriteString("## Added Watched Games\n")
		text.WriteString("\n")
		text.WriteString("| Name | Playing | Genre | Created |\n")
		text.WriteString("| :--- | ------: | :---- | :------ |\n")

		for _, game := range games {
			fmt.Fprintf(&text, "| %s | %d | %s/%s/%s | %s |\n",
				strings.ReplaceAll(game.Name, "|", `\|`),
				game.Playing,
				game.Genre, game.GenreL1, game.GenreL2,
				game.Created.Format(time.RFC3339),
			)
		}

		body, err := json.Marshal(model.IncomingWebhookRequest{
			ChannelName: "roblox-radar",
			Text:        text.String(),
		})
		if err != nil {
			return nil, err
		}

		resp, err := http.Post(e.Conf.MattermostWebhookURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close() // nolint:errcheck

		return io.ReadAll(resp.Body)
	})
}

func (e *Executor) addRobloxWatchedGamesFromRecommendations(ctx context.Context) (any, error) {
	watchedGames, err := step.Run(ctx, "get-watched-games", func(ctx context.Context) ([]sqlc.RobloxWatchedGame, error) {
		return e.Queries.GetAllRobloxWatchedGames(ctx)
	})
	if err != nil {
		return nil, err
	}

	universeIDsOfSamples, err := step.Run(ctx, "get-watched-games-samples", func(ctx context.Context) ([]int64, error) {
		universeIDs := lo.FilterMap(watchedGames, func(watchedGame sqlc.RobloxWatchedGame, _ int) (int64, bool) {
			return watchedGame.UniverseID, !watchedGame.Disabled
		})
		return lo.Samples(universeIDs, 500), nil
	})
	if err != nil {
		return nil, err
	}

	universeIDsOfRecommendedGames := make([]int64, 0)

	for _, universeID := range universeIDsOfSamples {
		resp, err := step.Run(ctx, "get-watched-games-sample-recommendations", func(ctx context.Context) (*roblox.GetGameRecommendationsResp, error) {
			return e.Roblox.GetGameRecommendations(ctx, &roblox.GetGameRecommendationsReq{
				UniverseID: universeID,
			})
		})
		if err != nil {
			return nil, err
		}

		for _, game := range resp.Games {
			_, ok := lo.Find(watchedGames, func(watchedGame sqlc.RobloxWatchedGame) bool {
				return watchedGame.UniverseID == game.UniverseID
			})
			if !ok {
				universeIDsOfRecommendedGames = append(universeIDsOfRecommendedGames, game.UniverseID)
			}
		}
	}

	addedWatchedGames := make([]AddedWatchedGame, 0)

	for _, universeIDs := range lo.Chunk(lo.Uniq(universeIDsOfRecommendedGames), roblox.MaxNumberOfUniverseIDs) {
		resp, err := step.Run(ctx, "get-games", func(ctx context.Context) (*roblox.GetGamesResp, error) {
			return e.Roblox.GetGames(ctx, &roblox.GetGamesReq{
				UniverseIDs: universeIDs,
			})
		})
		if err != nil {
			return nil, err
		}

		added, err := step.Run(ctx, "add-watched-games", func(ctx context.Context) ([]AddedWatchedGame, error) {
			added := make([]AddedWatchedGame, 0)

			for _, game := range resp.Games {
				if !isCandidateGame(game.Name, game.Created) {
					continue
				}

				affected, err := e.Queries.CreateRobloxWatchedGame(ctx, sqlc.CreateRobloxWatchedGameParams{
					ID:         sqlc.NewID(),
					UniverseID: game.ID,
				})
				if err != nil {
					return nil, err
				}

				if affected == 1 {
					added = append(added, AddedWatchedGame{
						Name:    game.Name,
						Playing: game.Playing,
						Genre:   game.Genre,
						GenreL1: game.GenreL1,
						GenreL2: game.GenreL2,
						Created: game.Created,
					})
				}
			}

			return added, nil
		})
		if err != nil {
			return nil, err
		}

		addedWatchedGames = append(addedWatchedGames, added...)
	}

	return e.sendAddedWatchedGameToMattermost(ctx, addedWatchedGames)
}

func (e *Executor) AddRobloxWatchedGames(ctx context.Context, input inngestgo.Input[RobloxChartsRunCompleted]) (any, error) {
	games, err := step.Run(ctx, "get-candidate-games", func(ctx context.Context) ([]sqlc.RobloxChartsGame, error) {
		games, err := e.Queries.GetRobloxChartsGamesInRun(ctx, input.Event.Data.RunID)
		if err != nil {
			return nil, err
		}

		return lo.Filter(games, func(game sqlc.RobloxChartsGame, _ int) bool {
			return isCandidateGame(game.Name, game.CreatedAt)
		}), nil
	})
	if err != nil {
		return nil, err
	}

	addedWatchedGames, err := step.Run(ctx, "add-watched-games", func(ctx context.Context) ([]AddedWatchedGame, error) {
		added := make([]AddedWatchedGame, 0)

		for _, game := range games {
			affected, err := e.Queries.CreateRobloxWatchedGame(ctx, sqlc.CreateRobloxWatchedGameParams{
				ID:         sqlc.NewID(),
				UniverseID: game.UniverseID,
			})
			if err != nil {
				return nil, err
			}

			if affected == 1 {
				added = append(added, AddedWatchedGame{
					Name:    game.Name,
					Playing: game.Playing,
					Genre:   game.Genre,
					GenreL1: game.GenreL1,
					GenreL2: game.GenreL2,
					Created: game.CreatedAt,
				})
			}
		}

		return added, nil
	})
	if err != nil {
		return nil, err
	}

	_, err = e.sendAddedWatchedGameToMattermost(ctx, addedWatchedGames)
	if err != nil {
		return nil, err
	}

	return e.addRobloxWatchedGamesFromRecommendations(ctx)
}

type RobloxWatchedRunCompleted struct {
	Run sqlc.RobloxWatchedRun `json:"run"`
}

func (e *Executor) CollectRobloxWatchedGamesSnapshot(ctx context.Context, input inngestgo.Input[any]) (any, error) {
	run, err := step.Run(ctx, "create-run", func(ctx context.Context) (sqlc.RobloxWatchedRun, error) {
		var eventID string
		if input.Event.ID != nil {
			eventID = *input.Event.ID
		}
		return e.Queries.CreateRobloxWatchedRun(ctx, sqlc.CreateRobloxWatchedRunParams{
			ID:      sqlc.NewID(),
			EventID: eventID,
			EventTs: time.UnixMilli(input.Event.Timestamp),
		})
	})
	if err != nil {
		return nil, err
	}

	games, err := step.Run(ctx, "get-watched-games", func(ctx context.Context) ([]sqlc.RobloxWatchedGame, error) {
		return e.Queries.GetRobloxWatchedGames(ctx)
	})
	if err != nil {
		return nil, err
	}

	universeIDs := lo.Map(games, func(game sqlc.RobloxWatchedGame, _ int) int64 {
		return game.UniverseID
	})
	for _, universeIDs := range lo.Chunk(universeIDs, roblox.MaxNumberOfUniverseIDs) {
		gamesResp, err := step.Run(ctx, "get-games", func(ctx context.Context) (*roblox.GetGamesResp, error) {
			return e.Roblox.GetGames(ctx, &roblox.GetGamesReq{
				UniverseIDs: universeIDs,
			})
		})
		if err != nil {
			return nil, err
		}

		votesResp, err := step.Run(ctx, "get-games-votes", func(ctx context.Context) (*roblox.GetGamesVotesResp, error) {
			return e.Roblox.GetGamesVotes(ctx, &roblox.GetGamesVotesReq{
				UniverseIDs: universeIDs,
			})
		})
		if err != nil {
			return nil, err
		}

		_, err = step.Run(ctx, "collect-games", func(ctx context.Context) (any, error) {
			for _, game := range gamesResp.Games {
				// Skip unavailable games.
				if game.ID == 0 {
					continue
				}

				votes, ok := lo.Find(votesResp.GamesVotes, func(votes roblox.GameVotes) bool {
					return votes.ID == game.ID
				})
				if !ok {
					return false, inngestgo.NoRetryError(errors.New("cannot find roblox game votes in response"))
				}

				_, err = e.Queries.CreateRobloxWatchedGameSnapshot(ctx, sqlc.CreateRobloxWatchedGameSnapshotParams{
					ID:               sqlc.NewID(),
					RunID:            run.ID,
					UniverseID:       game.ID,
					Name:             game.Name,
					Playing:          game.Playing,
					Visits:           game.Visits,
					TotalUpVotes:     votes.UpVotes,
					TotalDownVotes:   votes.DownVotes,
					FavoritedCount:   game.FavoritedCount,
					Genre:            game.Genre,
					GenreL1:          game.GenreL1,
					GenreL2:          game.GenreL2,
					CanonicalUrlPath: game.CanonicalURLPath,
					CreatedAt:        game.Created,
					UpdatedAt:        game.Updated,
				})
				if err != nil {
					return false, err
				}
			}
			return nil, nil
		})
		if err != nil {
			return nil, err
		}
	}

	_, err = step.Run(ctx, "disable-watched-games", func(ctx context.Context) (int64, error) {
		snapshots, err := e.Queries.GetRobloxWatchedGameSnapshotsInRun(ctx, run.ID)
		if err != nil {
			return 0, err
		}

		availableUniverseIDs := mapset.NewSet[int64]()
		for _, snapshot := range snapshots {
			if isCandidateGame(snapshot.Name, snapshot.CreatedAt) {
				availableUniverseIDs.Add(snapshot.UniverseID)
			}
		}
		disableUniverseIDs := mapset.NewSet(universeIDs...).Difference(availableUniverseIDs)
		if disableUniverseIDs.IsEmpty() {
			return 0, nil
		}
		return e.Queries.DisableRobloxWatchedGame(ctx, disableUniverseIDs.ToSlice())
	})
	if err != nil {
		return nil, err
	}

	run, err = step.Run(ctx, "mark-run-completed", func(ctx context.Context) (sqlc.RobloxWatchedRun, error) {
		return e.Queries.CompleteRobloxWatchedRun(ctx, run.ID)
	})
	if err != nil {
		return nil, err
	}

	_, err = step.Send(ctx, "send-run-completed", inngestgo.GenericEvent[RobloxWatchedRunCompleted]{
		Name: "roblox/watched.run.completed",
		Data: RobloxWatchedRunCompleted{
			Run: run,
		},
	})
	if err != nil {
		return nil, err
	}

	return nil, nil
}

type RobloxMomentumGame struct {
	Score        float64                        `json:"score"`
	DayOverDay   float64                        `json:"dayOverDay"`
	RatingOfDay  float64                        `json:"ratingOfDay"`
	WeekOverWeek float64                        `json:"weekOverWeek"`
	RatingOfWeek float64                        `json:"ratingOfWeek"`
	Snapshot     sqlc.RobloxWatchedGameSnapshot `json:"snapshot"`
}

func (e *Executor) AnalyzeRobloxWatchedGames(ctx context.Context, input inngestgo.Input[RobloxWatchedRunCompleted]) (any, error) {
	eventID, err := time.Parse(time.RFC3339, input.Event.Data.Run.EventID)
	if err != nil {
		return nil, inngestgo.NoRetryError(err)
	}

	games, err := step.Run(ctx, "get-momentum-games", func(ctx context.Context) ([]RobloxMomentumGame, error) {
		// Fetch snapshots of last day.
		eventIDOfLastDay := eventID.Add(-24 * time.Hour)
		runOfLastDay, err := e.Queries.GetRobloxWatchedRun(ctx, eventIDOfLastDay.Format(time.RFC3339))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, inngestgo.NoRetryError(err)
			}
			return nil, err
		}
		snapshotsOfLastDay, err := e.Queries.GetRobloxWatchedGameSnapshotsInRun(ctx, runOfLastDay.ID)
		if err != nil {
			return nil, err
		}

		// Fetch snapshots of last week.
		var snapshotsOfLastWeek []sqlc.RobloxWatchedGameSnapshot
		eventIDOfLastWeek := eventID.Add(-7 * 24 * time.Hour)
		runOfLastWeek, err := e.Queries.GetRobloxWatchedRun(ctx, eventIDOfLastWeek.Format(time.RFC3339))
		switch {
		case err == nil:
			snapshotsOfLastWeek, err = e.Queries.GetRobloxWatchedGameSnapshotsInRun(ctx, runOfLastWeek.ID)
			if err != nil {
				return nil, err
			}
		case errors.Is(err, pgx.ErrNoRows):
			// Pass.
		default:
			return nil, err
		}

		// Calculate momentum games.
		games := make([]RobloxMomentumGame, 0)

		snapshots, err := e.Queries.GetRobloxWatchedGameSnapshotsInRun(ctx, input.Event.Data.Run.ID)
		if err != nil {
			return nil, err
		}
		for _, snapshot := range snapshots {
			// Skip games that is still in growing stage.
			if snapshot.Playing < growingThreshold {
				continue
			}

			// Skip games that are low value genre.
			if strings.Contains(snapshot.GenreL1, "Obby") ||
				strings.Contains(snapshot.GenreL2, "Tycoon") ||
				strings.Contains(snapshot.GenreL2, "Incremental") {
				continue
			}

			snapshotOfLastDay, ok := lo.Find(snapshotsOfLastDay, func(snapshotOfLastDay sqlc.RobloxWatchedGameSnapshot) bool {
				return snapshotOfLastDay.UniverseID == snapshot.UniverseID
			})
			if !ok {
				continue
			}

			// Skip games that have no momentum for a day.
			votesOfDay := snapshot.TotalUpVotes - snapshotOfLastDay.TotalUpVotes + snapshot.TotalDownVotes - snapshotOfLastDay.TotalDownVotes
			if snapshotOfLastDay.Playing == 0 || votesOfDay == 0 {
				continue
			}

			dayOverDay := float64(snapshot.Playing)/float64(snapshotOfLastDay.Playing) - 1
			ratingOfDay := float64(snapshot.TotalUpVotes-snapshotOfLastDay.TotalUpVotes) / float64(votesOfDay)

			if ratingOfDay < 0.8 {
				continue
			}

			// Use day over day if week over week data is unavailable.
			weekOverWeek := dayOverDay
			ratingOfWeek := ratingOfDay

			snapshotOfLastWeek, ok := lo.Find(snapshotsOfLastWeek, func(snapshotOfLastWeek sqlc.RobloxWatchedGameSnapshot) bool {
				return snapshotOfLastWeek.UniverseID == snapshot.UniverseID
			})
			if ok {
				// Skip games that have no momentum for a week.
				votesOfWeek := snapshot.TotalUpVotes - snapshotOfLastWeek.TotalUpVotes + snapshot.TotalDownVotes - snapshotOfLastWeek.TotalDownVotes
				if snapshotOfLastWeek.Playing == 0 || votesOfWeek == 0 {
					continue
				}

				weekOverWeek = float64(snapshot.Playing)/float64(snapshotOfLastWeek.Playing) - 1
				ratingOfWeek = float64(snapshot.TotalUpVotes-snapshotOfLastWeek.TotalUpVotes) / float64(votesOfWeek)
			}

			score := 0.3*dayOverDay*ratingOfDay + 0.7*weekOverWeek*ratingOfWeek
			if score > 1 {
				games = append(games, RobloxMomentumGame{
					Score:        score,
					DayOverDay:   dayOverDay,
					RatingOfDay:  ratingOfDay,
					WeekOverWeek: weekOverWeek,
					RatingOfWeek: ratingOfWeek,
					Snapshot:     snapshot,
				})
			}
		}

		// Order by score desc.
		slices.SortFunc(games, func(a, b RobloxMomentumGame) int {
			return cmp.Compare(b.Score, a.Score)
		})

		return games, nil
	})
	if err != nil || len(games) == 0 {
		return nil, err
	}

	return step.Run(ctx, "send-to-mattermost", func(ctx context.Context) (any, error) {
		var text strings.Builder
		text.WriteString("## Momentum Games\n")
		text.WriteString("\n")
		text.WriteString("| Name | Playing | Genre | Created | Day over Day | Rating of Day | Week over Week | Rating of Week |\n")
		text.WriteString("| :--- | ------: | :---- | :------ | -----------: | ------------: | -------------: | -------------: |\n")

		for _, game := range games {
			fmt.Fprintf(&text, "| %s | %d | %s/%s/%s | %s | %.2f%% | %.2f%% | %.2f%% | %.2f%% |\n",
				strings.ReplaceAll(game.Snapshot.Name, "|", `\|`),
				game.Snapshot.Playing,
				game.Snapshot.Genre, game.Snapshot.GenreL1, game.Snapshot.GenreL2,
				game.Snapshot.CreatedAt.Format(time.RFC3339),
				game.DayOverDay*100,
				game.RatingOfDay*100,
				game.WeekOverWeek*100,
				game.RatingOfWeek*100,
			)
		}

		body, err := json.Marshal(model.IncomingWebhookRequest{
			ChannelName: "roblox-radar",
			Text:        text.String(),
		})
		if err != nil {
			return nil, err
		}

		resp, err := http.Post(e.Conf.MattermostWebhookURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close() // nolint:errcheck

		return io.ReadAll(resp.Body)
	})
}

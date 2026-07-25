package inngest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"
	"github.com/samber/lo"

	"github.com/invzhi/rofactory/radar/internal/roblox"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

type RobloxChartsSortsCollected struct {
	RunID string        `json:"runId"`
	Sorts []roblox.Sort `json:"sorts"`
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
			EventTs:   time.UnixMilli(input.Event.Timestamp).Format(time.RFC3339),
			SessionID: uuid.New().String(),
		})
	})
	if err != nil {
		return nil, fmt.Errorf("cannot create roblox charts run: %w", err)
	}

	var sortsPageToken string
	for i := 1; ; i++ {
		getSortsStepID := fmt.Sprintf("get-sorts-%d", i)
		resp, err := step.Run(ctx, getSortsStepID, func(ctx context.Context) (*roblox.GetSortsResp, error) {
			return e.Roblox.GetSorts(ctx, &roblox.GetSortsReq{
				SessionID:      run.SessionID,
				SortsPageToken: sortsPageToken,
			})
		})
		if err != nil {
			return nil, fmt.Errorf("cannot get sorts: %w", err)
		}

		sorts := lo.Filter(resp.Sorts, func(sort roblox.Sort, _ int) bool {
			return sort.ContentType == "Games"
		})
		_, err = step.Send(ctx, "fan-out-sorts", inngestgo.GenericEvent[RobloxChartsSortsCollected]{
			Name: "radar/roblox.charts.sorts.collected",
			Data: RobloxChartsSortsCollected{
				RunID: run.ID,
				Sorts: sorts,
			},
		})
		if err != nil {
			return nil, fmt.Errorf("cannot send roblox charts sorts collected event: %w", err)
		}

		if len(resp.NextSortsPageToken) == 0 {
			break
		}
		sortsPageToken = resp.NextSortsPageToken
	}

	return nil, nil
}

func (e *Executor) CollectRobloxChartsGames(ctx context.Context, input inngestgo.Input[RobloxChartsSortsCollected]) (any, error) {
	for _, sort := range input.Event.Data.Sorts {
		createdSort, err := step.Run(ctx, "collect-sort", func(ctx context.Context) (sqlc.RobloxChartsSort, error) {
			return e.Queries.CreateRobloxChartsSort(ctx, sqlc.CreateRobloxChartsSortParams{
				ID:              sqlc.NewID(),
				RunID:           input.Event.Data.RunID,
				SortID:          sort.SortID,
				SortDisplayName: sort.SortDisplayName,
			})
		})
		if err != nil {
			return nil, fmt.Errorf("cannot create roblox charts sort: %w", err)
		}

		for _, game := range sort.Games {
			existedOrCreatedGame, err := step.Run(ctx, "collect-game", func(ctx context.Context) (sqlc.RobloxChartsGame, error) {
				existedGame, err := e.Queries.GetRobloxChartsGame(ctx, sqlc.GetRobloxChartsGameParams{
					RunID:      input.Event.Data.RunID,
					UniverseID: game.UniverseID,
				})
				switch {
				case err == nil:
					return existedGame, nil
				case errors.Is(err, sql.ErrNoRows):
					detail, err := e.Roblox.GetGame(ctx, &roblox.GetGameReq{
						UniverseID: strconv.FormatInt(game.UniverseID, 10),
					})
					if err != nil {
						return sqlc.RobloxChartsGame{}, fmt.Errorf("cannot get roblox game: %w", err)
					}

					return e.Queries.CreateRobloxChartsGame(ctx, sqlc.CreateRobloxChartsGameParams{
						ID:             sqlc.NewID(),
						RunID:          input.Event.Data.RunID,
						UniverseID:     int64(game.UniverseID),
						Name:           game.Name,
						Playing:        game.PlayerCount,
						TotalUpVotes:   game.TotalUpVotes,
						TotalDownVotes: game.TotalDownVotes,
						Gerne:          detail.Genre,
						GerneL1:        detail.GenreL1,
						GerneL2:        detail.GenreL2,
						CreatedAt:      detail.Created.Format(time.RFC3339),
						UpdatedAt:      detail.Updated.Format(time.RFC3339),
					})
				default:
					return sqlc.RobloxChartsGame{}, fmt.Errorf("cannot create roblox charts game: %w", err)
				}
			})
			if err != nil {
				return nil, err
			}

			_, err = step.Run(ctx, "collect-sort-game", func(ctx context.Context) (any, error) {
				err := e.Queries.CreateRobloxChartsSortGame(ctx, sqlc.CreateRobloxChartsSortGameParams{
					RunID:  input.Event.Data.RunID,
					SortID: createdSort.ID,
					GameID: existedOrCreatedGame.ID,
				})
				return nil, err
			})
			if err != nil {
				return nil, fmt.Errorf("cannot create roblox charts sort game: %w", err)
			}
		}
	}

	return nil, nil
}

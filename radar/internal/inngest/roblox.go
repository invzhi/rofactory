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

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/roblox"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

type Executor struct{ *config.AppContext }

type RobloxChartsSortCollected struct {
	RunID string      `json:"runId"`
	Sort  roblox.Sort `json:"sort"`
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
		return nil, err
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
			return nil, err
		}

		events := lo.FilterMap(resp.Sorts, func(sort roblox.Sort, _ int) (inngestgo.GenericEvent[RobloxChartsSortCollected], bool) {
			if sort.ContentType != "Games" {
				return inngestgo.GenericEvent[RobloxChartsSortCollected]{}, false
			}
			return inngestgo.GenericEvent[RobloxChartsSortCollected]{
				Name: "roblox/charts.sort.collected",
				Data: RobloxChartsSortCollected{
					RunID: run.ID,
					Sort:  sort,
				},
			}, true
		})
		_, err = step.SendMany(ctx, "send-sorts", events)
		if err != nil {
			return nil, err
		}

		if len(resp.NextSortsPageToken) == 0 {
			break
		}
		sortsPageToken = resp.NextSortsPageToken
	}

	return nil, nil
}

func (e *Executor) CollectRobloxChartsGames(ctx context.Context, input inngestgo.Input[RobloxChartsSortCollected]) (any, error) {
	createdSort, err := step.Run(ctx, "collect-sort", func(ctx context.Context) (sqlc.RobloxChartsSort, error) {
		return e.Queries.CreateRobloxChartsSort(ctx, sqlc.CreateRobloxChartsSortParams{
			ID:              sqlc.NewID(),
			RunID:           input.Event.Data.RunID,
			SortID:          input.Event.Data.Sort.SortID,
			SortDisplayName: input.Event.Data.Sort.SortDisplayName,
		})
	})
	if err != nil {
		return nil, err
	}

	for _, game := range input.Event.Data.Sort.Games {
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
			return nil, err
		}
	}

	return nil, nil
}

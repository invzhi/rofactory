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

	"github.com/invzhi/rofactory/radar/internal/roblox"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

func (e *Executor) forEachSort(ctx context.Context, runID string, sort roblox.Sort) error {
	createdSort, err := step.Run(ctx, "create-sort", func(ctx context.Context) (sqlc.RobloxChartsSort, error) {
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

	for _, game := range sort.Games {
		existedOrCreatedGame, err := step.Run(ctx, "find-or-create-game", func(ctx context.Context) (sqlc.RobloxChartsGame, error) {
			existedGame, err := e.Queries.GetRobloxChartsGame(ctx, sqlc.GetRobloxChartsGameParams{
				RunID:      runID,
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
					return sqlc.RobloxChartsGame{}, err
				}

				return e.Queries.CreateRobloxChartsGame(ctx, sqlc.CreateRobloxChartsGameParams{
					ID:             sqlc.NewID(),
					RunID:          runID,
					UniverseID:     int64(game.UniverseID),
					Name:           game.Name,
					Playing:        game.PlayerCount,
					TotalUpVotes:   game.TotalUpVotes,
					TotalDownVotes: game.TotalDownVotes,
					Gerne:          detail.Genre,
					GerneL1:        detail.GenreL1,
					GerneL2:        detail.GenreL2,
					CreatedAt:      detail.Created.String(),
					UpdatedAt:      detail.Updated.String(),
				})
			default:
				return sqlc.RobloxChartsGame{}, err
			}
		})
		if err != nil {
			return err
		}

		_, err = step.Run(ctx, "create-sort-game", func(ctx context.Context) (any, error) {
			err := e.Queries.CreateRobloxChartsSortGame(ctx, sqlc.CreateRobloxChartsSortGameParams{
				RunID:  runID,
				SortID: createdSort.ID,
				GameID: existedOrCreatedGame.ID,
			})
			return nil, err
		})
		if err != nil {
			return err
		}
	}

	return nil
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
			EventTs:   time.UnixMilli(input.Event.Timestamp).String(),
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

		for _, sort := range resp.Sorts {
			if sort.ContentType != "Games" {
				continue
			}

			err = e.forEachSort(ctx, run.ID, sort)
			if err != nil {
				return nil, err
			}
		}

		if len(resp.NextSortsPageToken) == 0 {
			break
		}
		sortsPageToken = resp.NextSortsPageToken
	}

	return nil, nil
}

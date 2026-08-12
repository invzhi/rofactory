package radar

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"syscall"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/oklog/run"

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/inngest"
)

func newAPIServer(appctx *config.AppContext) (*http.Server, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("/roblox", func(w http.ResponseWriter, r *http.Request) {
		text := r.PostFormValue("text")
		games, err := appctx.Queries.GetRobloxWatchedGameSnapshotsInLatestRun(r.Context(), "%"+text+"%")
		if err != nil {
			appctx.Logger.Error().Err(err).Msg("cannot find roblox watched game snapshots in lastest run")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		var report strings.Builder
		for _, game := range games {
			fmt.Fprintf(&report, "Name: %s; Created: %s; Updated: %s\n", game.Name, game.CreatedAt, game.UpdatedAt)
		}

		w.Header().Add("Content-Type", "application/json")

		encoder := json.NewEncoder(w)
		err = encoder.Encode(model.CommandResponse{
			ResponseType: model.CommandResponseTypeInChannel,
			Text:         report.String(),
		})
		if err != nil {
			appctx.Logger.Error().Err(err).Msg("cannot encode response")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	})

	return &http.Server{Addr: appctx.Conf.Address, Handler: mux}, nil
}

type App struct {
	g run.Group
}

func NewApp(appctx *config.AppContext) (*App, error) {
	var g run.Group

	ctx := context.Background()

	g.Add(run.SignalHandler(ctx, syscall.SIGINT, syscall.SIGTERM))

	// Setup API server.
	apiServer, err := newAPIServer(appctx)
	if err != nil {
		return nil, err
	}
	g.Add(apiServer.ListenAndServe, func(error) {
		_ = apiServer.Shutdown(ctx)
	})

	// Setup inngest server.
	err = inngest.LoadFunctions(appctx)
	if err != nil {
		return nil, err
	}
	inngestServer := &http.Server{Addr: appctx.Conf.InngestAddress, Handler: appctx.Inngest.Serve()}
	g.Add(inngestServer.ListenAndServe, func(err error) {
		_ = inngestServer.Shutdown(ctx)
	})

	return &App{g: g}, nil
}

func (app *App) Run() error {
	return app.g.Run()
}

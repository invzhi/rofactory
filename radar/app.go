package radar

import (
	"context"
	"net/http"
	"syscall"

	"github.com/oklog/run"

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/api"
	"github.com/invzhi/rofactory/radar/internal/inngest"
)

func newAPIServer(appctx *config.AppContext) (*http.Server, error) {
	handler := api.NewHandler(appctx)
	return &http.Server{Addr: appctx.Conf.Address, Handler: handler}, nil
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

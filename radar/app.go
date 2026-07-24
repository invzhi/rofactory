package radar

import (
	"context"
	"net/http"
	"syscall"

	"github.com/oklog/run"

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/inngest"
)

type App struct {
	g run.Group
}

func NewApp(appctx *config.AppContext) (*App, error) {
	var g run.Group

	ctx := context.Background()

	g.Add(run.SignalHandler(ctx, syscall.SIGINT, syscall.SIGTERM))

	// Setup inngest server.
	err := inngest.CreateFunctions(appctx)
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

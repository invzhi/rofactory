package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ardanlabs/conf/v3"
	_ "github.com/joho/godotenv/autoload"

	"github.com/invzhi/rofactory/radar"
	"github.com/invzhi/rofactory/radar/config"
)

func main() {
	var c config.Config
	help, err := conf.Parse("", &c)
	if err != nil {
		if errors.Is(err, conf.ErrHelpWanted) {
			fmt.Print(help)
			return
		}
		fmt.Printf("cannot parse configuration: %s\n", err)
		os.Exit(1)
	}

	appctx, err := config.NewAppContext(c)
	if err != nil {
		fmt.Printf("cannot create app context: %s\n", err)
		os.Exit(1)
	}
	logger := appctx.Logger

	app, err := radar.NewApp(appctx)
	if err != nil {
		logger.Fatal().Err(err).Msg("cannot create app")
	}

	err = app.Run()
	logger.Error().Err(err).Msg("app is stopped")
}

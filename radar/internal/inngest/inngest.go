package inngest

import (
	"time"

	"github.com/inngest/inngestgo"
	"github.com/invzhi/rofactory/radar/config"
)

func LoadFunctions(appctx *config.AppContext) error {
	executor := Executor{AppContext: appctx}

	_, err := inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "collect-roblox-charts"},
		inngestgo.CronTriggerWithJitter("0 * * * *", 1*time.Minute),
		executor.CollectRobloxCharts,
	)
	if err != nil {
		return err
	}

	_, err = inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "collect-roblox-charts-games"},
		inngestgo.EventTrigger("roblox/charts.sort.collected", nil),
		executor.CollectRobloxChartsGames,
	)
	if err != nil {
		return err
	}

	_, err = inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "analyze-roblox-charts"},
		inngestgo.EventTrigger("roblox/charts.run.completed", nil),
		executor.AnalyzeRobloxCharts,
	)
	if err != nil {
		return err
	}

	_, err = inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "add-roblox-watched-games"},
		inngestgo.EventTrigger("roblox/charts.run.completed", nil),
		executor.AddRobloxWatchedGames,
	)
	if err != nil {
		return err
	}

	_, err = inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "collect-roblox-watched-games-snapshot"},
		inngestgo.CronTriggerWithJitter("15,45 * * * *", 30*time.Second),
		executor.CollectRobloxWatchedGamesSnapshot,
	)
	if err != nil {
		return err
	}

	_, err = inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "analyze-roblox-watched-games"},
		inngestgo.EventTrigger("roblox/watched.run.completed", nil),
		executor.AnalyzeRobloxWatchedGames,
	)
	if err != nil {
		return err
	}

	_, err = inngestgo.CreateFunction(
		appctx.Inngest,
		inngestgo.FunctionOpts{ID: "register-domain"},
		inngestgo.EventTrigger("mattermost/website.build.received", nil),
		executor.PrepareDomain,
	)
	if err != nil {
		return err
	}

	return nil
}

package inngest

import (
	"time"

	"github.com/inngest/inngestgo"
	"github.com/invzhi/rofactory/radar/config"
)

func CreateFunctions(appctx *config.AppContext) error {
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
		inngestgo.FunctionOpts{
			ID: "collect-roblox-charts-games",
			Concurrency: &inngestgo.ConfigConcurrency{
				Fn: []inngestgo.ConfigFnConcurrency{{Limit: 1}},
			},
		},
		inngestgo.EventTrigger("roblox/charts.sort.collected", nil),
		executor.CollectRobloxChartsGames,
	)
	if err != nil {
		return err
	}

	return nil
}

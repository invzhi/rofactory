package spaceship_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/invzhi/rofactory/radar/internal/spaceship"
)

func TestClientCheckDomainAvailability(t *testing.T) {
	apiKey, ok := os.LookupEnv("SPACESHIP_API_KEY")
	require.True(t, ok)
	apiSecret, ok := os.LookupEnv("SPACESHIP_API_SECRET")
	require.True(t, ok)

	config := spaceship.Config{Debug: true, ApiKey: apiKey, ApiSecret: apiSecret}
	client, err := spaceship.NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.CheckDomainAvailability(ctx, "drillblocksforbrainrots.wiki")
	require.NoError(t, err)
	t.Logf("%+v", resp)
}

func TestClientCheckDomainsAvailability(t *testing.T) {
	apiKey, ok := os.LookupEnv("SPACESHIP_API_KEY")
	require.True(t, ok)
	apiSecret, ok := os.LookupEnv("SPACESHIP_API_SECRET")
	require.True(t, ok)

	config := spaceship.Config{Debug: true, ApiKey: apiKey, ApiSecret: apiSecret}
	client, err := spaceship.NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.CheckDomainsAvailability(ctx, []string{"drillblocksforbrainrots.wiki", "luckygardendefense.wiki"})
	require.NoError(t, err)
	t.Logf("%+v", resp)
}

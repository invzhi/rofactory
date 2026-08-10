package roblox_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/invzhi/rofactory/radar/internal/roblox"
)

const proxyURL = "http://127.0.0.1:7890"

func TestClientGetSorts(t *testing.T) {
	config := roblox.Config{Debug: true, ProxyURL: proxyURL}
	client := roblox.NewClient(config)

	ctx := context.Background()
	req := roblox.GetSortsReq{
		SessionID: uuid.New().String(),
	}
	resp, err := client.GetSorts(ctx, &req)
	require.NoError(t, err)
	t.Logf("%+v", resp)
}

func TestClientGetGames(t *testing.T) {
	config := roblox.Config{Debug: true, ProxyURL: proxyURL}
	client := roblox.NewClient(config)

	ctx := context.Background()
	req := roblox.GetGamesReq{
		UniverseIDs: []int64{
			6035872082,
			5039839070,
		},
	}
	resp, err := client.GetGames(ctx, &req)
	require.NoError(t, err)
	t.Logf("%+v", resp)
}

func TestClientGetGamesVotes(t *testing.T) {
	config := roblox.Config{Debug: true, ProxyURL: proxyURL}
	client := roblox.NewClient(config)

	ctx := context.Background()
	req := roblox.GetGamesVotesReq{
		UniverseIDs: []int64{
			6035872082,
			5039839070,
		},
	}
	resp, err := client.GetGamesVotes(ctx, &req)
	require.NoError(t, err)
	t.Logf("%+v", resp)
}

func TestClientGetGameRecommendations(t *testing.T) {
	config := roblox.Config{Debug: true, ProxyURL: proxyURL}
	client := roblox.NewClient(config)

	ctx := context.Background()
	req := roblox.GetGameRecommendationsReq{
		UniverseID: 6035872082,
	}
	resp, err := client.GetGameRecommendations(ctx, &req)
	require.NoError(t, err)
	t.Logf("%+v", resp)
}

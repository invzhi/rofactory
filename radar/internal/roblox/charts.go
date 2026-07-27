package roblox

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/samber/lo"
)

type GetSortsReq struct {
	SessionID      string
	SortsPageToken string
}

type GetSortsResp struct {
	Sorts              []Sort `json:"sorts"`
	NextSortsPageToken string `json:"nextSortsPageToken"`
}

func (c *Client) GetSorts(ctx context.Context, req *GetSortsReq) (*GetSortsResp, error) {
	var result GetSortsResp

	r := c.apis.R().
		SetContext(ctx).
		SetResult(&result).
		SetQueryParam("urlLocale", "en_us").
		SetQueryParam("device", "all").
		SetQueryParam("country", "all").
		SetQueryParam("maxResolution", "1920x1080").
		SetQueryParam("sessionId", req.SessionID)

	if len(req.SortsPageToken) > 0 {
		r.SetQueryParam("sortsPageToken", req.SortsPageToken)
	}

	resp, err := r.Get("/explore-api/v1/get-sorts")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

type GetGamesReq struct {
	UniverseIDs []int64
}

type getGamesResp struct {
	Games []Game `json:"data"`
}

func (c *Client) getGames(ctx context.Context, req *GetGamesReq) (*getGamesResp, error) {
	var result getGamesResp

	values := url.Values{
		"languageCode": []string{"en_us"},
		"urlLocale":    []string{"en_us"},
	}
	for _, universeID := range req.UniverseIDs {
		values.Add("universeIds", strconv.FormatInt(universeID, 10))
	}

	resp, err := c.games.R().
		SetContext(ctx).
		SetResult(&result).
		SetQueryParamsFromValues(values).
		Get("/v1/games")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

type GetGamesResp struct {
	Games map[int64]Game `json:"games"`
}

func (c *Client) GetGames(ctx context.Context, req *GetGamesReq) (*GetGamesResp, error) {
	games := make(map[int64]Game, len(req.UniverseIDs))

	// Maximum number of universe IDs is 50.
	for _, universeIDs := range lo.Chunk(req.UniverseIDs, 50) {
		resp, err := c.getGames(ctx, &GetGamesReq{UniverseIDs: universeIDs})
		if err != nil {
			return nil, err
		}

		for _, game := range resp.Games {
			games[game.ID] = game
		}
	}

	return &GetGamesResp{Games: games}, nil
}

type GetGameReq struct {
	UniverseID int64
}

type GetGameResp struct {
	Game Game `json:"game"`
}

func (c *Client) GetGame(ctx context.Context, req *GetGameReq) (*Game, error) {
	resp, err := c.getGames(ctx, &GetGamesReq{UniverseIDs: []int64{req.UniverseID}})
	if err != nil {
		return nil, err
	}

	if len(resp.Games) != 1 {
		return nil, errors.New("the number of games from roblox api is not 1")
	}
	return &resp.Games[0], nil
}

type GetGameRecommendationsReq struct {
	UniverseID string
}

type GetGameRecommendationsResp struct {
	Games []RecommendationGame `json:"games"`
	// NextPaginationKey string               `json:"nextPaginationKey"`
}

func (c *Client) GetGameRecommendations(ctx context.Context, req *GetGameRecommendationsReq) (*GetGameRecommendationsResp, error) {
	var result GetGameRecommendationsResp

	resp, err := c.games.R().
		SetContext(ctx).
		SetResult(&result).
		SetPathParam("universeID", req.UniverseID).
		SetQueryParam("urlLocale", "en_us").
		SetQueryParam("maxRows", "6").
		Get("/v1/games/recommendations/game/{universeID}")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

package roblox

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

type Config struct {
	Debug    bool
	Timeout  time.Duration
	ProxyURL string
}

type Client struct {
	apis  *resty.Client
	games *resty.Client
}

func NewClient(config Config) *Client {
	apis := resty.New().
		SetDebug(config.Debug).
		SetTimeout(config.Timeout).
		SetBaseURL("https://apis.roblox.com")

	games := resty.New().
		SetDebug(config.Debug).
		SetTimeout(config.Timeout).
		SetBaseURL("https://games.roblox.com")

	if len(config.ProxyURL) > 0 {
		apis.SetProxy(config.ProxyURL)
		games.SetProxy(config.ProxyURL)
	}

	return &Client{
		apis:  apis,
		games: games,
	}
}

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

const MaxNumberOfUniverseIDs = 50

type GetGamesReq struct {
	UniverseIDs []int64
}

type GetGamesResp struct {
	Games []Game `json:"data"`
}

func (c *Client) GetGames(ctx context.Context, req *GetGamesReq) (*GetGamesResp, error) {
	var result GetGamesResp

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

type GetGameReq struct {
	UniverseID int64
}

func (c *Client) GetGame(ctx context.Context, req *GetGameReq) (*Game, error) {
	resp, err := c.GetGames(ctx, &GetGamesReq{UniverseIDs: []int64{req.UniverseID}})
	if err != nil {
		return nil, err
	}

	if len(resp.Games) != 1 {
		return nil, errors.New("the number of games from roblox api is not 1")
	}
	return &resp.Games[0], nil
}

type GetGamesVotesReq struct {
	UniverseIDs []int64
}

type GetGamesVotesResp struct {
	GamesVotes []GameVotes `json:"data"`
}

func (c *Client) GetGamesVotes(ctx context.Context, req *GetGamesVotesReq) (*GetGamesVotesResp, error) {
	var result GetGamesVotesResp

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
		Get("/v1/games/votes")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

type GetGameRecommendationsReq struct {
	UniverseID int64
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
		SetPathParam("universeID", strconv.FormatInt(req.UniverseID, 10)).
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

package roblox

import (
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

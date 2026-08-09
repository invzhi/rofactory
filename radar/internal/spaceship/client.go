package spaceship

import (
	"context"
	"errors"
	"time"

	"github.com/go-resty/resty/v2"
)

type Config struct {
	Debug     bool
	Timeout   time.Duration
	ApiKey    string
	ApiSecret string
}

type Client struct {
	client *resty.Client
}

func NewClient(config Config) *Client {
	client := resty.New().
		SetDebug(config.Debug).
		SetTimeout(config.Timeout).
		SetHeader("X-API-Key", config.ApiKey).
		SetHeader("X-API-Secret", config.ApiSecret).
		SetBaseURL("https://spaceship.dev/api")

	return &Client{client: client}
}

const (
	DomainAvailabilityStatusAvailable         = "available"
	DomainAvailabilityStatusTaken             = "taken"
	DomainAvailabilityStatusInvalidDomainName = "invalidDomainName"
	DomainAvailabilityStatusTLDNotSupported   = "tldNotSupported"
	DomainAvailabilityStatusUnexpectedError   = "unexpectedError"
)

type CheckDomainAvailabilityResp struct {
	Domain         string `json:"domain"`
	Result         string `json:"result"`
	PremiumPricing []struct {
		Operation string  `json:"operation"`
		Price     float64 `json:"price"`
		Currency  string  `json:"currency"`
	} `json:"premiumPricing"`
}

func (c *Client) CheckDomainAvailability(ctx context.Context, domain string) (*CheckDomainAvailabilityResp, error) {
	var result CheckDomainAvailabilityResp

	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetPathParam("domain", domain).
		Get("/v1/domains/{domain}/available")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

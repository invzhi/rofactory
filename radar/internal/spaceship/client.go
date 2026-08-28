package spaceship

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/namecheap/go-spaceship-sdk/client"
)

type Config struct {
	Debug     bool
	ApiKey    string
	ApiSecret string
	ContactID string
}

type Client struct {
	contactID string

	*client.Client
	resty *resty.Client
}

func NewClient(config Config) (*Client, error) {
	client, err := client.NewClient("https://spaceship.dev/api/v1", config.ApiKey, config.ApiSecret)
	if err != nil {
		return nil, err
	}

	resty := resty.New().
		SetDebug(config.Debug).
		SetHeader("X-API-Key", config.ApiKey).
		SetHeader("X-API-Secret", config.ApiSecret).
		SetBaseURL("https://spaceship.dev/api")

	return &Client{contactID: config.ContactID, Client: client, resty: resty}, nil
}

const (
	DomainAvailabilityStatusAvailable         = "available"
	DomainAvailabilityStatusTaken             = "taken"
	DomainAvailabilityStatusInvalidDomainName = "invalidDomainName"
	DomainAvailabilityStatusTLDNotSupported   = "tldNotSupported"
	DomainAvailabilityStatusUnexpectedError   = "unexpectedError"
)

type DomainAvailability struct {
	Domain         string `json:"domain"`
	Result         string `json:"result"`
	PremiumPricing []struct {
		Operation string  `json:"operation"`
		Price     float64 `json:"price"`
		Currency  string  `json:"currency"`
	} `json:"premiumPricing"`
}

func (c *Client) CheckDomainAvailability(ctx context.Context, domain string) (*DomainAvailability, error) {
	var result DomainAvailability

	resp, err := c.resty.R().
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

type CheckDomainsAvailabilityReq struct {
	Domains []string `json:"domains"`
}

type CheckDomainsAvailabilityResp struct {
	Domains []DomainAvailability `json:"domains"`
}

func (c *Client) CheckDomainsAvailability(ctx context.Context, domains []string) (*CheckDomainsAvailabilityResp, error) {
	var result CheckDomainsAvailabilityResp

	req := CheckDomainsAvailabilityReq{
		Domains: domains,
	}

	resp, err := c.resty.R().
		SetContext(ctx).
		SetResult(&result).
		SetBody(req).
		Post("/v1/domains/available")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

type RegisterDomainReq struct {
	Domain    string
	AutoRenew bool
	Years     int
}

type PrivacyProtection struct {
	Level       string `json:"level"`
	UserConsent bool   `json:"userConsent"`
}

type Contacts struct {
	Registrant string   `json:"registrant"`
	Admin      string   `json:"admin"`
	Tech       string   `json:"tech"`
	Billing    string   `json:"billing"`
	Attributes []string `json:"attributes"`
}

type RegisterDomainRequest struct {
	AutoRenew         bool              `json:"autoRenew"`
	Years             int               `json:"years"`
	PrivacyProtection PrivacyProtection `json:"privacyProtection"`
	Contacts          Contacts          `json:"contacts"`
}

type RegisterDomainResp struct {
	AsyncOperationID string `json:"asyncOperationId"`
}

func (c *Client) RegisterDomain(ctx context.Context, req *RegisterDomainReq) (*RegisterDomainResp, error) {
	body := RegisterDomainRequest{
		AutoRenew: req.AutoRenew,
		Years:     req.Years,
		PrivacyProtection: PrivacyProtection{
			Level:       "high",
			UserConsent: true,
		},
		Contacts: Contacts{
			Registrant: c.contactID,
			Admin:      c.contactID,
			Tech:       c.contactID,
			Billing:    c.contactID,
			Attributes: []string{},
		},
	}

	resp, err := c.resty.R().
		SetContext(ctx).
		SetBody(body).
		SetPathParam("domain", req.Domain).
		Post("/v1/domains/{domain}")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	asyncOperationID := resp.Header().Get("Spaceship-Async-Operationid")
	return &RegisterDomainResp{AsyncOperationID: asyncOperationID}, nil
}

const (
	AsyncOperationStatusPending = "pending"
	AsyncOperationStatusFailed  = "failed"
	AsyncOperationStatusSuccess = "success"
)

type ObtainAsyncOperationResp struct {
	Status     string          `json:"status"`
	Type       string          `json:"type"`
	Details    json.RawMessage `json:"details"`
	CreatedAt  time.Time       `json:"createdAt"`
	ModifiedAt time.Time       `json:"modifiedAt"`
}

func (c *Client) ObtainAsyncOperation(ctx context.Context, operationID string) (*ObtainAsyncOperationResp, error) {
	var result ObtainAsyncOperationResp

	resp, err := c.resty.R().
		SetContext(ctx).
		SetResult(&result).
		SetPathParam("operationID", operationID).
		Get("/v1/async-operations/{operationID}")
	if err != nil {
		return nil, err
	}

	if resp.IsError() {
		return nil, errors.New(string(resp.Body()))
	}

	return &result, nil
}

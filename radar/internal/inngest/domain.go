package inngest

import (
	"context"
	"errors"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/zones"
	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"
	"github.com/namecheap/go-spaceship-sdk/client"

	"github.com/invzhi/rofactory/radar/internal/spaceship"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

type Website struct {
	Domain   string                         `json:"domain"`
	Snapshot sqlc.RobloxWatchedGameSnapshot `json:"snapshot"`
}

func (e *Executor) PrepareDomain(ctx context.Context, input inngestgo.Input[Website]) (any, error) {
	// TODO: support register domain in cloudflare.
	resp, err := step.Run(ctx, "register-domain-on-spaceship", func(ctx context.Context) (*spaceship.RegisterDomainResp, error) {
		return e.Spaceship.RegisterDomain(ctx, &spaceship.RegisterDomainReq{
			Domain:    input.Event.Data.Domain,
			AutoRenew: false,
			Years:     1,
		})
	})
	if err != nil {
		return nil, err
	}

	_, err = step.Run(ctx, "check-register-domain-on-spaceship", func(ctx context.Context) (*spaceship.ObtainAsyncOperationResp, error) {
		resp, err := e.Spaceship.ObtainAsyncOperation(ctx, resp.AsyncOperationID)
		if err != nil {
			return nil, err
		}

		switch resp.Status {
		case spaceship.AsyncOperationStatusPending:
			return nil, errors.New(string(resp.Details))
		case spaceship.AsyncOperationStatusFailed:
			return nil, inngestgo.NoRetryError(errors.New(string(resp.Details)))
		default:
			return resp, err
		}
	})
	if err != nil {
		return nil, err
	}

	zone, err := step.Run(ctx, "create-zone-on-cloudflare", func(ctx context.Context) (*zones.Zone, error) {
		return e.Cloudflare.Zones.New(ctx, zones.ZoneNewParams{
			Name: cloudflare.String(input.Event.Data.Domain),
			Type: cloudflare.F(zones.TypeFull),
		})
	})
	if err != nil {
		return nil, err
	}

	return step.Run(ctx, "update-name-servers-on-spaceship", func(ctx context.Context) (any, error) {
		err := e.Spaceship.UpdateDomainNameServers(ctx, input.Event.Data.Domain, client.UpdateNameserverRequest{
			Provider: client.CustomNameserverProvider,
			Hosts:    zone.NameServers,
		})
		return nil, err
	})
}

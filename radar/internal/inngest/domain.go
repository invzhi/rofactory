package inngest

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/zones"
	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"
	"github.com/namecheap/go-spaceship-sdk/client"

	"github.com/invzhi/rofactory/radar/internal/spaceship"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

type Website struct {
	ProjectName string                         `json:"projectName"`
	Domain      string                         `json:"domain"`
	Snapshot    sqlc.RobloxWatchedGameSnapshot `json:"snapshot"`
}

type CloudflareDomainPrepared struct {
	ProjectName   string      `json:"projectName"`
	RobloxGameUrl string      `json:"robloxGameUrl"`
	Zone          *zones.Zone `json:"zone"`
}

func (e *Executor) PrepareDomain(ctx context.Context, input inngestgo.Input[Website]) (any, error) {
	// TODO: support register domain in cloudflare.
	registed, err := step.Run(ctx, "check-domain-on-spaceship", func(ctx context.Context) (bool, error) {
		availability, err := e.Spaceship.CheckDomainAvailability(ctx, input.Event.Data.Domain)
		if err != nil {
			return false, err
		}

		switch availability.Result {
		case spaceship.DomainAvailabilityStatusAvailable:
			// TODO: must check the price before register.
			// availability.PremiumPricing[0].Price
			return true, nil
		case spaceship.DomainAvailabilityStatusTaken:
			_, err := e.Spaceship.GetDomainInfo(ctx, input.Event.Data.Domain)
			if err != nil {
				var apiError *client.SpaceshipApiError
				if errors.As(err, &apiError) && apiError.Status == http.StatusNotFound {
					return false, inngestgo.NoRetryError(errors.New("domain is taken"))
				}
				return false, err
			}
			return true, nil
		case spaceship.DomainAvailabilityStatusInvalidDomainName:
			return false, inngestgo.NoRetryError(errors.New("domain is invalid"))
		case spaceship.DomainAvailabilityStatusTLDNotSupported:
			return false, inngestgo.NoRetryError(errors.New("TLD is not supported"))
		case spaceship.DomainAvailabilityStatusUnexpectedError:
			return false, inngestgo.NoRetryError(errors.New("unexpected error"))
		default:
			return false, inngestgo.NoRetryError(fmt.Errorf("unknown domain availability status: %s", availability.Result))
		}
	})
	if err != nil {
		return nil, err
	}

	if !registed {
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

	_, err = step.Run(ctx, "update-name-servers-on-spaceship", func(ctx context.Context) (any, error) {
		err := e.Spaceship.UpdateDomainNameServers(ctx, input.Event.Data.Domain, client.UpdateNameserverRequest{
			Provider: client.CustomNameserverProvider,
			Hosts:    zone.NameServers,
		})
		return nil, err
	})
	if err != nil {
		return nil, err
	}

	robloxGameUrl := "https://www.roblox.com" + input.Event.Data.Snapshot.CanonicalUrlPath
	return step.Send(ctx, "send-domain-prepared", inngestgo.GenericEvent[any]{
		Name: "cloudflare/domain.prepared",
		Data: CloudflareDomainPrepared{
			ProjectName:   input.Event.Data.ProjectName,
			RobloxGameUrl: robloxGameUrl,
			Zone:          zone,
		},
	})
}

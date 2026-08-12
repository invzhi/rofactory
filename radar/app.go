package radar

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/intel"
	"github.com/cloudflare/cloudflare-go/v7/registrar"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/oklog/run"
	"github.com/samber/lo"

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/inngest"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

func domainsReport(ctx context.Context, appctx *config.AppContext, canonicalUrlPath string) string {
	tlds := []string{".wiki", ".org", ".com", ".online", ".io"}

	domains := make([]string, 0, 2*len(tlds))

	slug := strings.ToLower(path.Base(canonicalUrlPath))
	dashlessSlug := strings.ReplaceAll(slug, "-", "")
	for _, tld := range tlds {
		domains = append(domains, dashlessSlug+tld)
		domains = append(domains, slug+tld)
	}

	var text strings.Builder

	resp, err := appctx.Cloudflare.Registrar.Check(ctx, registrar.RegistrarCheckParams{
		AccountID: cloudflare.String(appctx.Conf.CloudflareAccountID),
		Domains:   cloudflare.F(domains),
	})
	if err != nil {
		fmt.Fprintf(&text, "cannot check domains availability via cloudflare: %s\n", err)
		return text.String()
	}

	for _, domain := range resp.Domains {
		if domain.Registrable {
			fmt.Fprintf(&text, "%s: Registrable\n", domain.Name)
		} else {
			resp, err := appctx.Cloudflare.Intel.Whois.Get(ctx, intel.WhoisGetParams{
				AccountID: cloudflare.String(appctx.Conf.CloudflareAccountID),
				Domain:    cloudflare.String(domain.Name),
			})
			if err != nil {
				fmt.Fprintf(&text, "%s: cannot get WHOIS registration data for the domain: %s\n", domain.Name, err)
				continue
			}

			fmt.Fprintf(&text, "%s: Registed on %s(%s)\n", domain.Name, resp.CreatedDate.Format(time.RFC3339), resp.Registrar)
		}
	}

	return text.String()
}

func newAPIServer(appctx *config.AppContext) (*http.Server, error) {
	mux := http.NewServeMux()

	mux.HandleFunc("/roblox", func(w http.ResponseWriter, r *http.Request) {
		text := r.PostFormValue("text")
		games, err := appctx.Queries.GetRobloxWatchedGameSnapshotsInLatestRun(r.Context(), "%"+text+"%")
		if err != nil {
			appctx.Logger.Error().Err(err).Msg("cannot find roblox watched game snapshots in lastest run")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		attachments := lo.Map(games, func(game sqlc.RobloxWatchedGameSnapshot, _ int) *model.MessageAttachment {
			updatedAts, err := appctx.Queries.GetRobloxWatchedGameUpdateHistory(r.Context(), game.UniverseID)
			if err != nil {
				appctx.Logger.Error().Err(err).Msg("cannot find roblox watched game update history")
			}

			var updateHistory strings.Builder
			for _, updatedAt := range updatedAts {
				updateHistory.WriteString(updatedAt.Format(time.RFC3339))
				updateHistory.WriteString("\n")
			}

			return &model.MessageAttachment{
				Fallback: game.Name,
				Title:    game.Name,
				Fields: []*model.MessageAttachmentField{
					{
						Title: "Genre",
						Value: fmt.Sprintf("%s/%s/%s", game.Genre, game.GenreL1, game.GenreL2),
						Short: true,
					},
					{
						Title: "Playing",
						Value: strconv.FormatInt(game.Playing, 10),
						Short: true,
					},
					{
						Title: "Up Vote",
						Value: strconv.FormatInt(game.TotalUpVotes, 10),
						Short: true,
					},
					{
						Title: "Down Vote",
						Value: strconv.FormatInt(game.TotalDownVotes, 10),
						Short: true,
					},
					{
						Title: "Rating",
						Value: fmt.Sprintf("%.2f", float64(game.TotalUpVotes)/float64(game.TotalUpVotes+game.TotalDownVotes)*100),
						Short: true,
					},
					{
						Title: "Created",
						Value: game.CreatedAt.Format(time.RFC3339),
						Short: true,
					},
					{
						Title: "Update History",
						Value: updateHistory.String(),
						Short: false,
					},
					{
						Title: "Domains",
						Value: domainsReport(r.Context(), appctx, game.CanonicalUrlPath),
						Short: false,
					},
				},
			}
		})

		w.Header().Add("Content-Type", "application/json")

		encoder := json.NewEncoder(w)
		err = encoder.Encode(model.CommandResponse{
			ResponseType: model.CommandResponseTypeInChannel,
			Attachments:  attachments,
		})
		if err != nil {
			appctx.Logger.Error().Err(err).Msg("cannot encode response")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	})

	return &http.Server{Addr: appctx.Conf.Address, Handler: mux}, nil
}

type App struct {
	g run.Group
}

func NewApp(appctx *config.AppContext) (*App, error) {
	var g run.Group

	ctx := context.Background()

	g.Add(run.SignalHandler(ctx, syscall.SIGINT, syscall.SIGTERM))

	// Setup API server.
	apiServer, err := newAPIServer(appctx)
	if err != nil {
		return nil, err
	}
	g.Add(apiServer.ListenAndServe, func(error) {
		_ = apiServer.Shutdown(ctx)
	})

	// Setup inngest server.
	err = inngest.LoadFunctions(appctx)
	if err != nil {
		return nil, err
	}
	inngestServer := &http.Server{Addr: appctx.Conf.InngestAddress, Handler: appctx.Inngest.Serve()}
	g.Add(inngestServer.ListenAndServe, func(err error) {
		_ = inngestServer.Shutdown(ctx)
	})

	return &App{g: g}, nil
}

func (app *App) Run() error {
	return app.g.Run()
}

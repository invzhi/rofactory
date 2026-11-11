package api

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/intel"
	"github.com/cloudflare/cloudflare-go/v7/registrar"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/samber/lo"

	"github.com/invzhi/rofactory/radar/config"
	"github.com/invzhi/rofactory/radar/internal/sqlc"
)

func domainsReport(ctx context.Context, appctx *config.AppContext, canonicalUrlPath string) string {
	tlds := []string{".wiki", ".org", ".com"}

	domains := make([]string, 0, 2*len(tlds))

	slug := strings.ToLower(path.Base(canonicalUrlPath))
	if slug == "unnamed" {
		return ""
	}

	slug = strings.TrimPrefix(slug, "1-")
	dashlessSlug := strings.ReplaceAll(slug, "-", "")
	for _, tld := range tlds {
		domains = append(domains, dashlessSlug+tld)
		if !strings.HasSuffix(dashlessSlug, "game") {
			domains = append(domains, dashlessSlug+"game"+tld)
		}
		if !strings.HasSuffix(dashlessSlug, "wiki") {
			domains = append(domains, dashlessSlug+"wiki"+tld)
		}

		domains = append(domains, slug+tld)
		if !strings.HasSuffix(slug, "-game") {
			domains = append(domains, slug+"-game"+tld)
		}
		if !strings.HasSuffix(slug, "-wiki") {
			domains = append(domains, slug+"-wiki"+tld)
		}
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

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	text := r.PostFormValue("text")
	if len(text) == 0 {
		_, _ = io.WriteString(w, "cannot search with empty text")
		return
	}

	games, err := h.Queries.SearchRobloxWatchedGameSnapshotsInLatestRun(r.Context(), "%"+text+"%")
	if err != nil || len(games) == 0 {
		_, _ = io.WriteString(w, "cannot find roblox watched game snapshots in lastest run")
		return
	}

	if len(games) > 10 {
		_, _ = io.WriteString(w, "too much games in result")
		return
	}

	// Order by playing desc.
	slices.SortFunc(games, func(a, b sqlc.RobloxWatchedGameSnapshot) int {
		return cmp.Compare(b.Playing, a.Playing)
	})

	attachments := lo.Map(games, func(game sqlc.RobloxWatchedGameSnapshot, _ int) *model.MessageAttachment {
		updatedAts, err := h.Queries.GetRobloxWatchedGameUpdateHistory(r.Context(), sqlc.GetRobloxWatchedGameUpdateHistoryParams{
			UniverseID: game.UniverseID,
			Limit:      10,
		})
		if err != nil {
			h.Logger.Error().Err(err).Msg("cannot find roblox watched game update history")
		}

		var updateHistory strings.Builder
		for _, updatedAt := range updatedAts {
			updateHistory.WriteString(updatedAt.Format(time.RFC3339))
			updateHistory.WriteString("\n")
		}

		sortDisplayNames, err := h.Queries.GetRobloxChartsGameSortDisplayNames(r.Context(), game.UniverseID)
		if err != nil {
			h.Logger.Error().Err(err).Msg("cannot find roblox charts game sort display names")
		}

		return &model.MessageAttachment{
			Fallback:  game.Name,
			Title:     game.Name,
			TitleLink: "https://www.roblox.com" + game.CanonicalUrlPath,
			Fields: []*model.MessageAttachmentField{
				{
					Title: "Playing",
					Value: strconv.FormatInt(game.Playing, 10),
					Short: true,
				},
				{
					Title: "Genre",
					Value: fmt.Sprintf("%s/%s/%s", game.Genre, game.GenreL1, game.GenreL2),
					Short: true,
				},
				{
					Title: "Up Vote",
					Value: game.TotalUpVotes,
					Short: true,
				},
				{
					Title: "Down Vote",
					Value: game.TotalDownVotes,
					Short: true,
				},
				{
					Title: "Rating",
					Value: fmt.Sprintf("%.2f", float64(game.TotalUpVotes)/float64(game.TotalUpVotes+game.TotalDownVotes)*100),
					Short: true,
				},
				{
					Title: "Favorited",
					Value: game.FavoritedCount,
					Short: true,
				},
				{
					Title: "Created",
					Value: game.CreatedAt.Format(time.RFC3339),
					Short: true,
				},
				{
					Title: "Universe ID",
					Value: strconv.FormatInt(game.UniverseID, 10),
					Short: true,
				},
				{
					Title: "Sorts",
					Value: strings.Join(sortDisplayNames, ", "),
					Short: false,
				},
				{
					Title: "Update History",
					Value: updateHistory.String(),
					Short: false,
				},
				{
					Title: "Domains",
					Value: domainsReport(r.Context(), h.AppContext, game.CanonicalUrlPath),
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
		h.Logger.Error().Err(err).Msg("cannot encode command response")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

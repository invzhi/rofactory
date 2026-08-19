package api

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/inngest/inngestgo"

	"github.com/invzhi/rofactory/radar/internal/inngest"
)

func (h *Handler) Build(w http.ResponseWriter, r *http.Request) {
	fields := strings.Fields(r.PostFormValue("text"))
	if len(fields) != 2 {
		_, _ = io.WriteString(w, "text must be <universe_id> <domain>")
		return
	}

	universeID, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		_, _ = io.WriteString(w, "cannot parse universe ID of game")
		return
	}

	snapshot, err := h.Queries.GetRobloxWatchedGameSnapshotInLatestRun(r.Context(), universeID)
	if err != nil {
		_, _ = io.WriteString(w, "cannot find roblox watched game snapshot")
		return
	}

	domain := fields[1]
	if !strings.HasSuffix(domain, ".wiki") {
		_, _ = io.WriteString(w, "domain must be .wiki")
		return
	}

	projectName := strings.ReplaceAll(strings.TrimSuffix(domain, ".wiki"), "-", "")
	_, err = h.Inngest.Send(r.Context(), inngestgo.GenericEvent[inngest.Website]{
		Name: "mattermost/command.build.received",
		Data: inngest.Website{
			ProjectName: projectName,
			Domain:      domain,
			Snapshot:    snapshot,
		},
	})
	if err != nil {
		_, _ = io.WriteString(w, "cannot send inngest event")
		return
	}

	_, _ = io.WriteString(w, "received")
}

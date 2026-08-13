package api

import (
	"io"
	"net/http"
	"strconv"
)

func (h *Handler) Disable(w http.ResponseWriter, r *http.Request) {
	text := r.PostFormValue("text")
	universeID, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		_, _ = io.WriteString(w, "cannot parse universe ID of game")
		return
	}

	affected, err := h.Queries.DisableRobloxWatchedGame(r.Context(), []int64{universeID})
	if err != nil || affected == 0 {
		_, _ = io.WriteString(w, "cannot disable roblox watched game")
		return
	}

	_, _ = io.WriteString(w, "disabled")
}

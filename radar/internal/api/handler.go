package api

import (
	"net/http"

	"github.com/invzhi/rofactory/radar/config"
)

type Handler struct {
	*config.AppContext
}

func NewHandler(appctx *config.AppContext) http.Handler {
	h := Handler{AppContext: appctx}

	mux := http.NewServeMux()

	mux.HandleFunc("/search", h.Search)
	mux.HandleFunc("/disable", h.Disable)
	mux.HandleFunc("/build", h.Build)

	return mux
}

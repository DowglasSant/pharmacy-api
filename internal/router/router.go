package router

import (
	"net/http"

	"github.com/dowglassant/pharmacy-api/internal/handler"
)

func New(h *handler.Handler, health http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", health)
	mux.HandleFunc("/medicines", h.Medicines)

	return mux
}

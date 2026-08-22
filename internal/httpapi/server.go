package httpapi

import (
	"example.com/signalarchive/internal/config"
	"example.com/signalarchive/internal/service"
	"net/http"
)

type Server struct {
	services    *service.Set
	settings    config.Settings
	exportSlots chan struct{}
}

func New(services *service.Set, settings config.Settings) http.Handler {
	server := &Server{services: services, settings: settings, exportSlots: make(chan struct{}, settings.ExportSlots)}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", server.health)
	mux.HandleFunc("/v1/records", server.records)
	mux.HandleFunc("/v1/archive/export", server.export)
	mux.HandleFunc("/v1/records/", server.review)
	return server.withMiddleware(mux)
}

package main

import (
	"flag"
	"log"
	"net/http"

	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/config"
	"example.com/signalarchive/internal/httpapi"
	"example.com/signalarchive/internal/service"
	"example.com/signalarchive/internal/store"
)

func main() {
	address := flag.String("addr", "127.0.0.1:18081", "HTTP listen address")
	flag.Parse()
	settings := config.Default()
	settings.Address = *address
	repository := store.NewMemory()
	services := service.NewSet(repository, clock.Real{})
	handler := httpapi.New(services, settings)
	log.Printf("signal archive listening on %s", settings.Address)
	if err := http.ListenAndServe(settings.Address, handler); err != nil {
		log.Fatal(err)
	}
}

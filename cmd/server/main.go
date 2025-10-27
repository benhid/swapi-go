package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/benhid/swapi-go/internal/client"
	"github.com/benhid/swapi-go/internal/handler"
)

func main() {
	addr := flag.String("addr", ":6969", "Server address")
	swapiURL := flag.String("swapi", "https://swapi.dev/api", "Base URL of the SWAPI")
	refreshInterval := flag.Duration("refresh", 1*time.Hour, "Cache refresh interval")
	preloadTimeout := flag.Duration("preload", 20*time.Second, "FetchAll timeout duration")
	flag.Parse()

	log.Printf("Starting server")

	// Create SWAPI client
	svc, err := client.NewClient(*swapiURL)
	if err != nil {
		log.Fatalf("failed to initialize client: %v", err)
	}

	// Fetch all data for the first time and populate cache
	preloadCtx, cancelPreload := context.WithTimeout(context.Background(), *preloadTimeout)
	defer cancelPreload()

	go func() {
		if err := svc.FetchAll(preloadCtx); err != nil {
			log.Printf("Cache failed: %v", err)
		} else {
			log.Println("Cache completed successfully")
		}
	}()

	// Refresh cache periodically
	refreshCtx, cancelRefresh := context.WithCancel(context.Background())
	defer cancelRefresh()
	svc.Refresh(refreshCtx, *refreshInterval)

	// Setup HTTP server
	h := handler.NewHandler(svc)
	srv := &http.Server{
		Addr:    *addr,
		Handler: h.Routes(),
	}

	// Run server in background
	go func() {
		log.Printf("Server listening on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server listen error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit // Block until a signal is received

	log.Println("Shutting down server...")
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Server exited gracefully")
}

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wordpicker/server/internal/api"
	"wordpicker/server/internal/config"
	"wordpicker/server/internal/db"
)

func main() {
	cfg := config.Load()

	database, err := db.OpenDefault(cfg.DataDir)
	if err != nil {
		log.Fatalf("[WordPicker] failed to open database: %v", err)
	}
	defer database.Close()

	handler := api.NewHandler(database, cfg)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("[WordPicker] Go server (FSRS-5) listening on http://0.0.0.0:%d (dataDir=%s)", cfg.Port, cfg.DataDir)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[WordPicker] server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Printf("[WordPicker] shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[WordPicker] shutdown error: %v", err)
	}
}

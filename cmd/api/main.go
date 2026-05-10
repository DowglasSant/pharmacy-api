package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dowglassant/pharmacy-api/internal/db"
	"github.com/dowglassant/pharmacy-api/internal/handler"
	"github.com/dowglassant/pharmacy-api/internal/repository"
	"github.com/dowglassant/pharmacy-api/internal/router"
	"github.com/dowglassant/pharmacy-api/internal/service"
)

func main() {
	database := db.Connect()
	defer database.Close()

	db.CreateTable(database)

	repo := repository.NewMedicineRepository(database)
	svc := service.NewMedicineService(repo)
	h := handler.New(svc)

	health := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := database.Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "unavailable"})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router.New(h, health),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Println("server running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("forced shutdown:", err)
	}
	log.Println("server stopped")
}

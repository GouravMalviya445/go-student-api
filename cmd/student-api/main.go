package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GouravMalviya445/students-api/internal/config"
	"github.com/GouravMalviya445/students-api/internal/http/handlers/student"
	"github.com/GouravMalviya445/students-api/internal/storage/sqlite"
)

func main() {
	// load config
	cfg := config.MustLoad()

	// database setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info(
		"Storage Initialized",
		slog.String("env", cfg.Env),
	)

	// setup router
	router := http.NewServeMux()
	fs := http.FileServer(http.Dir("./static"))

	// all routes
	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetAll(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteById(storage))
	router.HandleFunc("PUT /api/students/{id}", student.UpdateById(storage))

	router.Handle("/static/", http.StripPrefix("/static/", fs))

	// setup server
	server := http.Server{
		Handler: router,
		Addr:    cfg.Addr,
	}

	slog.Info("Server started", slog.String("address", cfg.Addr))

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("Failed to start server")
		}
	}()

	<-done

	slog.Info("Shutting down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Failed to shutdown server: ",
			slog.String("error", err.Error()),
		)
	}

	slog.Info("Server shutdown successfully")

}

package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/syedsohel22/students-api/internal/config"
	"github.com/syedsohel22/students-api/internal/http/handlers/student"
)

func main() {

	fmt.Println("welcome to student api")

	// load config

	cfg := config.MustLoad()
	// add logger if needed

	// database setup

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /api/v1/students", student.New())

	// setup server

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("starting server", slog.String("address", cfg.Addr))

	fmt.Println("server started")

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()

		if err != nil {
			log.Fatal("failed to start server", err)
		}
	}()

	<-done

	slog.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	err := server.Shutdown(ctx)

	if err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}

	slog.Info("server shutdown gracefully")

}

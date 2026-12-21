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

	"github.com/harry-sketch/students-api/internal/config"
	"github.com/harry-sketch/students-api/internal/http/handlers/student"
	"github.com/harry-sketch/students-api/internal/storage/sqlite"
)

func main() {

	config := config.MustLoad()

	storage, err := sqlite.New(*config)

	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Storage initialized", slog.String("env", config.Env))

	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/student/{id}", student.GetByid(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))

	server := http.Server{
		Addr:    config.Address,
		Handler: router,
	}

	slog.Info("Server is running", slog.String("Address", config.Address))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatal("Failed in starting server")
		}
	}()

	<-done

	cxt, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	if err := server.Shutdown(cxt); err != nil {
		slog.Error("Faled to shutdown server", slog.String("Falied", err.Error()))
	}

	slog.Info("Server shutdown gracefully")

}

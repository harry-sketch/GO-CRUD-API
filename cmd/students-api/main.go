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
)

func main() {

	config := config.MustLoad()

	router := http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello world from go-lang"))
	})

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

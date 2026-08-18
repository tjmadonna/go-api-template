package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tjmadonna/go-api-template/cmd/api/application"
)

func main() {
	// parse the command-line flags
	envPath := flag.String("env", ".env", "Path to the environment file")
	flag.Parse()

	// parse the environment file
	env, err := parseEnv(*envPath)
	if err != nil {
		logger := newLogger(env.logLevel)
		logger.Error(err.Error())
		os.Exit(1)
	}

	// create a new logger
	logger := newLogger(env.logLevel)

	// create the application
	app := application.Application{
		Logger: logger,
	}

	// create the http server
	addr := fmt.Sprintf(":%d", env.port)
	srv := &http.Server{
		Addr:           addr,
		MaxHeaderBytes: 524288, // 0.5 MB
		Handler:        createRoutes(&app),
		ErrorLog:       slog.NewLogLogger(logger.Handler(), slog.LevelError),
		IdleTimeout:    time.Minute,
		ReadTimeout:    5 * time.Second,
		WriteTimeout:   10 * time.Second,
	}

	// server run context
	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	// listen for syscall signals for process to interrupt/quit
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	go func() {
		// wait for a signal to be received on the channel
		<-sig

		// shutdown signal with grace period of 30 seconds
		shutdownCtx, shutdownStopCtx := context.WithTimeout(serverCtx, 30*time.Second)
		go func() {
			<-shutdownCtx.Done()
			if shutdownCtx.Err() == context.DeadlineExceeded {
				log.Fatal("graceful shutdown timed out.. forcing exit.")
			}
		}()

		// trigger graceful shutdown
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatal(err)
		}

		// handle any cleanup tasks here

		// clean up the server context
		shutdownStopCtx()
		serverStopCtx()
	}()

	// start the server
	logger.Info("starting server", slog.String("addr", addr))
	err = srv.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		logger.Error("server error", slog.String("error", err.Error()))
	}

	// wait for server context to be stopped
	<-serverCtx.Done()
	logger.Info("stopped server")
}

// newLogger creates a new slog.Logger with the specified log level
func newLogger(logLevel slog.Level) *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     logLevel,
	}))
}

package web

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type Server struct {
	port     string
	handlers Handlers
}

func NewServer(port int, handlers Handlers) *Server {
	return &Server{
		port:     fmt.Sprintf(":%v", port),
		handlers: handlers,
	}
}

func (server *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.Handle("/", server.handlers.MarkdownHandler)

	httpServer := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 16,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}

	listener, err := net.Listen("tcp", server.port)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info(fmt.Sprintf("Server started: http://localhost%v", server.port))

	errs := make(chan error, 1)
	go func() {
		errs <- httpServer.Serve(listener)
	}()

	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}

	slog.Info("Server shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return httpServer.Shutdown(shutdownCtx)
}

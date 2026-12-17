// Package server serves the entire backend
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"github.com/gopher-social/internal/store"
)

type Server struct {
	Port string

	Router *chi.Mux
	Logger *zap.Logger
}

func New(port string, logger *zap.Logger, store store.Store) *Server {
	s := &Server{
		Port:   port,
		Router: chi.NewRouter(),
		Logger: logger,
	}

	s.setupMiddleware()
	s.setupRoutes(store)

	return s
}

func (s *Server) setupMiddleware() {
	s.Router.Use(middleware.Logger)
	s.Router.Use(middleware.Recoverer)
	s.Router.Use(middleware.Timeout(60 * time.Second))
}

func (s *Server) setupRoutes(_ store.Store) {
	s.Router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		msg := map[string]string{
			"status": "online",
		}

		json.NewEncoder(w).Encode(msg)
	})

}

func (s *Server) Run(ctx context.Context) error {
	defer s.Logger.Sync()
	s.Logger.Info("starting server", zap.String("Port", s.Port))

	// for simple applications that doesn't need any gracefull shutdown
	// if err := http.ListenAndServe(":"+s.Port, s.Router); err != nil {
	// 	s.Logger.Error("Server starting failed", zap.Error(err))
	// 	return err
	// }

	errChan := make(chan error, 1)
	srv := &http.Server{
		Addr:              ":" + s.Port,
		Handler:           s.Router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}

	go func() {
		errChan <- srv.ListenAndServe()
	}()

	select {
	case err := <-errChan:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		s.Logger.Error("server failed", zap.Error(err))
		return err

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}

		err := <-errChan
		if errors.Is(err, http.ErrServerClosed) {
			s.Logger.Error("server closed", zap.Error(err))
			return nil
		}

		return err
	}
}

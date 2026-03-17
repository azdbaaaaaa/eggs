package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"screenplay/internal/config"
	"screenplay/internal/handler"
)

// Server wraps the HTTP server and router.
type Server struct {
	httpServer *http.Server
	engine     *gin.Engine
}

// New creates a new Server with basic middleware and health endpoint.
func New(cfg *config.Config) (*Server, error) {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// TODO: add logging, auth, CORS middlewares similar to lemon.

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API group
	api := r.Group("/api")

	// Placeholder project handler (services/repositories not wired yet).
	projectHandler := handler.NewProjectHandler(nil)
	projectHandler.RegisterRoutes(api)

	s := &http.Server{
		Handler: r,
	}

	return &Server{
		httpServer: s,
		engine:     r,
	}, nil
}

// Run starts the HTTP server and blocks until context is cancelled.
func (s *Server) Run(ctx context.Context, addr string) error {
	s.httpServer.Addr = addr

	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		// graceful shutdown
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 0)
		defer cancel()
		_ = s.httpServer.Shutdown(shutdownCtx)
		return nil
	case err := <-errCh:
		return err
	}
}

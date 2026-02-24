package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/Roh-Bot/tunnel-relay/internal/hub"
	"github.com/Roh-Bot/tunnel-relay/pkg/appcontext"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Server struct {
	AppCtx *appcontext.ApplicationContext
	Router *echo.Echo
	Server *http.Server
	Hub    *hub.Hub
}

func NewServer(appCtx *appcontext.ApplicationContext) *Server {
	e := echo.New()
	newHub := hub.NewHub(appCtx)

	s := &Server{
		AppCtx: appCtx,
		Router: e,
		Hub:    newHub,
	}

	s.Server = &http.Server{
		Addr:         "0.0.0.0:8000",
		Handler:      e,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

func (s *Server) Run() {
	s.registerMiddlewares()
	s.registerHandlers()

	s.AppCtx.Go(s.Hub.Run)
	s.AppCtx.Go(func() {
		if err := s.Server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	})

	<-s.AppCtx.Context().Done()

	if err := s.Shutdown(); err != nil {
		log.Println("An error occurred while shutting down the server")
	}

	log.Println("Server shutdown completed")
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(s.AppCtx.Context(), 10*time.Second)
	defer cancel()

	return s.Server.Shutdown(ctx)
}

func (s *Server) registerHandlers() {
	// Create the main API group
	apiGroup := s.Router.Group("/api")

	apiGroup.GET("/health", s.Health)
	apiGroup.GET("/clients", s.GetClients)

	wsGroup := s.Router.Group("/ws")
	wsGroup.GET("/client", s.ClientWS)
	wsGroup.GET("/admin", s.AdminWS)
}

func (s *Server) registerMiddlewares() {
	s.Router.Use(middleware.Recover())
}

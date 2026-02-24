package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (s *Server) Health(ctx *echo.Context) error {
	return ctx.NoContent(http.StatusOK)
}

package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (s *Server) Health(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

package api

import (
	"net/http"

	"github.com/Roh-Bot/tunnel-relay/internal/hub"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (s *Server) ClientWS(c *echo.Context) error {
	id := c.QueryParam("id")
	if id == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "id required"})
	}

	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	client := hub.NewClient(id, conn, s.Hub)
	s.Hub.Register(client)
	client.Start()

	return nil
}

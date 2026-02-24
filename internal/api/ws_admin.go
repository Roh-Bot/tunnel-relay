package api

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v5"
)

type AdminMessage struct {
	Target  string `json:"target"`
	Message string `json:"message"`
}

func (s *Server) AdminWS(c *echo.Context) error {
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	defer func(conn *websocket.Conn) {
		err := conn.Close()
		if err != nil {
			log.Println(err)
			return
		}
	}(conn)

	for {
		select {
		case <-s.AppCtx.Context().Done():
			return nil
		default:
			var msg AdminMessage
			if err := conn.ReadJSON(&msg); err != nil {
				break
			}

			if msg.Target == "*" {
				s.Hub.Broadcast([]byte(msg.Message))
				continue
			}

			ok := s.Hub.SendToClient(msg.Target, []byte(msg.Message))
			if !ok {
				resp := map[string]string{"error": "client not connected"}
				b, _ := json.Marshal(resp)
				err := conn.WriteMessage(websocket.TextMessage, b)
				if err != nil {
					log.Println(err)
					return err
				}
			}
		}
	}
}

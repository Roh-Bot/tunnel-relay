package hub

import (
	"log"
	"sync"
	"time"

	"github.com/Roh-Bot/tunnel-relay/pkg/appcontext"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 30 * time.Second
)

type Client struct {
	appCtx *appcontext.ApplicationContext

	id        string
	conn      *websocket.Conn
	hub       *Hub
	send      chan []byte
	closeOnce sync.Once
}

func NewClient(id string, conn *websocket.Conn, hub *Hub) *Client {
	return &Client{
		id:     id,
		conn:   conn,
		hub:    hub,
		appCtx: hub.appCtx,
		send:   make(chan []byte, 256),
	}
}

func (c *Client) Start() {
	c.appCtx.Go(c.readPump)
	c.appCtx.Go(c.writePump)
}

func (c *Client) readPump() {
	defer func() {
		log.Printf("[READ_PUMP][client=%s] exiting read loop", c.id)
		c.hub.Unregister(c)
		log.Printf("[READ_PUMP][client=%s] unregisterd read loop", c.id)
		c.close()
		log.Printf("[READ_PUMP][client=%s] closed client read loop", c.id)
		log.Printf("[READ_PUMP][client=%s] exited read loop", c.id)
	}()

	c.conn.SetReadLimit(512)
	err := c.conn.SetReadDeadline(time.Now().Add(pongWait))
	if err != nil {
		log.Println(err)
		return
	}
	c.conn.SetPongHandler(func(string) error {
		err := c.conn.SetReadDeadline(time.Now().Add(pongWait))
		if err != nil {
			log.Println(err)
			return err
		}
		return nil
	})

	for {
		select {
		case <-c.appCtx.Context().Done():
			log.Printf("[READ_PUMP][client=%s] closing reader", c.id)
			return
		default:
			if _, _, err := c.conn.ReadMessage(); err != nil {
				log.Printf("[READ_PUMP][client=%s] read error: %v", c.id, err)
				return
			}
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		log.Printf("[WRITE_PUMP][client=%s] stopping writePump", c.id)
		ticker.Stop()
		c.close()
		log.Printf("[WRITE_PUMP][client=%s] stopped writePump", c.id)
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				log.Printf("[WRITE_PUMP][client=%s] send channel closed", c.id)
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			err := c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err != nil {
				log.Printf("[WRITE_PUMP][client=%s] write message deadline error: %v", c.id, err)
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("[WRITE_PUMP][client=%s] write message error: %v", c.id, err)
				return
			}
		case <-ticker.C:
			err := c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err != nil {
				log.Printf("[WRITE_PUMP][client=%s] write ticker deadline error: %v", c.id, err)
				return
			}
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("[WRITE_PUMP][client=%s] ping error: %v", c.id, err)
				return
			}
		case <-c.appCtx.Context().Done():
			log.Printf("[WRITE_PUMP][client=%s] closing writer", c.id)
			return
		}
	}
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		log.Printf("[CLIENT_CLOSE][client=%s] closing client resources", c.id)

		close(c.send)

		if err := c.conn.Close(); err != nil {
			log.Printf("[CLIENT_CLOSE][client=%s] conn.Close error: %v", c.id, err)
		}
	})
}

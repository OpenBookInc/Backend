package ws

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"

	"github.com/openbook/app-server/internal/msglog"
	"github.com/openbook/app-server/internal/validate"
	"github.com/openbook/shared/utils"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
	sendBufSize    = 256
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	userID utils.UUID
	send   chan []byte
	subs   map[Channel]bool // channel → subscribed; accessed only from ReadPump goroutine
}

func newClient(hub *Hub, conn *websocket.Conn, userID utils.UUID) *Client {
	return &Client{
		hub:    hub,
		conn:   conn,
		userID: userID,
		send:   make(chan []byte, sendBufSize),
		subs:   make(map[Channel]bool),
	}
}

// ReadPump reads messages from the WebSocket connection and handles
// subscribe/unsubscribe actions.
func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("ws: read error for user %s: %v", c.userID, err)
			}
			return
		}
		msglog.WS("recv", c.userID.String(), raw)

		var msg ClientMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Printf("ws: invalid message from user %s: %v", c.userID, err)
			continue
		}
		if err := validate.Struct(&msg); err != nil {
			log.Printf("ws: malformed message from user %s: %v", c.userID, err)
			continue
		}

		switch msg.Action {
		case ActionSubscribe:
			c.handleSubscribe(msg.Channel)
		case ActionUnsubscribe:
			c.handleUnsubscribe(msg.Channel)
		default:
			log.Printf("ws: unknown action %q from user %s", msg.Action, c.userID)
			c.sendServerMessage(ChannelSystem, MessageTypeError, ErrorData{
				ErrorDescription: "unknown action: " + string(msg.Action),
			})
		}
	}
}

func (c *Client) handleSubscribe(channel Channel) {
	if !isValidClientChannel(channel) {
		log.Printf("ws: user %s tried to subscribe to invalid channel %q", c.userID, channel)
		c.sendServerMessage(ChannelSystem, MessageTypeError, ErrorData{
			ErrorDescription: "invalid channel: " + string(channel),
		})
		return
	}
	if c.subs[channel] {
		log.Printf("ws: duplicate subscribe to %s from user %s", channel, c.userID)
		c.sendServerMessage(ChannelSystem, MessageTypeError, ErrorData{
			ErrorDescription: "already subscribed to channel " + string(channel),
		})
		return
	}
	c.subs[channel] = true
	c.hub.subscribe <- subscription{client: c, channel: channel, subscribe: true}
	c.sendServerMessage(ChannelSystem, MessageTypeSubscribed, SubscriptionData{Channel: channel})
}

func (c *Client) handleUnsubscribe(channel Channel) {
	if !isValidClientChannel(channel) {
		c.sendServerMessage(ChannelSystem, MessageTypeError, ErrorData{
			ErrorDescription: "invalid channel: " + string(channel),
		})
		return
	}
	if !c.subs[channel] {
		log.Printf("ws: dropped duplicate unsubscribe from %s from user %s", channel, c.userID)
		return
	}
	delete(c.subs, channel)
	c.hub.subscribe <- subscription{client: c, channel: channel, subscribe: false}
	c.sendServerMessage(ChannelSystem, MessageTypeUnsubscribed, SubscriptionData{Channel: channel})
}

func (c *Client) sendServerMessage(channel Channel, msgType MessageType, data any) {
	msg := ServerMessage{Channel: channel, Type: msgType, Data: data}
	raw, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws: failed to marshal server message: %v", err)
		return
	}
	msglog.WS("send", c.userID.String(), raw)
	select {
	case c.send <- raw:
	default:
		log.Printf("ws: dropping system message for user %s (buffer full)", c.userID)
	}
}

// WritePump writes messages from the send channel to the WebSocket connection.
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

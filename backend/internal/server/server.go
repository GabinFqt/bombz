// Package server exposes rooms over HTTP and WebSocket, and serves the client.
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"bombs/internal/room"
)

const (
	maxMessage   = 4 << 10
	authTimeout  = 10 * time.Second
	writeTimeout = 10 * time.Second
	// Phones and proxies drop silent connections: ping often enough.
	pingEvery = 20 * time.Second
	pongLimit = 45 * time.Second
)

// New returns the handler of the whole site. Files in static are served at /.
func New(hub *room.Hub, static http.Handler) http.Handler {
	s := &server{hub: hub}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", s.create)
	mux.HandleFunc("POST /api/rooms/{code}/players", s.join)
	mux.HandleFunc("GET /ws", s.socket)
	mux.Handle("/", static)
	return mux
}

type server struct {
	hub *room.Hub
	// The zero upgrader only accepts pages of the same origin.
	upgrader websocket.Upgrader
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	rm, err := s.hub.Create()
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "busy")
		return
	}
	s.seat(w, r, rm)
}

func (s *server) join(w http.ResponseWriter, r *http.Request) {
	rm := s.hub.Find(r.PathValue("code"))
	if rm == nil {
		fail(w, http.StatusNotFound, "notFound")
		return
	}
	s.seat(w, r, rm)
}

func (s *server) seat(w http.ResponseWriter, r *http.Request, rm *room.Room) {
	var body struct{ Name string }
	// The name is optional: a missing or broken body gets a default one.
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMessage)).Decode(&body)
	token, err := rm.Join(body.Name)
	if errors.Is(err, room.ErrFull) {
		fail(w, http.StatusConflict, "full")
		return
	}
	reply(w, http.StatusOK, map[string]string{"code": rm.Code, "token": token})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, reason string) {
	reply(w, status, map[string]string{"error": reason})
}

func (s *server) socket(w http.ResponseWriter, r *http.Request) {
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already replied
	}
	defer ws.Close()
	ws.SetReadLimit(maxMessage)

	// The token travels in the first message, not in the URL, to stay out of
	// the access logs.
	var auth struct{ Code, Token string }
	_ = ws.SetReadDeadline(time.Now().Add(authTimeout))
	if ws.ReadJSON(&auth) != nil {
		return
	}
	c := newConn(ws)
	go c.write()
	defer c.shut()

	var player *room.Player
	rm, ok := s.hub.Find(auth.Code), false
	if rm != nil {
		player, ok = rm.Connect(auth.Token, c)
	}
	if !ok {
		c.Send([]byte(`{"type":"gone"}`))
		c.Close()
		<-c.written
		return
	}
	defer rm.Disconnect(player, c)

	alive := func(string) error { return ws.SetReadDeadline(time.Now().Add(pongLimit)) }
	ws.SetPongHandler(alive)
	_ = alive("")
	for {
		_, message, err := ws.ReadMessage()
		if err != nil {
			return
		}
		var cmd room.Command
		if json.Unmarshal(message, &cmd) != nil {
			continue
		}
		rm.Handle(player, cmd)
	}
}

// conn is a room.Conn over a WebSocket. Rooms send whole states, so when the
// network is slow only the latest one matters: it replaces the one waiting.
type conn struct {
	ws      *websocket.Conn
	mu      sync.Mutex
	next    []byte
	wake    chan struct{}
	closing chan struct{} // send what is waiting, then close
	once    sync.Once
	dead    chan struct{} // the reader is gone
	written chan struct{} // the writer is gone
}

func newConn(ws *websocket.Conn) *conn {
	return &conn{ws: ws, wake: make(chan struct{}, 1), closing: make(chan struct{}), dead: make(chan struct{}), written: make(chan struct{})}
}

func (c *conn) Send(message []byte) {
	c.mu.Lock()
	c.next = message
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *conn) Close() { c.once.Do(func() { close(c.closing) }) }

func (c *conn) shut() { close(c.dead) }

func (c *conn) write() {
	ping := time.NewTicker(pingEvery)
	defer func() {
		ping.Stop()
		c.ws.Close() // also wakes the reader up
		close(c.written)
	}()
	for {
		var err error
		select {
		case <-c.dead:
			return
		case <-c.wake:
			err = c.flush()
		case <-ping.C:
			err = c.ws.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout))
		case <-c.closing:
			if err = c.flush(); err == nil {
				bye := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
				_ = c.ws.WriteControl(websocket.CloseMessage, bye, time.Now().Add(writeTimeout))
			}
			return
		}
		if err != nil {
			log.Printf("websocket: %v", err)
			return
		}
	}
}

func (c *conn) flush() error {
	c.mu.Lock()
	message := c.next
	c.next = nil
	c.mu.Unlock()
	if message == nil {
		return nil
	}
	_ = c.ws.SetWriteDeadline(time.Now().Add(writeTimeout))
	return c.ws.WriteMessage(websocket.TextMessage, message)
}

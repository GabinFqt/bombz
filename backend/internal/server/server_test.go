package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gorilla/websocket"

	"bombs/internal/room"
)

func start(t *testing.T) string {
	t.Helper()
	static, err := Static(fstest.MapFS{
		"index.html":      {Data: []byte("<!doctype html>" + strings.Repeat("bombz ", 100))},
		"assets/app-1.js": {Data: []byte("1")},
		"app.webmanifest": {Data: []byte("{}")},
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(room.NewHub(), static))
	t.Cleanup(srv.Close)
	return srv.URL
}

func post(t *testing.T, url string) (status int, body map[string]string) {
	t.Helper()
	res, err := http.Post(url, "application/json", strings.NewReader(`{"name":"Léa"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, body
}

type client struct {
	t  *testing.T
	ws *websocket.Conn
}

func dial(t *testing.T, url, code, token string) client {
	t.Helper()
	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(url, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.Close() })
	c := client{t, ws}
	c.send(map[string]any{"code": code, "token": token})
	return c
}

func (c client) send(v any) {
	c.t.Helper()
	if err := c.ws.WriteJSON(v); err != nil {
		c.t.Fatal(err)
	}
}

// until reads messages until one satisfies ok.
func (c client) until(ok func(m map[string]any) bool) map[string]any {
	c.t.Helper()
	_ = c.ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		var m map[string]any
		if err := c.ws.ReadJSON(&m); err != nil {
			c.t.Fatal(err)
		}
		if ok(m) {
			return m
		}
	}
}

func TestAGameOverTheNetwork(t *testing.T) {
	url := start(t)
	_, host := post(t, url+"/api/rooms")
	_, guest := post(t, url+"/api/rooms/"+host["code"]+"/players")
	a, b := dial(t, url, host["code"], host["token"]), dial(t, url, host["code"], guest["token"])
	b.until(func(m map[string]any) bool { return len(m["players"].([]any)) == 2 })
	a.until(func(m map[string]any) bool {
		players := m["players"].([]any)
		return len(players) == 2 && players[1].(map[string]any)["online"] == true
	})
	if err := a.ws.WriteMessage(websocket.TextMessage, []byte(`{"type":`)); err != nil { // must be survived
		t.Fatal(err)
	}
	a.send(map[string]any{"type": "start"})
	playing := func(m map[string]any) bool { return m["phase"] == "playing" }
	if m := a.until(playing); m["bomb"] == nil || m["manual"] != nil {
		t.Error("the host must be defusing")
	}
	if m := b.until(playing); m["bomb"] != nil || m["manual"] == nil {
		t.Error("the guest must have the manual")
	}
	again := dial(t, url, host["code"], guest["token"])
	if m := again.until(playing); m["bomb"] != nil || m["manual"] == nil {
		t.Error("the guest must still have the manual after coming back")
	}
	_ = b.ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		if _, _, err := b.ws.ReadMessage(); err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				t.Errorf("the replaced connection must be closed cleanly: %v", err)
			}
			break
		}
	}
}

func TestStrangersAreTurnedAway(t *testing.T) {
	url := start(t)
	if status, body := post(t, url+"/api/rooms/0000/players"); status != http.StatusNotFound || body["error"] != "notFound" {
		t.Errorf("unknown room: %d %v", status, body)
	}
	_, host := post(t, url+"/api/rooms")
	for _, token := range []string{"", "wrong"} {
		dial(t, url, host["code"], token).until(func(m map[string]any) bool { return m["type"] == "gone" })
	}
	for range 7 {
		post(t, url+"/api/rooms/"+host["code"]+"/players")
	}
	if status, body := post(t, url+"/api/rooms/"+host["code"]+"/players"); status != http.StatusConflict || body["error"] != "full" {
		t.Errorf("full room: %d %v", status, body)
	}
	header := http.Header{"Origin": {"https://elsewhere.example"}}
	if _, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(url, "http")+"/ws", header); err == nil {
		t.Error("another site opened a socket")
	}
}

func TestStaticFiles(t *testing.T) {
	url := start(t)
	for path, cache := range map[string]string{"/": "no-cache", "/assets/app-1.js": "public, max-age=31536000, immutable"} {
		req, _ := http.NewRequest("GET", url+path, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		res, err := http.DefaultTransport.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 || res.Header.Get("Cache-Control") != cache {
			t.Errorf("%s: %d, cache %q", path, res.StatusCode, res.Header.Get("Cache-Control"))
		}
		if zipped := res.Header.Get("Content-Encoding") == "gzip"; zipped != (path == "/") {
			t.Errorf("%s: gzip %v", path, zipped)
		}
	}
	if res, err := http.Get(url + "/app.webmanifest"); err != nil || res.Header.Get("Content-Type") != "application/manifest+json" {
		t.Error("browsers must recognize the manifest")
	}
	if res, err := http.Get(url + "/nope"); err != nil || res.StatusCode != http.StatusNotFound {
		t.Error("unknown files must give a 404")
	}
}

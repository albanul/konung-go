package netplay

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// The browsers' transport on the game port: GET /info answers the session
// (readable from any page), a client joins over WebSocket and plays with a
// TCP client on the same server, and DiscoverHTTP finds the server.
func TestWebSocketAndInfo(t *testing.T) {
	s := startServer(t, ServerConfig{Name: "Тест"})
	addr := s.Addr().String()

	resp, err := http.Get("http://" + addr + "/info")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("/info: %d, CORS %q", resp.StatusCode, resp.Header.Get("Access-Control-Allow-Origin"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	found := DiscoverHTTP(ctx, []string{addr, "127.0.0.1:1"})
	if len(found) != 1 || found[0].Addr != addr || found[0].Session.Name != "Тест" {
		t.Fatalf("DiscoverHTTP = %+v", found)
	}

	web, err := Dial("ws://"+addr+"/", JoinInfo{Name: "Ivar", Model: 1}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer web.Close()
	tcp := dial(t, s, "Olaf", 1)
	if err := web.ChatTeam("за мной"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{web, tcp} {
		var chat ChatPayload
		if waitFor(t, c.Conn, MsgChat).Decode(&chat); chat.Text != "за мной" || chat.Name != "Ivar" {
			t.Errorf("chat = %+v", chat)
		}
	}
	if n := len(s.Session().Players); n != 2 {
		t.Errorf("%d players, want the WebSocket and the TCP one", n)
	}
	// Leaving over WebSocket is seen.
	web.Close()
	var left PlayerLeftPayload
	if waitFor(t, tcp.Conn, MsgPlayerLeft).Decode(&left); left.ID != web.PlayerID {
		t.Errorf("player-left = %q", left.ID)
	}
}

// Close ends WebSocket players too.
func TestWebSocketServerClose(t *testing.T) {
	s, err := Listen("127.0.0.1:0", ServerConfig{})
	if err != nil {
		t.Fatal(err)
	}
	web, err := Dial("ws://"+s.Addr().String()+"/", JoinInfo{Name: "Ivar", Model: 1}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan struct{})
	go func() { s.Close(); close(closed) }()
	select {
	case <-closed:
	case <-time.After(wait):
		t.Fatal("Close hung")
	}
	waitClosed(t, web.Conn)
}

// The game port answers /info and the WebSocket session; any other web
// request is refused (the page is hosted elsewhere).
func TestWebOnlyInfoAndSocket(t *testing.T) {
	s := startServer(t, ServerConfig{Name: "Тест"})
	addr := s.Addr().String()
	get := func(path string) (*http.Response, string) {
		t.Helper()
		resp, err := http.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}
	if resp, _ := get("/"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("/: %d, want 404", resp.StatusCode)
	}
	if _, body := get("/info"); !strings.Contains(body, "Тест") {
		t.Errorf("/info: %q", body)
	}
	web, err := Dial("ws://"+addr+"/", JoinInfo{Name: "Ivar", Model: 1}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	web.Close()
}

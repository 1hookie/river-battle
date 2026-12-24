package main

import (
	"context"
	"encoding/json"
	"fyne.io/fyne/v2/test"
	"net/http"
	"net/http/httptest"
	"river-war-client/internal/api"
	"testing"
)

func TestEndpoint(t *testing.T) {
	for in, want := range map[string]string{" localhost ": "http://localhost:8080", "192.168.1.12:8123": "http://192.168.1.12:8123", "https://example.com/": "https://example.com", "[::1]": "http://[::1]:8080"} {
		if got, err := endpoint(in); got != want || err != nil {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "localhost:99999", "http://user:pass@localhost", "localhost/game", "file:///tmp"} {
		if _, err := endpoint(in); err == nil {
			t.Errorf("accepted %q", in)
		}
	}
}
func TestNetworkGame(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	players := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			UserToken, GameToken, Placement string
			Bot                             bool
			Position                        *int
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if r.URL.Path == "/hello" {
			if body.Bot || len(body.UserToken) != 36 {
				t.Error("wrong player or mode")
			}
			players[body.UserToken] = false
			json.NewEncoder(w).Encode(api.HelloResponse{GameToken: "match"})
			return
		}
		if _, ok := players[body.UserToken]; !ok || body.GameToken != "match" {
			t.Error("invalid session")
		}
		switch r.URL.Path {
		case "/placement":
			players[body.UserToken] = true
		case "/shoot":
			if body.Position == nil || *body.Position != 0 {
				t.Error("missing shot")
			}
			json.NewEncoder(w).Encode(state{Result: "miss"})
			return
		case "/state":
		default:
			t.Error(r.URL.Path)
		}
		status := "wait"
		if len(players) == 2 {
			status = "battle"
			for _, ready := range players {
				if !ready {
					status = "placement"
				}
			}
		}
		json.NewEncoder(w).Encode(state{Status: status})
	}))
	defer srv.Close()
	p := a.Preferences()
	id := playerID(p, srv.URL, false)
	if id != playerID(p, srv.URL, false) || id == playerID(p, srv.URL, true) {
		t.Fatal("profile mismatch")
	}
	one := server{url: srv.URL, client: srv.Client(), player: id}
	two := one
	two.player = playerID(p, "second-device", false)
	check := func(s server, path string, v any, want string) {
		t.Helper()
		g, token, err := s.update(context.Background(), path, "match", v)
		if err != nil || token != "match" || g.Status != want || path == "shoot" && g.Result != "miss" {
			t.Fatalf("%s: %+v %v", path, g, err)
		}
	}
	check(one, "hello", nil, "wait")
	check(two, "hello", nil, "placement")
	check(one, "state", nil, "placement")
	check(one, "placement", "3:0 2:5 1:10", "placement")
	check(two, "placement", "3:0 2:5 1:10", "battle")
	check(one, "shoot", 0, "battle")
}

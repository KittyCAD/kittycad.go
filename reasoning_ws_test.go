package kittycad

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestReasoningWsPath(t *testing.T) {
	const id = "f8e50cf2-a25a-4e88-baaa-96cd5e551242"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/ws/ml/reasoning/"+id; got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			conn.Close()
		}
	}))
	defer server.Close()

	client, err := NewClient("test-token", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.WithBaseURL(strings.Replace(server.URL, "http://", "ws://", 1)); err != nil {
		t.Fatal(err)
	}
	conn, err := client.Ml.ReasoningWs(ParseUUID(id), nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

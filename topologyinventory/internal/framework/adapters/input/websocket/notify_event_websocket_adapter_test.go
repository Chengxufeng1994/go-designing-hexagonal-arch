package websocket_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	gorillawebsocket "github.com/gorilla/websocket"
	adapterinput "topologyinventory/internal/framework/adapters/input/websocket"
	adapteroutput "topologyinventory/internal/framework/adapters/output/websocket"
)

func TestNotifyEventWebSocketAdapterSendEvent(t *testing.T) {
	inputAdapter := adapterinput.NewNotifyEventWebSocketAdapter()
	outputAdapter := adapteroutput.NewNotifyEventWebSocketAdapter(inputAdapter)
	server := httptest.NewServer(http.HandlerFunc(inputAdapter.HandleConnections))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := gorillawebsocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer conn.Close()

	if err := outputAdapter.SendEvent("Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003"); err != nil {
		t.Fatalf("SendEvent() error = %v", err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatalf("SetReadDeadline() error = %v", err)
	}

	_, message, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage() error = %v", err)
	}

	want := "Adding Marketing network to router ca23800e-9b5a-11eb-a8b3-0242ac130003"
	if string(message) != want {
		t.Fatalf("expected message %q, got %q", want, string(message))
	}
}

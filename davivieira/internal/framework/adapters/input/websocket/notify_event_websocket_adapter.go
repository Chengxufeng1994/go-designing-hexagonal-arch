package websocket

import (
	"net/http"
	"sync"

	gorillawebsocket "github.com/gorilla/websocket"
)

type NotifyEventWebSocketAdapter struct {
	connections map[*gorillawebsocket.Conn]struct{}
	mutex       sync.Mutex
	upgrader    gorillawebsocket.Upgrader
}

func NewNotifyEventWebSocketAdapter() *NotifyEventWebSocketAdapter {
	return &NotifyEventWebSocketAdapter{
		connections: make(map[*gorillawebsocket.Conn]struct{}),
		upgrader: gorillawebsocket.Upgrader{
			CheckOrigin: func(_ *http.Request) bool { return true },
		},
	}
}

func (a *NotifyEventWebSocketAdapter) HandleConnections(w http.ResponseWriter, r *http.Request) {
	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	a.addConnection(conn)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			a.removeConnection(conn)
			return
		}
	}
}

func (a *NotifyEventWebSocketAdapter) Broadcast(event string) error {
	a.mutex.Lock()
	connections := make([]*gorillawebsocket.Conn, 0, len(a.connections))
	for conn := range a.connections {
		connections = append(connections, conn)
	}
	a.mutex.Unlock()

	for _, conn := range connections {
		if err := conn.WriteMessage(gorillawebsocket.TextMessage, []byte(event)); err != nil {
			a.removeConnection(conn)
			return err
		}
	}

	return nil
}

func (a *NotifyEventWebSocketAdapter) addConnection(conn *gorillawebsocket.Conn) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	a.connections[conn] = struct{}{}
}

func (a *NotifyEventWebSocketAdapter) removeConnection(conn *gorillawebsocket.Conn) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if _, ok := a.connections[conn]; ok {
		delete(a.connections, conn)
		_ = conn.Close()
	}
}

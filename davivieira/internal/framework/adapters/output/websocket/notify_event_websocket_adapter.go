package websocket

import (
	outputport "davivieira/internal/application/ports/output"
	inputwebsocket "davivieira/internal/framework/adapters/input/websocket"
)

var _ outputport.NotifyEventOutputPort = (*NotifyEventWebSocketAdapter)(nil)

type NotifyEventWebSocketAdapter struct {
	inputAdapter *inputwebsocket.NotifyEventWebSocketAdapter
}

func NewNotifyEventWebSocketAdapter(
	inputAdapter *inputwebsocket.NotifyEventWebSocketAdapter,
) *NotifyEventWebSocketAdapter {
	return &NotifyEventWebSocketAdapter{inputAdapter: inputAdapter}
}

func (a *NotifyEventWebSocketAdapter) SendEvent(event string) error {
	return a.inputAdapter.Broadcast(event)
}

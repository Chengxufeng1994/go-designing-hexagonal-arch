let socket;

function appendEvent(message) {
  const events = document.getElementById("events");
  const item = document.createElement("div");
  item.className = "event-item";
  item.textContent = message;
  events.prepend(item);
}

function connectEvents() {
  if (socket && socket.readyState === WebSocket.OPEN) {
    return;
  }

  const messageView = document.getElementById("message");
  socket = new WebSocket("ws://localhost:8080/events");

  socket.onopen = function () {
    messageView.className = "message";
    messageView.textContent = "Connected.";
  };

  socket.onmessage = function (event) {
    appendEvent(event.data);
  };

  socket.onerror = function () {
    messageView.className = "message error";
    messageView.textContent = "WebSocket error.";
  };

  socket.onclose = function () {
    messageView.className = "message";
    messageView.textContent = "Disconnected.";
  };
}

function disconnectEvents() {
  if (socket) {
    socket.close();
  }
}

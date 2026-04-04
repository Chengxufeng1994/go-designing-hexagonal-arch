const apiBase = "http://localhost:8080";

async function addNetworkToRouter() {
  const routerId = document.getElementById("routerId").value;
  const address = document.getElementById("address").value;
  const name = document.getElementById("name").value;
  const cidr = document.getElementById("cidr").value;
  const responseView = document.getElementById("response");
  const messageView = document.getElementById("message");

  const url = `${apiBase}/network/add?routerId=${encodeURIComponent(routerId)}&address=${encodeURIComponent(address)}&name=${encodeURIComponent(name)}&cidr=${encodeURIComponent(cidr)}`;
  const response = await fetch(url);
  const body = await response.text();

  if (response.ok) {
    messageView.className = "message";
    messageView.textContent = "Network added with success.";
    responseView.textContent = body;
    return;
  }

  messageView.className = "message error";
  messageView.textContent = "An error occurred while trying to add the network.";
  responseView.textContent = body;
}

async function getRouter() {
  const routerId = document.getElementById("routerId").value;
  const responseView = document.getElementById("response");
  const messageView = document.getElementById("message");

  const url = `${apiBase}/network/get?routerId=${encodeURIComponent(routerId)}`;
  const response = await fetch(url);
  const body = await response.text();

  if (response.ok) {
    messageView.className = "message";
    messageView.textContent = "Router retrieved with success.";
    responseView.textContent = body;
    return;
  }

  messageView.className = "message error";
  messageView.textContent = "An error occurred while trying to get the router.";
  responseView.textContent = body;
}

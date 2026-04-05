package main

import (
	"log"
	"net/http"

	inputport "topologyinventory/internal/application/ports/input"
	adapterinput "topologyinventory/internal/framework/adapters/input/rest"
	inputwebsocket "topologyinventory/internal/framework/adapters/input/websocket"
	outputkafka "topologyinventory/internal/framework/adapters/output/kafka"
	adapteroutput "topologyinventory/internal/framework/adapters/output/sqlite"
)

func main() {
	sqliteAdapter, err := adapteroutput.NewRouterNetworkSQLiteAdapter()
	if err != nil {
		log.Fatal(err)
	}

	websocketInputAdapter := inputwebsocket.NewNotifyEventWebSocketAdapter()
	routerNetworkUseCase := inputport.NewRouterNetworkInputPortWithNotify(
		sqliteAdapter,
		outputkafka.NewNotifyEventKafkaAdapter(
			outputkafka.DefaultConfig(),
			websocketInputAdapter,
		),
	)
	restAdapter := adapterinput.NewRouterNetworkRESTAdapter(routerNetworkUseCase)
	mux := http.NewServeMux()
	mux.HandleFunc("/network/add", restAdapter.HandleAddNetwork)
	mux.HandleFunc("/network/get", restAdapter.HandleGetRouter)
	mux.HandleFunc("/events", websocketInputAdapter.HandleConnections)

	log.Fatal(http.ListenAndServe(":8080", mux))
}

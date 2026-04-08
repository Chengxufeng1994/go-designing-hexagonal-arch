package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	inputport "topologyinventory/internal/application/ports/input"
	inputrest "topologyinventory/internal/framework/adapters/input/rest"
	inputwebsocket "topologyinventory/internal/framework/adapters/input/websocket"
	outputkafka "topologyinventory/internal/framework/adapters/output/kafka"
	outputsqlite "topologyinventory/internal/framework/adapters/output/sqlite"
)

func main() {
	sqliteStore, err := outputsqlite.NewSQLiteStore()
	if err != nil {
		log.Fatal(err)
	}

	routerManagementSQLiteAdapter := outputsqlite.NewRouterManagementSQLiteAdapter(sqliteStore)
	switchManagementSQLiteAdapter := outputsqlite.NewSwitchManagementSQLiteAdapter(sqliteStore)

	routerInputPort := inputport.NewRouterManagementInputPort(routerManagementSQLiteAdapter)
	switchInputPort := inputport.NewSwitchManagementInputPort(switchManagementSQLiteAdapter)
	networkInputPort := inputport.NewNetworkManagementInputPort(routerManagementSQLiteAdapter)

	websocketInputAdapter := inputwebsocket.NewNotifyEventWebSocketAdapter()
	routerManagementAdapter := inputrest.NewRouterManagementGenericAdapter(routerInputPort)
	switchManagementAdapter := inputrest.NewSwitchManagementGenericAdapter(
		switchInputPort,
		routerInputPort,
	)
	networkManagementAdapter := inputrest.NewNetworkManagementGenericAdapter(
		networkInputPort,
		switchInputPort,
	)
	router := mux.NewRouter()
	router.HandleFunc("/router/create", routerManagementAdapter.CreateRouter).Methods(http.MethodPost)
	router.HandleFunc("/router/retrieve/{id}", routerManagementAdapter.RetrieveRouter).Methods(http.MethodGet)
	router.HandleFunc("/router/remove/{id}", routerManagementAdapter.RemoveRouter).Methods(http.MethodGet)
	router.HandleFunc("/router/add", routerManagementAdapter.AddRouterToCoreRouter).Methods(http.MethodPost)
	router.HandleFunc("/router/remove", routerManagementAdapter.RemoveRouterFromCoreRouter).Methods(http.MethodPost)
	router.HandleFunc("/switch/retrieve/{id}", switchManagementAdapter.RetrieveSwitch).Methods(http.MethodGet)
	router.HandleFunc("/switch/create", switchManagementAdapter.CreateAndAddSwitchToEdgeRouter).Methods(http.MethodPost)
	router.HandleFunc("/switch/remove", switchManagementAdapter.RemoveSwitchFromEdgeRouter).Methods(http.MethodPost)
	router.HandleFunc("/network/add", networkManagementAdapter.AddNetworkToSwitch).Methods(http.MethodPost)
	router.HandleFunc("/network/remove", networkManagementAdapter.RemoveNetworkFromSwitch).Methods(http.MethodPost)
	router.HandleFunc("/events", websocketInputAdapter.HandleConnections)

	_ = outputkafka.NewNotifyEventKafkaAdapter(
		outputkafka.DefaultConfig(),
		websocketInputAdapter,
	)

	log.Fatal(http.ListenAndServe(":8080", router))
}

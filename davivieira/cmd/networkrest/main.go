package main

import (
	"log"
	"net/http"

	inputport "davivieira/internal/application/ports/input"
	"davivieira/internal/domain/service"
	adapterinput "davivieira/internal/framework/adapters/input/rest"
	adapteroutput "davivieira/internal/framework/adapters/output/sqlite"
)

func main() {
	sqliteAdapter, err := adapteroutput.NewRouterNetworkSQLiteAdapter()
	if err != nil {
		log.Fatal(err)
	}

	networkOperation := service.NetworkOperation{}
	routerNetworkUseCase := inputport.NewRouterNetworkInputPort(sqliteAdapter, networkOperation)
	restAdapter := adapterinput.NewRouterNetworkRESTAdapter(routerNetworkUseCase)
	mux := http.NewServeMux()
	mux.HandleFunc("/network/add", restAdapter.HandleAddNetwork)

	log.Fatal(http.ListenAndServe(":8080", mux))
}

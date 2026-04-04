package main

import (
	"fmt"
	"log"

	inputport "davivieira/internal/application/ports/input"
	"davivieira/internal/domain/service"
	adapterinput "davivieira/internal/framework/adapters/input/stdin"
	adapteroutput "davivieira/internal/framework/adapters/output/file"
)

func main() {
	fileAdapter := adapteroutput.NewRouterNetworkFileAdapter()
	networkOperation := service.NetworkOperation{}
	routerNetworkUseCase := inputport.NewRouterNetworkInputPort(fileAdapter, networkOperation)
	cli := adapterinput.NewRouterNetworkCLIAdapter(routerNetworkUseCase)

	router, err := cli.AddNetwork(
		"ca23800e-9b5a-11eb-a8b3-0242ac130003",
		"20.0.0.0",
		"Marketing",
		8,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("router: %v\n", router)
}

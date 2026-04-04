package main

import (
	"log"
	"os"

	inputport "topologyinventory/internal/application/ports/input"
	"topologyinventory/internal/domain/service"
	adapterinput "topologyinventory/internal/framework/adapters/input/stdin"
	adapteroutput "topologyinventory/internal/framework/adapters/output/file"
)

func main() {
	fileAdapter := adapteroutput.NewRouterNetworkFileAdapter()
	networkOperation := service.NetworkOperation{}
	routerNetworkUseCase := inputport.NewRouterNetworkInputPort(fileAdapter, networkOperation)
	cli := adapterinput.NewRouterNetworkCLIAdapter(routerNetworkUseCase)

	if _, err := cli.HandleAddNetwork(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

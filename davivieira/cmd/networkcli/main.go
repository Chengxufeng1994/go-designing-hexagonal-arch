package main

import (
	"log"
	"os"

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

	if _, err := cli.HandleAddNetwork(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

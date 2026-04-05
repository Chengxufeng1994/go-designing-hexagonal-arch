package main

import (
	"log"
	"os"

	inputport "topologyinventory/internal/application/ports/input"
	adapterinput "topologyinventory/internal/framework/adapters/input/stdin"
	adapteroutput "topologyinventory/internal/framework/adapters/output/file"
)

func main() {
	fileAdapter := adapteroutput.NewRouterNetworkFileAdapter()
	routerNetworkUseCase := inputport.NewRouterNetworkInputPort(fileAdapter)
	cli := adapterinput.NewRouterNetworkCLIAdapter(routerNetworkUseCase)

	if _, err := cli.HandleAddNetwork(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

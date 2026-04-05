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
	cli := adapterinput.NewRouterNetworkCLIAdapter(
		fileAdapter,
		inputport.NewNetworkManagementInputPort(),
	)

	if _, err := cli.HandleAddNetwork(os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

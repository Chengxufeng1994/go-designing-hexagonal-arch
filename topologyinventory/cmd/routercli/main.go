package main

import (
	"fmt"
	"log"

	inputport "topologyinventory/internal/application/ports/input"
	adapterinput "topologyinventory/internal/framework/adapters/input/stdin"
	adapteroutput "topologyinventory/internal/framework/adapters/output/file"
)

func main() {
	fileAdapter := adapteroutput.NewRouterViewFileAdapter()
	routerViewUseCase := inputport.NewRouterViewInputPort(fileAdapter)
	cli := adapterinput.NewRouterViewCLIAdapter(routerViewUseCase)

	routers, err := cli.ObtainRelatedRouters("edge")
	if err != nil {
		log.Fatal(err)
	}

	for _, router := range routers {
		fmt.Printf("router: %v\n", router)
	}
}

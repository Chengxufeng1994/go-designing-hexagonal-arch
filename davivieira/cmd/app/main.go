package main

import (
	"fmt"
	"log"

	inputport "davivieira/internal/application/ports/input"
	adapterinput "davivieira/internal/framework/adapters/input/stdin"
	adapteroutput "davivieira/internal/framework/adapters/output/file"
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
		fmt.Printf("router: %s (%s)\n", router.RouterID.String(), string(router.RouterType))
	}
}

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
	fileAdapter := adapteroutput.NewRouterViewFileAdapter()
	routerSearch := service.RouterSearch{}
	routerViewUseCase := inputport.NewRouterViewInputPort(fileAdapter, routerSearch)
	cli := adapterinput.NewRouterViewCLIAdapter(routerViewUseCase)

	routers, err := cli.ObtainRelatedRouters("edge")
	if err != nil {
		log.Fatal(err)
	}

	for _, router := range routers {
		fmt.Printf("router: %v\n", router)
	}
}

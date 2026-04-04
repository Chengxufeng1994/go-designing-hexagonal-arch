package input

import (
	outputport "davivieira/internal/application/ports/output"
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/service"
)

var _ usecases.RouterViewUseCase = (*RouterViewInputPort)(nil)

type RouterViewInputPort struct {
	outputPort   outputport.RouterViewOutputPort
	routerSearch service.RouterSearch
}

func NewRouterViewInputPort(
	outputPort outputport.RouterViewOutputPort,
	routerSearch service.RouterSearch,
) RouterViewInputPort {
	return RouterViewInputPort{
		outputPort:   outputPort,
		routerSearch: routerSearch,
	}
}

func (p RouterViewInputPort) GetRouters(predicate entity.RouterPredicate) ([]entity.Router, error) {
	routers, err := p.outputPort.FetchRouters()
	if err != nil {
		return nil, err
	}

	return p.routerSearch.RetrieveRouter(routers, predicate), nil
}

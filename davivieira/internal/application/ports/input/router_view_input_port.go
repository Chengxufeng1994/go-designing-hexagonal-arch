package input

import (
	outputport "davivieira/internal/application/ports/output"
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/service"
	"davivieira/internal/domain/valueobject"
)

var _ usecases.RouterViewUseCase = (*RouterViewInputPort)(nil)

type RouterViewInputPort struct {
	outputPort outputport.RouterViewOutputPort
}

func NewRouterViewInputPort(
	outputPort outputport.RouterViewOutputPort,
) RouterViewInputPort {
	return RouterViewInputPort{
		outputPort: outputPort,
	}
}

func (p RouterViewInputPort) GetRelatedRouters(
	command usecases.RelatedRoutersCommand,
) ([]entity.Router, error) {
	routers, err := p.outputPort.FetchRelatedRouters()
	if err != nil {
		return nil, err
	}

	return p.fetchRelatedRouters(command.GetType(), routers), nil
}

func (p RouterViewInputPort) fetchRelatedRouters(
	routerType valueobject.RouterType,
	routers []entity.Router,
) []entity.Router {
	predicate := entity.FilterRouterByType(routerType)
	return service.RouterSearch{}.RetrieveRouter(routers, predicate)
}

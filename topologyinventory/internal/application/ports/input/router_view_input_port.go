package input

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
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

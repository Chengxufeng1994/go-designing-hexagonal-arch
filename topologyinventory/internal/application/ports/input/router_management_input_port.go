package input

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

var _ usecases.RouterManagementUseCase = (*RouterManagementInputPort)(nil)

type RouterManagementInputPort struct {
	outputPort outputport.RouterManagementOutputPort
}

func NewRouterManagementInputPort(
	outputPort outputport.RouterManagementOutputPort,
) RouterManagementInputPort {
	return RouterManagementInputPort{outputPort: outputPort}
}

func (p RouterManagementInputPort) CreateRouter(
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	routerType valueobject.RouterType,
) entity.Router {
	switch routerType {
	case valueobject.RouterTypeCore:
		return entity.NewCoreRouter(valueobject.ID{}, vendor, model, ip, location, nil).Router
	case valueobject.RouterTypeEdge:
		return entity.NewEdgeRouter(valueobject.ID{}, vendor, model, ip, location, nil).Router
	default:
		return entity.NewRouter(valueobject.ID{}, vendor, model, ip, location, routerType)
	}
}

func (p RouterManagementInputPort) RetrieveRouter(
	id valueobject.ID,
) (entity.Router, error) {
	return p.outputPort.RetrieveRouter(id)
}

func (p RouterManagementInputPort) PersistRouter(
	router entity.Router,
) (entity.Router, error) {
	return p.outputPort.PersistRouter(router)
}

func (p RouterManagementInputPort) AddRouterToCoreRouter(
	router entity.Router,
	coreRouter entity.CoreRouter,
) (entity.CoreRouter, error) {
	err := coreRouter.AddRouter(router)
	return coreRouter, err
}

func (p RouterManagementInputPort) RemoveRouterFromCoreRouter(
	router entity.Router,
	coreRouter entity.CoreRouter,
) (entity.Router, error) {
	return coreRouter.RemoveRouter(router)
}

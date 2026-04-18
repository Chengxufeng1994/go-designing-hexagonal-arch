package input

import (
	"fmt"

	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/status"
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

func (inputPort RouterManagementInputPort) CreateRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	routerType valueobject.RouterType,
) (entity.Router, error) {
	switch routerType {
	case valueobject.RouterTypeCore:
		return entity.NewCoreRouter(id, vendor, model, ip, location, nil), nil
	case valueobject.RouterTypeEdge:
		return entity.NewEdgeRouter(id, vendor, model, ip, location, nil), nil
	default:
		return entity.NewRouter(id, vendor, model, ip, location, routerType), nil
	}
}

func (inputPort RouterManagementInputPort) RemoveRouter(
	id valueobject.ID,
) (entity.Router, error) {
	return inputPort.outputPort.RemoveRouter(id)
}

func (inputPort RouterManagementInputPort) RetrieveRouter(
	id valueobject.ID,
) (entity.Router, error) {
	return inputPort.outputPort.RetrieveRouter(id)
}

func (inputPort RouterManagementInputPort) PersistRouter(
	router entity.Router,
) (entity.Router, error) {
	return inputPort.outputPort.PersistRouter(router)
}

func (inputPort RouterManagementInputPort) AddRouterToCoreRouter(
	router entity.Router, coreRouter entity.CoreRouter,
) (entity.CoreRouter, error) {
	if err := coreRouter.AddRouter(router); err != nil {
		return entity.CoreRouter{}, err
	}

	persisted, err := inputPort.PersistRouter(coreRouter)
	if err != nil {
		return entity.CoreRouter{}, err
	}

	coreRouter, ok := persisted.(entity.CoreRouter)
	if !ok {
		return entity.CoreRouter{}, fmt.Errorf("expected CoreRouter, got %T", persisted)
	}

	return coreRouter, nil
}

func (inputPort RouterManagementInputPort) RemoveRouterFromCoreRouter(
	router entity.Router, coreRouter entity.CoreRouter,
) (entity.Router, error) {
	removed, err := coreRouter.RemoveRouter(router)
	if err != nil {
		return nil, err
	}

	persisted, err := inputPort.PersistRouter(coreRouter)
	if err != nil {
		return entity.CoreRouter{}, err
	}

	coreRouter, ok := persisted.(entity.CoreRouter)
	if !ok {
		return entity.CoreRouter{}, fmt.Errorf("expected CoreRouter, got %T", persisted)
	}

	return removed, nil
}

func (inputPort RouterManagementInputPort) ChangeLocation(
	router entity.Router,
	location valueobject.Location,
) (entity.Router, error) {
	changed, err := router.ChangeLocation(location)
	if err != nil {
		return nil, err
	}

	return inputPort.PersistRouter(changed)
}

func (inputPort RouterManagementInputPort) GetRouterStatus() string {
	routerInfo := status.RouterInfo{}
	return routerInfo.GetRouterStatus()
}

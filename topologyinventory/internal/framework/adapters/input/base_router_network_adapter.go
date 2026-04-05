package input

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

type EdgeRouterStore interface {
	FetchRouterByID(routerID valueobject.ID) (entity.EdgeRouter, error)
	PersistRouter(router entity.EdgeRouter) error
}

type BaseRouterNetworkAdapter struct {
	routerStore              EdgeRouterStore
	networkManagementUseCase usecases.NetworkManagementUseCase
	notifyOutputPort         outputport.NotifyEventOutputPort
}

func NewBaseRouterNetworkAdapter(
	routerStore EdgeRouterStore,
	networkManagementUseCase usecases.NetworkManagementUseCase,
) BaseRouterNetworkAdapter {
	return BaseRouterNetworkAdapter{
		routerStore:              routerStore,
		networkManagementUseCase: networkManagementUseCase,
	}
}

func NewBaseRouterNetworkAdapterWithNotify(
	routerStore EdgeRouterStore,
	networkManagementUseCase usecases.NetworkManagementUseCase,
	notifyOutputPort outputport.NotifyEventOutputPort,
) BaseRouterNetworkAdapter {
	return BaseRouterNetworkAdapter{
		routerStore:              routerStore,
		networkManagementUseCase: networkManagementUseCase,
		notifyOutputPort:         notifyOutputPort,
	}
}

func (a BaseRouterNetworkAdapter) AddNetworkToRouter(
	routerID string,
	address string,
	name string,
	cidr int,
) (entity.EdgeRouter, error) {
	routerIDValueObject, addressValueObject, err := parseRouterNetworkArgs(routerID, address)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	router, err := a.routerStore.FetchRouterByID(routerIDValueObject)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	networkValueObject, err := a.networkManagementUseCase.CreateNetwork(addressValueObject, name, cidr)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	updatedRouter, err := service.CreateNewNetwork(router, networkValueObject)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	if err := a.routerStore.PersistRouter(updatedRouter); err != nil {
		return entity.EdgeRouter{}, err
	}

	a.sendAddingEvent(updatedRouter, networkValueObject)

	return updatedRouter, nil
}

func (a BaseRouterNetworkAdapter) GetRouter(routerID string) (entity.EdgeRouter, error) {
	routerIDValueObject, err := valueobject.NewID(routerID)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	router, err := a.routerStore.FetchRouterByID(routerIDValueObject)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	a.sendRetrievingEvent(routerIDValueObject)

	return router, nil
}

func parseRouterNetworkArgs(
	routerID string,
	address string,
) (valueobject.ID, valueobject.IP, error) {
	routerIDValueObject, err := valueobject.NewID(routerID)
	if err != nil {
		return valueobject.ID{}, valueobject.IP{}, err
	}

	addressValueObject, err := valueobject.NewIP(address)
	if err != nil {
		return valueobject.ID{}, valueobject.IP{}, err
	}

	return routerIDValueObject, addressValueObject, nil
}

func (a BaseRouterNetworkAdapter) sendAddingEvent(
	router entity.EdgeRouter,
	network valueobject.Network,
) {
	if a.notifyOutputPort == nil {
		return
	}

	_ = a.notifyOutputPort.SendEvent(
		"Adding " + network.NetworkName + " network to router " + router.ID.String(),
	)
}

func (a BaseRouterNetworkAdapter) sendRetrievingEvent(routerID valueobject.ID) {
	if a.notifyOutputPort == nil {
		return
	}

	_ = a.notifyOutputPort.SendEvent("Retrieving router ID " + routerID.String())
}

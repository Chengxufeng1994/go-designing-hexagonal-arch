package input

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/service"
	"topologyinventory/internal/domain/valueobject"
)

var _ usecases.RouterNetworkUseCase = (*RouterNetworkInputPort)(nil)

type RouterNetworkInputPort struct {
	outputPort       outputport.RouterNetworkOutputPort
	notifyOutputPort outputport.NotifyEventOutputPort
}

func NewRouterNetworkInputPort(
	outputPort outputport.RouterNetworkOutputPort,
) RouterNetworkInputPort {
	return RouterNetworkInputPort{
		outputPort: outputPort,
	}
}

func NewRouterNetworkInputPortWithNotify(
	outputPort outputport.RouterNetworkOutputPort,
	notifyOutputPort outputport.NotifyEventOutputPort,
) RouterNetworkInputPort {
	return RouterNetworkInputPort{
		outputPort:       outputPort,
		notifyOutputPort: notifyOutputPort,
	}
}

func (p RouterNetworkInputPort) AddNetworkToRouter(
	routerID valueobject.ID,
	network valueobject.Network,
) (entity.EdgeRouter, error) {
	router, err := p.fetchRouter(routerID)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	updatedRouter, err := p.createNetwork(router, network)
	if err != nil {
		return updatedRouter, err
	}

	if err := p.persistRouter(updatedRouter); err != nil {
		return updatedRouter, err
	}

	p.sendAddingEvent(updatedRouter, network)

	return updatedRouter, nil
}

func (p RouterNetworkInputPort) GetRouter(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	router, err := p.fetchRouter(routerID)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	p.sendRetrievingEvent(routerID)

	return router, nil
}

func (p RouterNetworkInputPort) fetchRouter(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	return p.outputPort.FetchRouterByID(routerID)
}

func (p RouterNetworkInputPort) createNetwork(
	router entity.EdgeRouter,
	network valueobject.Network,
) (entity.EdgeRouter, error) {
	return service.CreateNewNetwork(router, network)
}

func (p RouterNetworkInputPort) persistRouter(router entity.EdgeRouter) error {
	return p.outputPort.PersistRouter(router)
}

func (p RouterNetworkInputPort) sendAddingEvent(
	router entity.EdgeRouter,
	network valueobject.Network,
) {
	if p.notifyOutputPort == nil {
		return
	}

	_ = p.notifyOutputPort.SendEvent(
		"Adding " + network.NetworkName + " network to router " + router.ID.String(),
	)
}

func (p RouterNetworkInputPort) sendRetrievingEvent(routerID valueobject.ID) {
	if p.notifyOutputPort == nil {
		return
	}

	_ = p.notifyOutputPort.SendEvent("Retrieving router ID " + routerID.String())
}

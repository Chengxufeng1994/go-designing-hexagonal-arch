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
	networkOperation service.NetworkOperation
}

func NewRouterNetworkInputPort(
	outputPort outputport.RouterNetworkOutputPort,
	networkOperation service.NetworkOperation,
) RouterNetworkInputPort {
	return RouterNetworkInputPort{
		outputPort:       outputPort,
		networkOperation: networkOperation,
	}
}

func NewRouterNetworkInputPortWithNotify(
	outputPort outputport.RouterNetworkOutputPort,
	notifyOutputPort outputport.NotifyEventOutputPort,
	networkOperation service.NetworkOperation,
) RouterNetworkInputPort {
	return RouterNetworkInputPort{
		outputPort:       outputPort,
		notifyOutputPort: notifyOutputPort,
		networkOperation: networkOperation,
	}
}

func (p RouterNetworkInputPort) AddNetworkToRouter(
	routerID valueobject.RouterID,
	network valueobject.Network,
) (entity.Router, error) {
	router, err := p.fetchRouter(routerID)
	if err != nil {
		return entity.Router{}, err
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
	routerID valueobject.RouterID,
) (entity.Router, error) {
	router, err := p.fetchRouter(routerID)
	if err != nil {
		return entity.Router{}, err
	}

	p.sendRetrievingEvent(routerID)

	return router, nil
}

func (p RouterNetworkInputPort) fetchRouter(
	routerID valueobject.RouterID,
) (entity.Router, error) {
	return p.outputPort.FetchRouterByID(routerID)
}

func (p RouterNetworkInputPort) createNetwork(
	router entity.Router,
	network valueobject.Network,
) (entity.Router, error) {
	return p.networkOperation.CreateNewNetwork(router, network)
}

func (p RouterNetworkInputPort) persistRouter(router entity.Router) error {
	return p.outputPort.PersistRouter(router)
}

func (p RouterNetworkInputPort) sendAddingEvent(
	router entity.Router,
	network valueobject.Network,
) {
	if p.notifyOutputPort == nil {
		return
	}

	_ = p.notifyOutputPort.SendEvent(
		"Adding " + network.Name + " network to router " + router.RouterID.String(),
	)
}

func (p RouterNetworkInputPort) sendRetrievingEvent(routerID valueobject.RouterID) {
	if p.notifyOutputPort == nil {
		return
	}

	_ = p.notifyOutputPort.SendEvent("Retrieving router ID " + routerID.String())
}

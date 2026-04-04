package input

import (
	outputport "davivieira/internal/application/ports/output"
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/service"
	"davivieira/internal/domain/valueobject"
)

var _ usecases.RouterNetworkUseCase = (*RouterNetworkInputPort)(nil)

type RouterNetworkInputPort struct {
	outputPort       outputport.RouterNetworkOutputPort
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

	return updatedRouter, nil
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

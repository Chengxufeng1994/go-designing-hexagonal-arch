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
	router, err := p.outputPort.FetchRouterByID(routerID)
	if err != nil {
		return entity.Router{}, err
	}

	updatedRouter, err := p.networkOperation.CreateNewNetwork(router, network)
	if err != nil {
		return updatedRouter, err
	}

	if err := p.outputPort.PersistRouter(updatedRouter); err != nil {
		return entity.Router{}, err
	}

	return updatedRouter, nil
}

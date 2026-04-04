package input

import (
	"topologyinventory/internal/application/usecases"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
)

type BaseRouterNetworkAdapter struct {
	routerNetworkUseCase usecases.RouterNetworkUseCase
}

func NewBaseRouterNetworkAdapter(
	routerNetworkUseCase usecases.RouterNetworkUseCase,
) BaseRouterNetworkAdapter {
	return BaseRouterNetworkAdapter{routerNetworkUseCase: routerNetworkUseCase}
}

func (a BaseRouterNetworkAdapter) AddNetworkToRouter(
	routerID string,
	address string,
	name string,
	cidr int,
) (entity.Router, error) {
	routerIDValueObject, networkValueObject, err := parseRouterNetworkArgs(
		routerID,
		address,
		name,
		cidr,
	)
	if err != nil {
		return entity.Router{}, err
	}

	return a.routerNetworkUseCase.AddNetworkToRouter(routerIDValueObject, networkValueObject)
}

func (a BaseRouterNetworkAdapter) GetRouter(routerID string) (entity.Router, error) {
	routerIDValueObject, err := valueobject.NewRouterID(routerID)
	if err != nil {
		return entity.Router{}, err
	}

	return a.routerNetworkUseCase.GetRouter(routerIDValueObject)
}

func parseRouterNetworkArgs(
	routerID string,
	address string,
	name string,
	cidr int,
) (valueobject.RouterID, valueobject.Network, error) {
	routerIDValueObject, err := valueobject.NewRouterID(routerID)
	if err != nil {
		return valueobject.RouterID{}, valueobject.Network{}, err
	}

	ipValueObject, err := valueobject.NewIP(address)
	if err != nil {
		return valueobject.RouterID{}, valueobject.Network{}, err
	}

	networkValueObject, err := valueobject.NewNetwork(ipValueObject, name, cidr)
	if err != nil {
		return valueobject.RouterID{}, valueobject.Network{}, err
	}

	return routerIDValueObject, networkValueObject, nil
}

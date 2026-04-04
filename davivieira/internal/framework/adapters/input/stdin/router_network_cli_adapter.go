package stdin

import (
	"davivieira/internal/application/usecases"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
)

type RouterNetworkCLIAdapter struct {
	routerNetworkUseCase usecases.RouterNetworkUseCase
}

func NewRouterNetworkCLIAdapter(
	routerNetworkUseCase usecases.RouterNetworkUseCase,
) RouterNetworkCLIAdapter {
	return RouterNetworkCLIAdapter{routerNetworkUseCase: routerNetworkUseCase}
}

func (a RouterNetworkCLIAdapter) AddNetwork(
	routerID string,
	address string,
	name string,
	cidr int,
) (entity.Router, error) {
	routerIDValueObject, err := valueobject.NewRouterID(routerID)
	if err != nil {
		return entity.Router{}, err
	}

	ipValueObject, err := valueobject.NewIP(address)
	if err != nil {
		return entity.Router{}, err
	}

	networkValueObject, err := valueobject.NewNetwork(ipValueObject, name, cidr)
	if err != nil {
		return entity.Router{}, err
	}

	return a.routerNetworkUseCase.AddNetworkToRouter(routerIDValueObject, networkValueObject)
}

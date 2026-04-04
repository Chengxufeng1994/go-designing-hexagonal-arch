package service

import (
	"errors"
	"fmt"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/specification"
	"topologyinventory/internal/domain/valueobject"
)

var ErrAddressAlreadyExists = errors.New("address already exists")

type NetworkOperation struct{}

func (NetworkOperation) CreateNewNetwork(
	router entity.Router,
	network valueobject.Network,
) (entity.Router, error) {
	availabilitySpec := specification.NewNetworkAvailabilitySpecification(
		network.Address,
		network.Name,
		network.Cidr,
	)
	cidrSpec := specification.NewCIDRSpecification()
	routerTypeSpec := specification.NewRouterTypeSpecification()
	amountSpec := specification.NewNetworkAmountSpecification()

	if !cidrSpec.IsSatisfiedBy(network.Cidr) {
		return router, fmt.Errorf(
			"%w: below %d",
			valueobject.ErrInvalidCIDR,
			specification.MinimumAllowedCIDR,
		)
	}

	if !availabilitySpec.IsSatisfiedBy(router) {
		return router, ErrAddressAlreadyExists
	}

	if amountSpec.And(routerTypeSpec).IsSatisfiedBy(router) {
		newNetwork := router.CreateNetwork(network.Address, network.Name, network.Cidr)
		router.AddNetworkToSwitch(newNetwork)
	}

	return router, nil
}

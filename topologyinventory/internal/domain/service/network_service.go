package service

import (
	"errors"
	"fmt"

	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/specification"
	"topologyinventory/internal/domain/valueobject"
)

var (
	ErrAddressAlreadyExists = errors.New("address already exists")
	ErrNoSwitchAttached     = errors.New("edge router has no switches")
	ErrNetworkLimitReached  = errors.New("switch network limit reached")
)

func CreateNewNetwork(
	router entity.EdgeRouter,
	network valueobject.Network,
) (entity.EdgeRouter, error) {
	cidrSpec := specification.NewCIDRSpecification()
	if err := cidrSpec.Check(network.NetworkCidr); err != nil {
		return router, fmt.Errorf(
			"%w: below %d",
			valueobject.ErrInvalidCIDR,
			specification.MinimumAllowedCIDR,
		)
	}

	switchID, networkSwitch, ok := primarySwitch(router)
	if !ok {
		return router, ErrNoSwitchAttached
	}

	availabilitySpec := specification.NewNetworkAvailabilitySpecification(
		network.NetworkAddress,
		network.NetworkName,
		network.NetworkCidr,
	)
	amountSpec := specification.NewNetworkAmountSpecification()
	if err := availabilitySpec.Check(networkSwitch); err != nil {
		return router, ErrAddressAlreadyExists
	}

	if err := amountSpec.Check(networkSwitch); err != nil {
		return router, ErrNetworkLimitReached
	}

	networkSwitch.AddNetworkToSwitch(network)
	router.Switches[switchID] = networkSwitch

	return router, nil
}

func primarySwitch(router entity.EdgeRouter) (valueobject.ID, entity.Switch, bool) {
	for id, networkSwitch := range router.Switches {
		return id, networkSwitch, true
	}

	return valueobject.ID{}, entity.Switch{}, false
}

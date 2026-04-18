package service

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

func FilterAndRetrieveNetworks(
	networks []valueobject.Network,
	networkPredicate entity.Predicate[valueobject.Network],
) []valueobject.Network {
	retrieved := make([]valueobject.Network, 0)

	for _, network := range networks {
		if networkPredicate(network) {
			retrieved = append(retrieved, network)
		}
	}

	return retrieved
}

func FindNetwork(
	networks []valueobject.Network,
	networkPredicate entity.Predicate[valueobject.Network],
) (valueobject.Network, bool) {
	for _, network := range networks {
		if networkPredicate(network) {
			return network, true
		}
	}
	return valueobject.Network{}, false
}

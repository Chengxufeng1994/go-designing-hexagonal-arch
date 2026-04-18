package service

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

func FilterAndRetrieveSwitches(
	switches []entity.Switch,
	switchPredicate entity.Predicate[entity.Switch],
) []entity.Switch {
	retrieved := make([]entity.Switch, 0)

	for _, networkSwitch := range switches {
		if switchPredicate(networkSwitch) {
			retrieved = append(retrieved, networkSwitch)
		}
	}

	return retrieved
}

func FindSwitchByID(
	switches map[valueobject.ID]entity.Switch,
	id valueobject.ID,
) (entity.Switch, bool) {
	networkSwitch, ok := switches[id]
	return networkSwitch, ok
}

package specification

import "topologyinventory/internal/domain/valueobject"

// EquipmentReader is satisfied by any equipment entity (RouterBase, CoreRouter, EdgeRouter, Switch).
type EquipmentReader interface {
	GetIP() valueobject.IP
	GetLocation() valueobject.Location
}

// RouterReader extends EquipmentReader with router-type access.
type RouterReader interface {
	EquipmentReader
	GetRouterType() valueobject.RouterType
}

// NetworkHolder is satisfied by entity.Switch.
type NetworkHolder interface {
	GetSwitchNetworks() []valueobject.Network
}

// RouterHolder is satisfied by entity.CoreRouter.
type RouterHolder interface {
	GetRouterCount() int
}

// SwitchHolder is satisfied by entity.EdgeRouter.
type SwitchHolder interface {
	GetSwitchCount() int
}

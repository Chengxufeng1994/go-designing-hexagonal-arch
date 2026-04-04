package entity

import (
	"fmt"

	"topologyinventory/internal/domain/valueobject"
)

type Router struct {
	RouterType    valueobject.RouterType
	RouterID      valueobject.RouterID
	NetworkSwitch Switch
}

type RouterPredicate func(Router) bool

func NewRouter(routerType valueobject.RouterType, routerID valueobject.RouterID) Router {
	return Router{
		RouterID:   routerID,
		RouterType: routerType,
	}
}

func (r Router) IsCore() bool {
	return r.RouterType.Equal(valueobject.RouterTypeCore)
}

func (r Router) IsEdge() bool {
	return r.RouterType.Equal(valueobject.RouterTypeEdge)
}

func (r Router) GetRouterType() valueobject.RouterType {
	return r.RouterType
}

func (r Router) GetRouterID() valueobject.RouterID {
	return r.RouterID
}

func (r *Router) AddNetworkToSwitch(network valueobject.Network) {
	r.NetworkSwitch = r.NetworkSwitch.AddNetwork(network, *r)
}

func (r Router) CreateNetwork(address valueobject.IP, name string, cidr int) valueobject.Network {
	network, _ := valueobject.NewNetwork(address, name, cidr)
	return network
}

func (r Router) RetrieveNetworks() []valueobject.Network {
	return r.NetworkSwitch.GetNetworks()
}

func (r Router) String() string {
	return fmt.Sprintf(
		"Router {\n  routerType = %s\n  routerId = %s\n}",
		r.RouterType.String(),
		r.RouterID.String(),
	)
}

func FilterRouterByType(routerType valueobject.RouterType) RouterPredicate {
	if routerType.Equal(valueobject.RouterTypeCore) {
		return IsCore()
	}

	return IsEdge()
}

func IsCore() RouterPredicate {
	return func(router Router) bool {
		return router.IsCore()
	}
}

func IsEdge() RouterPredicate {
	return func(router Router) bool {
		return router.IsEdge()
	}
}

package file

import (
	"errors"

	outputport "davivieira/internal/application/ports/output"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
)

var ErrRouterNotFound = errors.New("router not found")
var _ outputport.RouterNetworkOutputPort = (*RouterNetworkFileAdapter)(nil)

type RouterNetworkFileAdapter struct {
	routers map[string]entity.Router
}

func NewRouterNetworkFileAdapter() *RouterNetworkFileAdapter {
	routers := make(map[string]entity.Router)
	for _, router := range newRouterNetworkSamples() {
		routers[router.RouterID.String()] = router
	}

	return &RouterNetworkFileAdapter{routers: routers}
}

func (a *RouterNetworkFileAdapter) FetchRouterByID(
	routerID valueobject.RouterID,
) (entity.Router, error) {
	router, ok := a.routers[routerID.String()]
	if !ok {
		return entity.Router{}, ErrRouterNotFound
	}

	return router, nil
}

func (a *RouterNetworkFileAdapter) PersistRouter(router entity.Router) error {
	a.routers[router.RouterID.String()] = router
	return nil
}

func newRouterNetworkSamples() []entity.Router {
	routerID01, _ := valueobject.NewRouterID("ca23800e-9b5a-11eb-a8b3-0242ac130003")
	edgeType, _ := valueobject.NewRouterType("EDGE")
	switchType, _ := valueobject.NewSwitchType("layer 3")
	switchID, _ := valueobject.NewSwitchID("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	switchAddress, _ := valueobject.NewIP("9.0.0.9")
	networkAddress, _ := valueobject.NewIP("10.0.0.0")
	network, _ := valueobject.NewNetwork(networkAddress, "HR", 8)

	router01 := entity.NewRouter(edgeType, routerID01)
	router01.NetworkSwitch = entity.NewSwitch(
		switchType,
		switchID,
		[]valueobject.Network{network},
		switchAddress,
	)

	return []entity.Router{router01}
}

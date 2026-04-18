package rest_test

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
)

type fakeRouterUseCase struct {
	createRouterFunc               func(valueobject.ID, valueobject.Vendor, valueobject.Model, valueobject.IP, valueobject.Location, valueobject.RouterType) (entity.Router, error)
	removeRouterFunc               func(valueobject.ID) (entity.Router, error)
	retrieveRouterFunc             func(valueobject.ID) (entity.Router, error)
	persistRouterFunc              func(entity.Router) (entity.Router, error)
	addRouterToCoreRouterFunc      func(entity.Router, entity.CoreRouter) (entity.CoreRouter, error)
	removeRouterFromCoreRouterFunc func(entity.Router, entity.CoreRouter) (entity.Router, error)
	changeLocationFunc             func(entity.Router, valueobject.Location) (entity.Router, error)
	getRouterStatusFunc            func() string
}

func (f fakeRouterUseCase) CreateRouter(
	id valueobject.ID,
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	routerType valueobject.RouterType,
) (entity.Router, error) {
	if f.createRouterFunc != nil {
		return f.createRouterFunc(id, vendor, model, ip, location, routerType)
	}

	return entity.RouterBase{}, nil
}

func (f fakeRouterUseCase) RemoveRouter(id valueobject.ID) (entity.Router, error) {
	if f.removeRouterFunc != nil {
		return f.removeRouterFunc(id)
	}

	return entity.RouterBase{}, nil
}

func (f fakeRouterUseCase) RetrieveRouter(id valueobject.ID) (entity.Router, error) {
	if f.retrieveRouterFunc != nil {
		return f.retrieveRouterFunc(id)
	}

	return entity.RouterBase{}, nil
}

func (f fakeRouterUseCase) PersistRouter(router entity.Router) (entity.Router, error) {
	if f.persistRouterFunc != nil {
		return f.persistRouterFunc(router)
	}

	return router, nil
}

func (f fakeRouterUseCase) AddRouterToCoreRouter(
	router entity.Router,
	coreRouter entity.CoreRouter,
) (entity.CoreRouter, error) {
	if f.addRouterToCoreRouterFunc != nil {
		return f.addRouterToCoreRouterFunc(router, coreRouter)
	}

	return entity.CoreRouter{}, nil
}

func (f fakeRouterUseCase) RemoveRouterFromCoreRouter(
	router entity.Router,
	coreRouter entity.CoreRouter,
) (entity.Router, error) {
	if f.removeRouterFromCoreRouterFunc != nil {
		return f.removeRouterFromCoreRouterFunc(router, coreRouter)
	}

	return entity.RouterBase{}, nil
}

func (f fakeRouterUseCase) ChangeLocation(
	router entity.Router,
	location valueobject.Location,
) (entity.Router, error) {
	if f.changeLocationFunc != nil {
		return f.changeLocationFunc(router, location)
	}

	return router, nil
}

func (f fakeRouterUseCase) GetRouterStatus() string {
	if f.getRouterStatusFunc != nil {
		return f.getRouterStatusFunc()
	}

	return ""
}

type fakeSwitchUseCase struct {
	createSwitchFunc               func(valueobject.Vendor, valueobject.Model, valueobject.IP, valueobject.Location, valueobject.SwitchType) (entity.Switch, error)
	retrieveSwitchFunc             func(valueobject.ID) (entity.Switch, error)
	addSwitchToEdgeRouterFunc      func(entity.Switch, entity.EdgeRouter) (entity.EdgeRouter, error)
	removeSwitchFromEdgeRouterFunc func(entity.Switch, entity.EdgeRouter) (entity.EdgeRouter, error)
}

func (f fakeSwitchUseCase) CreateSwitch(
	vendor valueobject.Vendor,
	model valueobject.Model,
	ip valueobject.IP,
	location valueobject.Location,
	switchType valueobject.SwitchType,
) (entity.Switch, error) {
	if f.createSwitchFunc != nil {
		return f.createSwitchFunc(vendor, model, ip, location, switchType)
	}

	return entity.Switch{}, nil
}

func (f fakeSwitchUseCase) RetrieveSwitch(id valueobject.ID) (entity.Switch, error) {
	if f.retrieveSwitchFunc != nil {
		return f.retrieveSwitchFunc(id)
	}

	return entity.Switch{}, nil
}

func (f fakeSwitchUseCase) AddSwitchToEdgeRouter(
	networkSwitch entity.Switch,
	edgeRouter entity.EdgeRouter,
) (entity.EdgeRouter, error) {
	if f.addSwitchToEdgeRouterFunc != nil {
		return f.addSwitchToEdgeRouterFunc(networkSwitch, edgeRouter)
	}

	return entity.EdgeRouter{}, nil
}

func (f fakeSwitchUseCase) RemoveSwitchFromEdgeRouter(
	networkSwitch entity.Switch,
	edgeRouter entity.EdgeRouter,
) (entity.EdgeRouter, error) {
	if f.removeSwitchFromEdgeRouterFunc != nil {
		return f.removeSwitchFromEdgeRouterFunc(networkSwitch, edgeRouter)
	}

	return entity.EdgeRouter{}, nil
}

type fakeNetworkUseCase struct {
	createNetworkFunc           func(valueobject.IP, string, int) (valueobject.Network, error)
	addNetworkToSwitchFunc      func(valueobject.Network, entity.Switch) (entity.Switch, error)
	removeNetworkFromSwitchFunc func(string, entity.Switch) (entity.Switch, error)
}

func (f fakeNetworkUseCase) CreateNetwork(
	networkAddress valueobject.IP,
	networkName string,
	networkCIDR int,
) (valueobject.Network, error) {
	if f.createNetworkFunc != nil {
		return f.createNetworkFunc(networkAddress, networkName, networkCIDR)
	}

	return valueobject.Network{}, nil
}

func (f fakeNetworkUseCase) AddNetworkToSwitch(
	network valueobject.Network,
	networkSwitch entity.Switch,
) (entity.Switch, error) {
	if f.addNetworkToSwitchFunc != nil {
		return f.addNetworkToSwitchFunc(network, networkSwitch)
	}

	return entity.Switch{}, nil
}

func (f fakeNetworkUseCase) RemoveNetworkFromSwitch(
	networkName string,
	networkSwitch entity.Switch,
) (entity.Switch, error) {
	if f.removeNetworkFromSwitchFunc != nil {
		return f.removeNetworkFromSwitchFunc(networkName, networkSwitch)
	}

	return entity.Switch{}, nil
}

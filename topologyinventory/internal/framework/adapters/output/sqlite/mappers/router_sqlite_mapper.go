package mappers

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	"topologyinventory/internal/framework/adapters/output/sqlite/data"
)

type RouterSQLiteMapper struct{}

func (RouterSQLiteMapper) ToDomain(
	routerRecord data.RouterRecord,
	switchRecord data.SwitchRecord,
	networkRecords []data.NetworkRecord,
) (entity.Router, error) {
	routerID, err := valueobject.NewRouterID(routerRecord.RouterID)
	if err != nil {
		return entity.Router{}, err
	}

	routerType, err := valueobject.NewRouterType(routerRecord.RouterType.Value())
	if err != nil {
		return entity.Router{}, err
	}

	switchID, err := valueobject.NewSwitchID(switchRecord.SwitchID)
	if err != nil {
		return entity.Router{}, err
	}

	switchType, err := valueobject.NewSwitchType(switchRecord.SwitchType.Value())
	if err != nil {
		return entity.Router{}, err
	}

	address, err := valueobject.NewIP(switchRecord.Address.Address)
	if err != nil {
		return entity.Router{}, err
	}

	networks := make([]valueobject.Network, 0, len(networkRecords))
	for _, record := range networkRecords {
		networkAddress, err := valueobject.NewIP(record.Address.Address)
		if err != nil {
			return entity.Router{}, err
		}

		network, err := valueobject.NewNetwork(networkAddress, record.Name, record.CIDR)
		if err != nil {
			return entity.Router{}, err
		}

		networks = append(networks, network)
	}

	router := entity.NewRouter(routerType, routerID)
	router.NetworkSwitch = entity.NewSwitch(switchType, switchID, networks, address)
	return router, nil
}

func (RouterSQLiteMapper) ToRecords(
	router entity.Router,
) (data.RouterRecord, data.SwitchRecord, []data.NetworkRecord) {
	routerRecord := data.RouterRecord{
		RouterID:   router.RouterID.String(),
		RouterType: data.RouterTypeRecord(router.RouterType.Value()),
	}

	switchRecord := data.SwitchRecord{
		SwitchID:   router.NetworkSwitch.GetSwitchID().String(),
		RouterID:   router.RouterID.String(),
		SwitchType: data.SwitchTypeRecord(router.NetworkSwitch.GetSwitchType().Value()),
		Address: data.IPRecord{
			Address:  router.NetworkSwitch.GetAddress().Value(),
			Protocol: data.ProtocolRecord(router.NetworkSwitch.GetAddress().Protocol.Value()),
		},
	}

	networks := router.NetworkSwitch.GetNetworks()
	networkRecords := make([]data.NetworkRecord, 0, len(networks))
	for _, network := range networks {
		networkRecords = append(networkRecords, data.NetworkRecord{
			SwitchID: router.NetworkSwitch.GetSwitchID().String(),
			Address: data.IPRecord{
				Address:  network.Address.Value(),
				Protocol: data.ProtocolRecord(network.Address.Protocol.Value()),
			},
			Name: network.Name,
			CIDR: network.Cidr,
		})
	}

	return routerRecord, switchRecord, networkRecords
}

package mappers

import (
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	"topologyinventory/internal/framework/adapters/output/sqlite/data"
)

type RouterSQLiteMapper struct{}

func (RouterSQLiteMapper) ToDomain(
	routerRecord data.RouterRecord,
	switchRecords []data.SwitchRecord,
	networkRecords []data.NetworkRecord,
) (entity.EdgeRouter, error) {
	routerID, err := valueobject.NewID(routerRecord.RouterID)
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	routerType, err := valueobject.NewRouterType(routerRecord.RouterType.Value())
	if err != nil {
		return entity.EdgeRouter{}, err
	}
	if !routerType.Equal(valueobject.RouterTypeEdge) {
		return entity.EdgeRouter{}, valueobject.ErrInvalidRouterType
	}

	switches := make(map[valueobject.ID]entity.Switch, len(switchRecords))
	for _, switchRecord := range switchRecords {
		switchID, err := valueobject.NewID(switchRecord.SwitchID)
		if err != nil {
			return entity.EdgeRouter{}, err
		}

		switchType, err := valueobject.NewSwitchType(switchRecord.SwitchType.Value())
		if err != nil {
			return entity.EdgeRouter{}, err
		}

		address, err := valueobject.NewIP(switchRecord.Address.Address)
		if err != nil {
			return entity.EdgeRouter{}, err
		}

		networks := make([]valueobject.Network, 0)
		for _, record := range networkRecords {
			if record.SwitchID != switchRecord.SwitchID {
				continue
			}
			networkAddress, err := valueobject.NewIP(record.Address.Address)
			if err != nil {
				return entity.EdgeRouter{}, err
			}
			network, err := valueobject.NewNetwork(networkAddress, record.Name, record.CIDR)
			if err != nil {
				return entity.EdgeRouter{}, err
			}
			networks = append(networks, network)
		}

		switches[switchID] = entity.NewSwitch(
			switchID,
			valueobject.Vendor(""),
			valueobject.Model(""),
			address,
			valueobject.Location{},
			switchType,
			networks,
		)
	}

	return entity.NewEdgeRouter(
		routerID,
		valueobject.Vendor(""),
		valueobject.Model(""),
		valueobject.IP{},
		valueobject.Location{},
		switches,
	), nil
}

func (RouterSQLiteMapper) ToRecords(
	router entity.EdgeRouter,
) (data.RouterRecord, []data.SwitchRecord, []data.NetworkRecord) {
	routerRecord := data.RouterRecord{
		RouterID:   router.ID.String(),
		RouterType: data.RouterTypeRecord(router.RouterType.Value()),
	}

	switchRecords := make([]data.SwitchRecord, 0, len(router.Switches))
	networkRecords := make([]data.NetworkRecord, 0)
	for _, networkSwitch := range router.GetSwitches() {
		switchRecords = append(switchRecords, data.SwitchRecord{
			SwitchID:   networkSwitch.ID.String(),
			RouterID:   router.ID.String(),
			SwitchType: data.SwitchTypeRecord(networkSwitch.SwitchType.Value()),
			Address: data.IPRecord{
				Address:  networkSwitch.IP.Value(),
				Protocol: data.ProtocolRecord(networkSwitch.IP.Protocol.Value()),
			},
		})

		for _, network := range networkSwitch.SwitchNetworks {
			networkRecords = append(networkRecords, data.NetworkRecord{
				SwitchID: networkSwitch.ID.String(),
				Address: data.IPRecord{
					Address:  network.NetworkAddress.Value(),
					Protocol: data.ProtocolRecord(network.NetworkAddress.Protocol.Value()),
				},
				Name: network.NetworkName,
				CIDR: network.NetworkCidr,
			})
		}
	}

	return routerRecord, switchRecords, networkRecords
}

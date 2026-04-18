package mappers

import (
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
	"topologyinventory/internal/framework/adapters/output/sqlite/data"
)

type RouterSQLiteMapper struct{}

func (m RouterSQLiteMapper) RouterDataToDomain(
	routerRecord data.RouterRecord,
) (entity.Router, error) {
	id, err := valueobject.NewID(routerRecord.RouterID)
	if err != nil {
		return nil, err
	}
	vendor, err := valueobject.NewVendor(routerRecord.Vendor.Value())
	if err != nil {
		return nil, err
	}
	model, err := valueobject.NewModel(routerRecord.Model.Value())
	if err != nil {
		return nil, err
	}
	ip, err := valueobject.NewIP(routerRecord.Address.Address)
	if err != nil {
		return nil, err
	}
	location := m.LocationDataToLocation(routerRecord.Location)
	routerType, err := valueobject.NewRouterType(routerRecord.RouterType.Value())
	if err != nil {
		return nil, err
	}

	router := entity.NewRouter(id, vendor, model, ip, location, routerType)
	if routerRecord.RouterType == data.RouterTypeRecordCore {
		routers, err := m.getRoutersFromData(routerRecord.Routers)
		if err != nil {
			return nil, err
		}
		return entity.NewCoreRouter(
			router.ID,
			router.Vendor,
			router.Model,
			router.IP,
			router.Location,
			routers,
		), nil
	}

	switches, err := m.getSwitchesFromData(routerRecord.Switches, router.ID)
	if err != nil {
		return nil, err
	}
	return entity.NewEdgeRouter(
		router.ID,
		router.Vendor,
		router.Model,
		router.IP,
		router.Location,
		switches,
	), nil
}

func (m RouterSQLiteMapper) RouterDomainToData(router entity.Router) data.RouterRecord {
	base := extractRouterBase(router)
	routerRecord := data.RouterRecord{
		RouterID:   base.ID.String(),
		Vendor:     data.VendorRecord(base.Vendor.Value()),
		Model:      data.ModelRecord(base.Model.Value()),
		Address:    toIPRecord(base.IP),
		Location:   m.LocationDomainToLocationData(base.Location),
		RouterType: data.RouterTypeRecord(base.RouterType.Value()),
	}
	routerRecord.Location.LocationID = base.ID.String()

	if coreRouter, ok := router.(entity.CoreRouter); ok {
		routerRecord.Routers = m.getRoutersFromDomain(coreRouter.GetRouters(), base.ID.String())
	} else if edgeRouter, ok := router.(entity.EdgeRouter); ok {
		routerRecord.Switches = m.getSwitchesFromDomain(edgeRouter.GetSwitches(), base.ID.String())
	}

	return routerRecord
}

func (m RouterSQLiteMapper) SwitchDataToDomain(
	switchRecord data.SwitchRecord,
	routerID valueobject.ID,
) (entity.Switch, error) {
	id, err := valueobject.NewID(switchRecord.SwitchID)
	if err != nil {
		return entity.Switch{}, err
	}
	if switchRecord.RouterID != nil {
		routerID, err = valueobject.NewID(*switchRecord.RouterID)
		if err != nil {
			return entity.Switch{}, err
		}
	}
	vendor, err := valueobject.NewVendor(switchRecord.Vendor.Value())
	if err != nil {
		return entity.Switch{}, err
	}
	model, err := valueobject.NewModel(switchRecord.Model.Value())
	if err != nil {
		return entity.Switch{}, err
	}
	ip, err := valueobject.NewIP(switchRecord.Address.Address)
	if err != nil {
		return entity.Switch{}, err
	}
	location := m.LocationDataToLocation(switchRecord.Location)
	switchType, err := valueobject.NewSwitchType(switchRecord.SwitchType.Value())
	if err != nil {
		return entity.Switch{}, err
	}
	networks, err := m.getNetworksFromData(switchRecord.Networks)
	if err != nil {
		return entity.Switch{}, err
	}

	return entity.NewSwitch(
		id,
		routerID,
		vendor,
		model,
		ip,
		location,
		switchType,
		networks,
	), nil
}

func (m RouterSQLiteMapper) SwitchDomainToData(networkSwitch entity.Switch) data.SwitchRecord {
	switchRecord := data.SwitchRecord{
		SwitchID:   networkSwitch.ID.String(),
		RouterID:   stringPtr(networkSwitch.RouterID.String()),
		Vendor:     data.VendorRecord(networkSwitch.Vendor.Value()),
		Model:      data.ModelRecord(networkSwitch.Model.Value()),
		Address:    toIPRecord(networkSwitch.IP),
		Location:   m.LocationDomainToLocationData(networkSwitch.Location),
		SwitchType: data.SwitchTypeRecord(networkSwitch.SwitchType.Value()),
		Networks: m.getNetworksFromDomain(
			networkSwitch.SwitchNetworks,
			networkSwitch.ID.String(),
		),
	}
	switchRecord.Location.LocationID = networkSwitch.ID.String()
	return switchRecord
}

func (RouterSQLiteMapper) LocationDataToLocation(
	locationRecord data.LocationRecord,
) valueobject.Location {
	return valueobject.NewLocation(
		locationRecord.Address,
		locationRecord.City,
		locationRecord.State,
		locationRecord.ZipCode,
		locationRecord.Country,
		locationRecord.Latitude,
		locationRecord.Longitude,
	)
}

func (RouterSQLiteMapper) LocationDomainToLocationData(
	location valueobject.Location,
) data.LocationRecord {
	return data.LocationRecord{
		Address:   location.Address,
		City:      location.City,
		State:     location.State,
		ZipCode:   location.ZipCode,
		Country:   location.Country,
		Latitude:  location.Latitude,
		Longitude: location.Longitude,
	}
}

func (m RouterSQLiteMapper) getRoutersFromData(
	routerRecords []data.RouterRecord,
) (map[valueobject.ID]entity.Router, error) {
	routers := make(map[valueobject.ID]entity.Router, len(routerRecords))
	for _, routerRecord := range routerRecords {
		router, err := m.RouterDataToDomain(routerRecord)
		if err != nil {
			return nil, err
		}
		routers[router.GetID()] = router
	}
	return routers, nil
}

func (m RouterSQLiteMapper) getRoutersFromDomain(
	routers map[valueobject.ID]entity.Router,
	parentRouterID string,
) []data.RouterRecord {
	routerRecords := make([]data.RouterRecord, 0, len(routers))
	for _, router := range routers {
		routerRecord := m.RouterDomainToData(router)
		routerRecord.ParentRouterID = stringPtr(parentRouterID)
		routerRecords = append(routerRecords, routerRecord)
	}
	return routerRecords
}

func (m RouterSQLiteMapper) getSwitchesFromData(
	switchRecords []data.SwitchRecord,
	routerID valueobject.ID,
) (map[valueobject.ID]entity.Switch, error) {
	switches := make(map[valueobject.ID]entity.Switch, len(switchRecords))
	for _, switchRecord := range switchRecords {
		networkSwitch, err := m.SwitchDataToDomain(switchRecord, routerID)
		if err != nil {
			return nil, err
		}
		switches[networkSwitch.ID] = networkSwitch
	}
	return switches, nil
}

func (m RouterSQLiteMapper) getSwitchesFromDomain(
	switches map[valueobject.ID]entity.Switch,
	routerID string,
) []data.SwitchRecord {
	switchRecords := make([]data.SwitchRecord, 0, len(switches))

	for _, networkSwitch := range switches {
		switchRecord := m.SwitchDomainToData(networkSwitch)
		switchRecord.RouterID = stringPtr(routerID)
		switchRecords = append(switchRecords, switchRecord)
	}
	return switchRecords
}

func (RouterSQLiteMapper) getNetworksFromData(
	networkRecords []data.NetworkRecord,
) ([]valueobject.Network, error) {
	networks := make([]valueobject.Network, 0, len(networkRecords))
	for _, networkRecord := range networkRecords {
		ip, err := valueobject.NewIP(networkRecord.Address.Address)
		if err != nil {
			return nil, err
		}
		network, err := valueobject.NewNetwork(ip, networkRecord.Name, networkRecord.CIDR)
		if err != nil {
			return nil, err
		}
		networks = append(networks, network)
	}
	return networks, nil
}

func (RouterSQLiteMapper) getNetworksFromDomain(
	networks []valueobject.Network,
	switchID string,
) []data.NetworkRecord {
	networkRecords := make([]data.NetworkRecord, 0, len(networks))
	for _, network := range networks {
		networkRecords = append(networkRecords, data.NetworkRecord{
			SwitchID: switchID,
			Address:  toIPRecord(network.NetworkAddress),
			Name:     network.NetworkName,
			CIDR:     network.NetworkCidr,
		})
	}
	return networkRecords
}

func extractRouterBase(r entity.Router) entity.RouterBase {
	switch v := r.(type) {
	case entity.CoreRouter:
		return v.RouterBase
	case entity.EdgeRouter:
		return v.RouterBase
	case entity.RouterBase:
		return v
	default:
		return entity.RouterBase{}
	}
}

func toIPRecord(ip valueobject.IP) data.IPRecord {
	return data.IPRecord{
		Address:  ip.Value(),
		Protocol: data.ProtocolRecord(ip.Protocol.Value()),
	}
}

func stringPtr(value string) *string {
	return &value
}

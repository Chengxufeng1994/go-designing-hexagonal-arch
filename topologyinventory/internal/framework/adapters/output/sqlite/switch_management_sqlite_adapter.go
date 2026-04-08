package sqlite

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	sqlitemappers "topologyinventory/internal/framework/adapters/output/sqlite/mappers"
)

var _ outputport.SwitchManagementOutputPort = (*SwitchManagementSQLiteAdapter)(nil)

type SwitchManagementSQLiteAdapter struct {
	store *sqliteStore
}

func NewSwitchManagementSQLiteAdapter(
	store *sqliteStore,
) *SwitchManagementSQLiteAdapter {
	return &SwitchManagementSQLiteAdapter{store: store}
}

func (a *SwitchManagementSQLiteAdapter) RetrieveSwitch(id valueobject.ID) (entity.Switch, error) {
	record, err := a.store.fetchSwitchRecord(id.String())
	if err != nil {
		return entity.Switch{}, err
	}
	networkRecords, err := a.store.fetchNetworkRecordsBySwitchIDs([]string{id.String()})
	if err != nil {
		return entity.Switch{}, err
	}
	record.Networks = networkRecords
	var routerID valueobject.ID
	if record.RouterID != nil {
		routerID, err = valueobject.NewID(*record.RouterID)
		if err != nil {
			return entity.Switch{}, err
		}
	}
	return sqlitemappers.RouterSQLiteMapper{}.SwitchDataToDomain(record, routerID)
}

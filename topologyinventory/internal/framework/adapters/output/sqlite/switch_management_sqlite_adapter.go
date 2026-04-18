package sqlite

import (
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
	sqlitedao "topologyinventory/internal/framework/adapters/output/sqlite/dao"
	sqlitemappers "topologyinventory/internal/framework/adapters/output/sqlite/mappers"
)

var _ outputport.SwitchManagementOutputPort = (*SwitchManagementSQLiteAdapter)(nil)

type SwitchManagementSQLiteAdapter struct {
	dao *sqlitedao.SwitchManagementDAO
}

func NewSwitchManagementSQLiteAdapter(
	store *SQLiteStore,
) *SwitchManagementSQLiteAdapter {
	return &SwitchManagementSQLiteAdapter{dao: sqlitedao.NewSwitchManagementDAO(store.db)}
}

func (a *SwitchManagementSQLiteAdapter) RetrieveSwitch(id valueobject.ID) (entity.Switch, error) {
	record, err := a.dao.FetchSwitchRecord(id.String())
	if err != nil {
		return entity.Switch{}, err
	}
	networkRecords, err := a.dao.FetchNetworkRecordsBySwitchIDs([]string{id.String()})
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

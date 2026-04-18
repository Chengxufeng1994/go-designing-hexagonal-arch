package sqlite

import (
	"database/sql"

	"github.com/google/uuid"
	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/inventorycore/entity"
	"topologyinventory/internal/domain/valueobject"
	sqlitedao "topologyinventory/internal/framework/adapters/output/sqlite/dao"
	"topologyinventory/internal/framework/adapters/output/sqlite/data"
	sqlitemappers "topologyinventory/internal/framework/adapters/output/sqlite/mappers"
)

var _ outputport.RouterManagementOutputPort = (*RouterManagementSQLiteAdapter)(nil)

type RouterManagementSQLiteAdapter struct {
	dao *sqlitedao.RouterManagementDAO
}

func NewRouterManagementSQLiteAdapter(
	store *SQLiteStore,
) *RouterManagementSQLiteAdapter {
	return &RouterManagementSQLiteAdapter{dao: sqlitedao.NewRouterManagementDAO(store.db)}
}

func (a *RouterManagementSQLiteAdapter) RetrieveRouter(id valueobject.ID) (entity.Router, error) {
	record, err := a.dao.FetchRouterRecord(id.String())
	if err != nil {
		return nil, err
	}

	record.Switches, err = a.fetchSwitchesWithNetworks(id.String())
	if err != nil {
		return nil, err
	}

	record.Routers, err = a.dao.FetchChildRouterRecords(id.String())
	if err != nil {
		return nil, err
	}

	return sqlitemappers.RouterSQLiteMapper{}.RouterDataToDomain(record)
}

func (a *RouterManagementSQLiteAdapter) RemoveRouter(id valueobject.ID) (entity.Router, error) {
	router, err := a.RetrieveRouter(id)
	if err != nil {
		return nil, err
	}

	tx, err := a.dao.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := a.dao.DeleteRouterRecord(tx, id.String()); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return router, nil
}

func (a *RouterManagementSQLiteAdapter) PersistRouter(router entity.Router) (entity.Router, error) {
	normalized := normalizeRouterIDs(router)
	record := sqlitemappers.RouterSQLiteMapper{}.RouterDomainToData(normalized)

	tx, err := a.dao.BeginTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := a.writeRouterRecord(tx, record); err != nil {
		return nil, err
	}

	return normalized, tx.Commit()
}

// writeRouterRecord writes a fully-populated RouterRecord tree in a single transaction:
// the router itself, its switches (with networks), or its child routers.
func (a *RouterManagementSQLiteAdapter) writeRouterRecord(tx *sql.Tx, record data.RouterRecord) error {
	if err := a.dao.ReplaceRouterRecord(tx, record); err != nil {
		return err
	}

	for _, sw := range record.Switches {
		if err := a.dao.ReplaceSwitchRecord(tx, sw); err != nil {
			return err
		}
		if err := a.dao.ReplaceSwitchNetworks(tx, sw.SwitchID, sw.Networks); err != nil {
			return err
		}
	}

	if record.RouterType == data.RouterTypeRecordCore {
		if err := a.dao.ClearRouterChildren(tx, record.RouterID); err != nil {
			return err
		}
		for _, child := range record.Routers {
			if err := a.dao.ReplaceRouterRecord(tx, child); err != nil {
				return err
			}
		}
	}

	return nil
}

// fetchSwitchesWithNetworks fetches all switches for a router and attaches their networks.
func (a *RouterManagementSQLiteAdapter) fetchSwitchesWithNetworks(routerID string) ([]data.SwitchRecord, error) {
	switchRecords, err := a.dao.FetchSwitchRecordsByRouterID(routerID)
	if err != nil {
		return nil, err
	}
	if len(switchRecords) == 0 {
		return switchRecords, nil
	}

	switchIDs := make([]string, len(switchRecords))
	for i, sr := range switchRecords {
		switchIDs[i] = sr.SwitchID
	}

	networkRecords, err := a.dao.FetchNetworkRecordsBySwitchIDs(switchIDs)
	if err != nil {
		return nil, err
	}

	for i, sr := range switchRecords {
		for _, nr := range networkRecords {
			if nr.SwitchID == sr.SwitchID {
				switchRecords[i].Networks = append(switchRecords[i].Networks, nr)
			}
		}
	}

	return switchRecords, nil
}

func normalizeRouterIDs(router entity.Router) entity.Router {
	switch r := router.(type) {
	case entity.CoreRouter:
		routerID := ensureID(r.ID)
		children := make(map[valueobject.ID]entity.Router, len(r.Routers))
		for _, child := range r.Routers {
			normalizedChild := normalizeRouterIDs(child)
			children[normalizedChild.GetID()] = normalizedChild
		}
		return entity.NewCoreRouter(routerID, r.Vendor, r.Model, r.IP, r.Location, children)
	case entity.EdgeRouter:
		routerID := ensureID(r.ID)
		switches := make(map[valueobject.ID]entity.Switch, len(r.Switches))
		for _, networkSwitch := range r.Switches {
			normalizedSwitch := normalizeSwitchID(networkSwitch, routerID)
			switches[normalizedSwitch.ID] = normalizedSwitch
		}
		return entity.NewEdgeRouter(routerID, r.Vendor, r.Model, r.IP, r.Location, switches)
	case entity.RouterBase:
		routerID := ensureID(r.ID)
		return entity.NewRouter(routerID, r.Vendor, r.Model, r.IP, r.Location, r.RouterType)
	default:
		return router
	}
}

func normalizeSwitchID(networkSwitch entity.Switch, routerID valueobject.ID) entity.Switch {
	switchID := ensureID(networkSwitch.ID)

	return entity.NewSwitch(
		switchID,
		routerID,
		networkSwitch.Vendor,
		networkSwitch.Model,
		networkSwitch.IP,
		networkSwitch.Location,
		networkSwitch.SwitchType,
		networkSwitch.SwitchNetworks,
	)
}

func ensureID(id valueobject.ID) valueobject.ID {
	if id == (valueobject.ID{}) {
		return uuid.New()
	}

	return id
}

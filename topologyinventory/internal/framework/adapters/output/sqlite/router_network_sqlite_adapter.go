package sqlite

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	outputport "topologyinventory/internal/application/ports/output"
	"topologyinventory/internal/domain/entity"
	"topologyinventory/internal/domain/valueobject"
	"topologyinventory/internal/framework/adapters/output/sqlite/data"
	sqlitemappers "topologyinventory/internal/framework/adapters/output/sqlite/mappers"

	_ "modernc.org/sqlite"
)

var ErrRouterNotFound = errors.New("router not found")

var _ outputport.RouterNetworkOutputPort = (*RouterNetworkSQLiteAdapter)(nil)

type RouterNetworkSQLiteAdapter struct {
	db *sql.DB
}

func NewRouterNetworkSQLiteAdapter() (*RouterNetworkSQLiteAdapter, error) {
	return newRouterNetworkSQLiteAdapter(sqliteDBPath())
}

func newRouterNetworkSQLiteAdapter(dbPath string) (*RouterNetworkSQLiteAdapter, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	adapter := &RouterNetworkSQLiteAdapter{db: db}
	if err := adapter.setupSQLiteDatabase(); err != nil {
		return nil, err
	}

	return adapter, nil
}

func (a *RouterNetworkSQLiteAdapter) FetchRouterByID(
	routerID valueobject.ID,
) (entity.EdgeRouter, error) {
	routerRecord, err := a.fetchRouterRecord(routerID.String())
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	switchRecords, err := a.fetchSwitchRecords(routerID.String())
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	networkRecords, err := a.fetchNetworkRecordsByRouterID(routerID.String())
	if err != nil {
		return entity.EdgeRouter{}, err
	}

	return sqlitemappers.RouterSQLiteMapper{}.ToDomain(routerRecord, switchRecords, networkRecords)
}

func (a *RouterNetworkSQLiteAdapter) PersistRouter(router entity.EdgeRouter) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	routerRecord, switchRecords, networkRecords := sqlitemappers.RouterSQLiteMapper{}.ToRecords(
		router,
	)

	if _, err := tx.Exec(
		`INSERT OR REPLACE INTO routers(router_id, router_type) VALUES(?, ?)`,
		routerRecord.RouterID,
		routerRecord.RouterType.Value(),
	); err != nil {
		return err
	}

	if _, err := tx.Exec(
		`DELETE FROM networks WHERE switch_id IN (SELECT switch_id FROM switches WHERE router_id = ?)`,
		routerRecord.RouterID,
	); err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM switches WHERE router_id = ?`, routerRecord.RouterID); err != nil {
		return err
	}

	for _, switchRecord := range switchRecords {
		if _, err := tx.Exec(
			`INSERT OR REPLACE INTO switches(switch_id, router_id, switch_type, switch_ip_address, switch_ip_protocol) VALUES(?, ?, ?, ?, ?)`,
			switchRecord.SwitchID,
			switchRecord.RouterID,
			switchRecord.SwitchType.Value(),
			switchRecord.Address.Address,
			switchRecord.Address.Protocol.Value(),
		); err != nil {
			return err
		}
	}

	for _, networkRecord := range networkRecords {
		if _, err := tx.Exec(
			`INSERT INTO networks(switch_id, network_address, network_protocol, network_name, network_cidr) VALUES(?, ?, ?, ?, ?)`,
			networkRecord.SwitchID,
			networkRecord.Address.Address,
			networkRecord.Address.Protocol.Value(),
			networkRecord.Name,
			networkRecord.CIDR,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (a *RouterNetworkSQLiteAdapter) setupSQLiteDatabase() error {
	return a.seedIfEmptyFromSQL()
}

func (a *RouterNetworkSQLiteAdapter) seedIfEmptyFromSQL() error {
	var count int
	if err := a.db.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'routers'`,
	).Scan(&count); err != nil {
		return err
	}

	if count == 0 {
		return a.executeInventorySQL()
	}

	if err := a.db.QueryRow(`SELECT COUNT(*) FROM routers`).Scan(&count); err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	return a.executeInventorySQL()
}

func (a *RouterNetworkSQLiteAdapter) executeInventorySQL() error {
	content, err := os.ReadFile(inventorySQLPath())
	if err != nil {
		return err
	}

	statements := strings.Split(string(content), ";")
	for _, statement := range statements {
		trimmed := strings.TrimSpace(statement)
		if trimmed == "" {
			continue
		}

		if _, err := a.db.Exec(trimmed); err != nil {
			return err
		}
	}

	return nil
}

func (a *RouterNetworkSQLiteAdapter) fetchRouterRecord(routerID string) (data.RouterRecord, error) {
	var record data.RouterRecord
	err := a.db.QueryRow(
		`SELECT router_id, router_type FROM routers WHERE router_id = ?`,
		routerID,
	).Scan(&record.RouterID, &record.RouterType)
	if errors.Is(err, sql.ErrNoRows) {
		return data.RouterRecord{}, ErrRouterNotFound
	}

	return record, err
}

func (a *RouterNetworkSQLiteAdapter) fetchSwitchRecords(routerID string) ([]data.SwitchRecord, error) {
	rows, err := a.db.Query(
		`SELECT switch_id, router_id, switch_type, switch_ip_address, switch_ip_protocol FROM switches WHERE router_id = ? ORDER BY switch_id`,
		routerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []data.SwitchRecord
	for rows.Next() {
		var record data.SwitchRecord
		var address string
		var protocol data.ProtocolRecord
		if err := rows.Scan(&record.SwitchID, &record.RouterID, &record.SwitchType, &address, &protocol); err != nil {
			return nil, err
		}
		record.Address = data.IPRecord{Address: address, Protocol: protocol}
		records = append(records, record)
	}

	return records, rows.Err()
}

func (a *RouterNetworkSQLiteAdapter) fetchNetworkRecordsByRouterID(
	routerID string,
) ([]data.NetworkRecord, error) {
	rows, err := a.db.Query(
		`SELECT n.switch_id, n.network_address, n.network_protocol, n.network_name, n.network_cidr
		FROM networks n
		JOIN switches s ON s.switch_id = n.switch_id
		WHERE s.router_id = ?
		ORDER BY n.network_id`,
		routerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []data.NetworkRecord
	for rows.Next() {
		var record data.NetworkRecord
		var address string
		var protocol data.ProtocolRecord
		if err := rows.Scan(
			&record.SwitchID,
			&address,
			&protocol,
			&record.Name,
			&record.CIDR,
		); err != nil {
			return nil, err
		}
		record.Address = data.IPRecord{
			Address:  address,
			Protocol: protocol,
		}

		records = append(records, record)
	}

	return records, rows.Err()
}

func inventorySQLPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..", "..", "..", "..", "..",
		"testdata",
		"inventory.sql",
	)
}

func sqliteDBPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..", "..", "..", "..", "..",
		"data",
		"sqlite.db",
	)
}

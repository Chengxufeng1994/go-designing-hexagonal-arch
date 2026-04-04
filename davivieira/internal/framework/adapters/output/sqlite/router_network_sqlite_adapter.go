package sqlite

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"

	outputport "davivieira/internal/application/ports/output"
	"davivieira/internal/domain/entity"
	"davivieira/internal/domain/valueobject"
	jsondto "davivieira/internal/framework/adapters/output/file/json"
	filemappers "davivieira/internal/framework/adapters/output/file/mappers"
	"davivieira/internal/framework/adapters/output/sqlite/data"
	sqlitemappers "davivieira/internal/framework/adapters/output/sqlite/mappers"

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
	if err := adapter.initSchema(); err != nil {
		return nil, err
	}

	if err := adapter.seedIfEmpty(); err != nil {
		return nil, err
	}

	return adapter, nil
}

func (a *RouterNetworkSQLiteAdapter) FetchRouterByID(
	routerID valueobject.RouterID,
) (entity.Router, error) {
	routerRecord, err := a.fetchRouterRecord(routerID.String())
	if err != nil {
		return entity.Router{}, err
	}

	switchRecord, err := a.fetchSwitchRecord(routerID.String())
	if err != nil {
		return entity.Router{}, err
	}

	networkRecords, err := a.fetchNetworkRecords(switchRecord.SwitchID)
	if err != nil {
		return entity.Router{}, err
	}

	return sqlitemappers.RouterSQLiteMapper{}.ToDomain(routerRecord, switchRecord, networkRecords)
}

func (a *RouterNetworkSQLiteAdapter) PersistRouter(router entity.Router) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	routerRecord, switchRecord, networkRecords := sqlitemappers.RouterSQLiteMapper{}.ToRecords(router)

	if _, err := tx.Exec(
		`INSERT OR REPLACE INTO routers(router_id, router_type) VALUES(?, ?)`,
		routerRecord.RouterID,
		routerRecord.RouterType.Value(),
	); err != nil {
		return err
	}

	if _, err := tx.Exec(
		`INSERT OR REPLACE INTO switches(switch_id, router_id, switch_type, address, protocol) VALUES(?, ?, ?, ?, ?)`,
		switchRecord.SwitchID,
		switchRecord.RouterID,
		switchRecord.SwitchType.Value(),
		switchRecord.Address.Address,
		switchRecord.Address.Protocol.Value(),
	); err != nil {
		return err
	}

	if _, err := tx.Exec(
		`DELETE FROM networks WHERE switch_id = ?`,
		switchRecord.SwitchID,
	); err != nil {
		return err
	}

	for _, networkRecord := range networkRecords {
		if _, err := tx.Exec(
			`INSERT INTO networks(switch_id, address, protocol, name, cidr) VALUES(?, ?, ?, ?, ?)`,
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

func (a *RouterNetworkSQLiteAdapter) initSchema() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS routers (
			router_id TEXT PRIMARY KEY,
			router_type TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS switches (
			switch_id TEXT PRIMARY KEY,
			router_id TEXT NOT NULL UNIQUE,
			switch_type TEXT NOT NULL,
			address TEXT NOT NULL,
			protocol TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS networks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			switch_id TEXT NOT NULL,
			address TEXT NOT NULL,
			protocol TEXT NOT NULL,
			name TEXT NOT NULL,
			cidr INTEGER NOT NULL
		)`,
	}

	for _, statement := range statements {
		if _, err := a.db.Exec(statement); err != nil {
			return err
		}
	}

	return nil
}

func (a *RouterNetworkSQLiteAdapter) seedIfEmpty() error {
	var count int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM routers`).Scan(&count); err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	content, err := os.ReadFile(routerInventoryPath())
	if err != nil {
		return err
	}

	var routersJSON []jsondto.Router
	if err := json.Unmarshal(content, &routersJSON); err != nil {
		return err
	}

	mapper := filemappers.RouterJSONFileMapper{}
	for _, routerJSON := range routersJSON {
		router, err := mapper.ToDomain(routerJSON)
		if err != nil {
			return err
		}

		if err := a.PersistRouter(router); err != nil {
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

func (a *RouterNetworkSQLiteAdapter) fetchSwitchRecord(routerID string) (data.SwitchRecord, error) {
	var record data.SwitchRecord
	var address string
	var protocol data.ProtocolRecord
	err := a.db.QueryRow(
		`SELECT switch_id, router_id, switch_type, address, protocol FROM switches WHERE router_id = ?`,
		routerID,
	).Scan(&record.SwitchID, &record.RouterID, &record.SwitchType, &address, &protocol)
	record.Address = data.IPRecord{
		Address:  address,
		Protocol: protocol,
	}
	return record, err
}

func (a *RouterNetworkSQLiteAdapter) fetchNetworkRecords(switchID string) ([]data.NetworkRecord, error) {
	rows, err := a.db.Query(
		`SELECT switch_id, address, protocol, name, cidr FROM networks WHERE switch_id = ? ORDER BY id`,
		switchID,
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

func routerInventoryPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..", "..", "..", "..", "..",
		"data",
		"inventory.json",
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

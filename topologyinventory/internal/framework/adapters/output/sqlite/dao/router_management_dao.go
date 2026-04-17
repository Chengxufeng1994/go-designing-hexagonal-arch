package dao

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"topologyinventory/internal/framework/adapters/output/sqlite/data"
)

var (
	ErrSwitchNotFound = errors.New("switch not found")
	ErrRouterNotFound = errors.New("router not found")
)

type RouterManagementDAO struct {
	db *sql.DB
}

func NewRouterManagementDAO(db *sql.DB) *RouterManagementDAO {
	return &RouterManagementDAO{db: db}
}

func (d *RouterManagementDAO) BeginTx() (*sql.Tx, error) {
	return d.db.Begin()
}

func (d *RouterManagementDAO) FetchRouterRecord(routerID string) (data.RouterRecord, error) {
	var record data.RouterRecord
	var parentRouterID sql.NullString
	err := d.db.QueryRow(
		`SELECT r.router_id, r.router_type, r.parent_router_id, r.vendor, r.model,
		        r.router_ip_protocol, r.router_ip_address,
		        l.location_id, l.address, l.city, l.state, l.zip_code, l.country, l.latitude, l.longitude
		   FROM routers r
		   JOIN location l ON l.location_id = r.location_id
		  WHERE r.router_id = ?`,
		routerID,
	).Scan(
		&record.RouterID,
		&record.RouterType,
		&parentRouterID,
		&record.Vendor,
		&record.Model,
		&record.Address.Protocol,
		&record.Address.Address,
		&record.Location.LocationID,
		&record.Location.Address,
		&record.Location.City,
		&record.Location.State,
		&record.Location.ZipCode,
		&record.Location.Country,
		&record.Location.Latitude,
		&record.Location.Longitude,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return data.RouterRecord{}, ErrRouterNotFound
	}
	if err != nil {
		return data.RouterRecord{}, err
	}
	if parentRouterID.Valid {
		record.ParentRouterID = &parentRouterID.String
	}

	return record, nil
}

func (d *RouterManagementDAO) FetchChildRouterRecords(parentRouterID string) ([]data.RouterRecord, error) {
	rows, err := d.db.Query(
		`SELECT r.router_id, r.router_type, r.parent_router_id, r.vendor, r.model,
		        r.router_ip_protocol, r.router_ip_address,
		        l.location_id, l.address, l.city, l.state, l.zip_code, l.country, l.latitude, l.longitude
		   FROM routers r
		   JOIN location l ON l.location_id = r.location_id
		  WHERE r.parent_router_id = ?
		  ORDER BY r.router_id`,
		parentRouterID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []data.RouterRecord
	for rows.Next() {
		var record data.RouterRecord
		var parent sql.NullString
		if err := rows.Scan(
			&record.RouterID,
			&record.RouterType,
			&parent,
			&record.Vendor,
			&record.Model,
			&record.Address.Protocol,
			&record.Address.Address,
			&record.Location.LocationID,
			&record.Location.Address,
			&record.Location.City,
			&record.Location.State,
			&record.Location.ZipCode,
			&record.Location.Country,
			&record.Location.Latitude,
			&record.Location.Longitude,
		); err != nil {
			return nil, err
		}
		if parent.Valid {
			record.ParentRouterID = &parent.String
		}
		records = append(records, record)
	}

	return records, rows.Err()
}

func (d *RouterManagementDAO) FetchSwitchRecordsByRouterID(routerID string) ([]data.SwitchRecord, error) {
	rows, err := d.db.Query(
		`SELECT s.switch_id, s.router_id, s.switch_type, s.vendor, s.model,
		        s.switch_ip_protocol, s.switch_ip_address,
		        l.location_id, l.address, l.city, l.state, l.zip_code, l.country, l.latitude, l.longitude
		   FROM switches s
		   JOIN location l ON l.location_id = s.location_id
		  WHERE s.router_id = ?
		  ORDER BY s.switch_id`,
		routerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []data.SwitchRecord
	for rows.Next() {
		var record data.SwitchRecord
		var nullableRouterID sql.NullString
		if err := rows.Scan(
			&record.SwitchID,
			&nullableRouterID,
			&record.SwitchType,
			&record.Vendor,
			&record.Model,
			&record.Address.Protocol,
			&record.Address.Address,
			&record.Location.LocationID,
			&record.Location.Address,
			&record.Location.City,
			&record.Location.State,
			&record.Location.ZipCode,
			&record.Location.Country,
			&record.Location.Latitude,
			&record.Location.Longitude,
		); err != nil {
			return nil, err
		}
		if nullableRouterID.Valid {
			record.RouterID = &nullableRouterID.String
		}
		records = append(records, record)
	}

	return records, rows.Err()
}

func (d *RouterManagementDAO) FetchNetworkRecordsBySwitchIDs(switchIDs []string) ([]data.NetworkRecord, error) {
	if len(switchIDs) == 0 {
		return nil, nil
	}

	placeholders := strings.Repeat("?,", len(switchIDs))
	placeholders = strings.TrimSuffix(placeholders, ",")
	args := make([]any, 0, len(switchIDs))
	for _, id := range switchIDs {
		args = append(args, id)
	}

	rows, err := d.db.Query(
		fmt.Sprintf(
			`SELECT switch_id, network_address, network_protocol, network_name, network_cidr
			   FROM networks
			  WHERE switch_id IN (%s)
			  ORDER BY network_id`,
			placeholders,
		),
		args...,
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
		record.Address = data.IPRecord{Address: address, Protocol: protocol}
		records = append(records, record)
	}

	return records, rows.Err()
}

func (d *RouterManagementDAO) ReplaceRouterRecord(tx *sql.Tx, record data.RouterRecord) error {
	if _, err := tx.Exec(
		`INSERT OR REPLACE INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		record.Location.LocationID,
		record.Location.Address,
		record.Location.City,
		record.Location.State,
		record.Location.ZipCode,
		record.Location.Country,
		record.Location.Latitude,
		record.Location.Longitude,
	); err != nil {
		return err
	}

	_, err := tx.Exec(
		`INSERT OR REPLACE INTO routers(
			router_id, router_type, parent_router_id, vendor, model,
			router_ip_protocol, router_ip_address, location_id
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		record.RouterID,
		record.RouterType.Value(),
		record.ParentRouterID,
		record.Vendor.Value(),
		record.Model.Value(),
		record.Address.Protocol.Value(),
		record.Address.Address,
		record.Location.LocationID,
	)
	return err
}

func (d *RouterManagementDAO) ReplaceSwitchRecord(tx *sql.Tx, record data.SwitchRecord) error {
	if _, err := tx.Exec(
		`INSERT OR REPLACE INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		record.Location.LocationID,
		record.Location.Address,
		record.Location.City,
		record.Location.State,
		record.Location.ZipCode,
		record.Location.Country,
		record.Location.Latitude,
		record.Location.Longitude,
	); err != nil {
		return err
	}

	_, err := tx.Exec(
		`INSERT OR REPLACE INTO switches(
			switch_id, router_id, switch_type, vendor, model,
			switch_ip_protocol, switch_ip_address, location_id
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		record.SwitchID,
		record.RouterID,
		record.SwitchType.Value(),
		record.Vendor.Value(),
		record.Model.Value(),
		record.Address.Protocol.Value(),
		record.Address.Address,
		record.Location.LocationID,
	)
	return err
}

func (d *RouterManagementDAO) ReplaceSwitchNetworks(tx *sql.Tx, switchID string, records []data.NetworkRecord) error {
	if _, err := tx.Exec(`DELETE FROM networks WHERE switch_id = ?`, switchID); err != nil {
		return err
	}

	for _, record := range records {
		if _, err := tx.Exec(
			`INSERT INTO networks(switch_id, network_address, network_protocol, network_name, network_cidr) VALUES(?, ?, ?, ?, ?)`,
			record.SwitchID,
			record.Address.Address,
			record.Address.Protocol.Value(),
			record.Name,
			record.CIDR,
		); err != nil {
			return err
		}
	}

	return nil
}

func (d *RouterManagementDAO) DeleteRouterRecord(tx *sql.Tx, routerID string) error {
	_, err := tx.Exec(`DELETE FROM routers WHERE router_id = ?`, routerID)
	return err
}

func (d *RouterManagementDAO) ClearRouterChildren(tx *sql.Tx, parentRouterID string) error {
	_, err := tx.Exec(
		`UPDATE routers SET parent_router_id = NULL WHERE parent_router_id = ?`,
		parentRouterID,
	)
	return err
}

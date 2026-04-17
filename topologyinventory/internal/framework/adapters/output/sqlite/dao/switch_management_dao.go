package dao

import (
	"database/sql"
	"errors"

	"topologyinventory/internal/framework/adapters/output/sqlite/data"
)

type SwitchManagementDAO struct {
	db *sql.DB
}

func NewSwitchManagementDAO(db *sql.DB) *SwitchManagementDAO {
	return &SwitchManagementDAO{db: db}
}

func (d *SwitchManagementDAO) FetchSwitchRecord(switchID string) (data.SwitchRecord, error) {
	var record data.SwitchRecord
	var routerID sql.NullString
	err := d.db.QueryRow(
		`SELECT s.switch_id, s.router_id, s.switch_type, s.vendor, s.model,
		        s.switch_ip_protocol, s.switch_ip_address,
		        l.location_id, l.address, l.city, l.state, l.zip_code, l.country, l.latitude, l.longitude
		   FROM switches s
		   JOIN location l ON l.location_id = s.location_id
		  WHERE s.switch_id = ?`,
		switchID,
	).Scan(
		&record.SwitchID,
		&routerID,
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
	)
	if errors.Is(err, sql.ErrNoRows) {
		return data.SwitchRecord{}, ErrSwitchNotFound
	}
	if err != nil {
		return data.SwitchRecord{}, err
	}
	if routerID.Valid {
		record.RouterID = &routerID.String
	}

	return record, nil
}

func (d *SwitchManagementDAO) FetchNetworkRecordsBySwitchIDs(switchIDs []string) ([]data.NetworkRecord, error) {
	routerDAO := RouterManagementDAO{db: d.db}
	return routerDAO.FetchNetworkRecordsBySwitchIDs(switchIDs)
}

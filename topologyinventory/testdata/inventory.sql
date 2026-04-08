CREATE TABLE IF NOT EXISTS location (
    location_id  TEXT    PRIMARY KEY NOT NULL,
    address      TEXT    NOT NULL,
    city         TEXT    NOT NULL,
    state        TEXT    NOT NULL,
    zip_code     INTEGER NOT NULL,
    country      TEXT    NOT NULL,
    latitude     REAL    NOT NULL,
    longitude    REAL    NOT NULL
);

CREATE TABLE IF NOT EXISTS routers (
    router_id          TEXT    PRIMARY KEY NOT NULL,
    parent_router_id   TEXT,
    router_type        TEXT    NOT NULL,
    vendor             TEXT    NOT NULL,
    model              TEXT    NOT NULL,
    router_ip_protocol TEXT    NOT NULL,
    router_ip_address  TEXT    NOT NULL,
    location_id        TEXT    NOT NULL,
    FOREIGN KEY (parent_router_id) REFERENCES routers(router_id),
    FOREIGN KEY (location_id) REFERENCES location(location_id)
);

CREATE TABLE IF NOT EXISTS switches (
    switch_id          TEXT    PRIMARY KEY NOT NULL,
    router_id          TEXT,
    switch_type        TEXT    NOT NULL,
    vendor             TEXT    NOT NULL,
    model              TEXT    NOT NULL,
    switch_ip_protocol TEXT    NOT NULL,
    switch_ip_address  TEXT    NOT NULL,
    location_id        TEXT    NOT NULL,
    FOREIGN KEY (router_id) REFERENCES routers(router_id),
    FOREIGN KEY (location_id) REFERENCES location(location_id)
);

CREATE TABLE IF NOT EXISTS networks (
    network_id       INTEGER PRIMARY KEY AUTOINCREMENT,
    switch_id        TEXT    NOT NULL,
    network_protocol TEXT    NOT NULL,
    network_address  TEXT    NOT NULL,
    network_name     TEXT    NOT NULL,
    network_cidr     INTEGER NOT NULL,
    FOREIGN KEY (switch_id) REFERENCES switches(switch_id)
);

-- Locations
INSERT INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
VALUES('b832ef4f-f894-4194-8feb-a99c2cd4be0c', 'Amos Ln', 'Tully', 'NY', 13159, 'United States', 42.797310, -76.130750);

INSERT INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
VALUES('b832ef4f-f894-4194-8feb-a99c2cd4be0a', 'Amos Ln', 'Tully', 'NY', 13159, 'United States', 42.797310, -76.130750);

INSERT INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
VALUES('b832ef4f-f894-4194-8feb-a99c2cd4be0b', 'Amos Ln', 'Tully', 'NY', 13159, 'United States', 42.797310, -76.130750);

INSERT INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
VALUES('b07f5187-2d82-4975-a14b-bdbad9a8ad46', '104 N Wolcott St', 'Casper', 'WY', 82601, 'United States', 42.850840, -106.324150);

INSERT INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb46', 'Amos Ln', 'Tully', 'NY', 13159, 'United States', 42.797310, -76.130750);

INSERT INTO location(location_id, address, city, state, zip_code, country, latitude, longitude)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb47', 'Amos Ln', 'Tully', 'NY', 13159, 'United States', 42.797310, -76.130750);

-- Core router (no parent)
INSERT INTO routers(router_id, parent_router_id, router_type, vendor, model, router_ip_protocol, router_ip_address, location_id)
VALUES('b832ef4f-f894-4194-8feb-a99c2cd4be0c', NULL, 'CORE', 'CISCO', 'XYZ0001', 'IPV4', '1.0.0.1', 'b832ef4f-f894-4194-8feb-a99c2cd4be0c');

-- Edge routers (children of the core router above)
INSERT INTO routers(router_id, parent_router_id, router_type, vendor, model, router_ip_protocol, router_ip_address, location_id)
VALUES('b832ef4f-f894-4194-8feb-a99c2cd4be0a', 'b832ef4f-f894-4194-8feb-a99c2cd4be0c',
       'EDGE', 'JUNIPER', 'XYZ0001', 'IPV4', '5.0.0.5', 'b832ef4f-f894-4194-8feb-a99c2cd4be0a');

INSERT INTO routers(router_id, parent_router_id, router_type, vendor, model, router_ip_protocol, router_ip_address, location_id)
VALUES('b832ef4f-f894-4194-8feb-a99c2cd4be0b', 'b832ef4f-f894-4194-8feb-a99c2cd4be0c',
       'EDGE', 'JUNIPER', 'XYZ0001', 'IPV4', '6.0.0.6', 'b832ef4f-f894-4194-8feb-a99c2cd4be0b');

INSERT INTO routers(router_id, parent_router_id, router_type, vendor, model, router_ip_protocol, router_ip_address, location_id)
VALUES('b07f5187-2d82-4975-a14b-bdbad9a8ad46', 'b832ef4f-f894-4194-8feb-a99c2cd4be0c',
       'EDGE', 'HP', 'XYZ0002', 'IPV4', '2.0.0.2', 'b07f5187-2d82-4975-a14b-bdbad9a8ad46');

-- Switches attached to edge router b07f5187
INSERT INTO switches(switch_id, router_id, switch_type, vendor, model, switch_ip_protocol, switch_ip_address, location_id)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb46', 'b07f5187-2d82-4975-a14b-bdbad9a8ad46',
       'LAYER 3', 'JUNIPER', 'XYZ0004', 'IPV4', '9.0.0.9', '922dbcd5-d071-41bd-920b-00f83eb4bb46');

INSERT INTO switches(switch_id, router_id, switch_type, vendor, model, switch_ip_protocol, switch_ip_address, location_id)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb47', 'b07f5187-2d82-4975-a14b-bdbad9a8ad46',
       'LAYER 3', 'CISCO', 'XYZ0002', 'IPV4', '10.0.0.10', '922dbcd5-d071-41bd-920b-00f83eb4bb47');

-- Networks attached to switch 922dbcd5-...-bb46
INSERT INTO networks(switch_id, network_protocol, network_address, network_name, network_cidr)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb46', 'IPV4', '10.0.0.0', 'HR', 8);

INSERT INTO networks(switch_id, network_protocol, network_address, network_name, network_cidr)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb46', 'IPV4', '20.0.0.0', 'Marketing', 8);

INSERT INTO networks(switch_id, network_protocol, network_address, network_name, network_cidr)
VALUES('922dbcd5-d071-41bd-920b-00f83eb4bb46', 'IPV4', '30.0.0.0', 'Engineering', 8);

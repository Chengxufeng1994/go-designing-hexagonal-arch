package sqlite

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "modernc.org/sqlite"
)

var (
	ErrSwitchNotFound = errors.New("switch not found")
	ErrRouterNotFound = errors.New("router not found")
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore() (*SQLiteStore, error) {
	return newSQLiteStore(sqliteDBPath())
}

func NewSQLiteStoreForPath(dbPath string) (*SQLiteStore, error) {
	return newSQLiteStore(dbPath)
}

func newSQLiteStore(dbPath string) (*SQLiteStore, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	store := &SQLiteStore{db: db}
	if err := store.setupSQLiteDatabase(); err != nil {
		return nil, err
	}

	return store, nil
}

func (s *SQLiteStore) setupSQLiteDatabase() error {
	return s.seedIfEmptyFromSQL()
}

func (s *SQLiteStore) seedIfEmptyFromSQL() error {
	var count int
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'routers'`,
	).Scan(&count); err != nil {
		return err
	}

	if count == 0 {
		return s.executeInventorySQL()
	}

	if err := s.db.QueryRow(`SELECT COUNT(*) FROM routers`).Scan(&count); err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	return s.executeInventorySQL()
}

func (s *SQLiteStore) executeInventorySQL() error {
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

		if _, err := s.db.Exec(trimmed); err != nil {
			return err
		}
	}

	return nil
}

func sqliteDBPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "..", "..", "..", "data", "sqlite.db")
}

func inventorySQLPath() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(
		filepath.Dir(filename),
		"..",
		"..",
		"..",
		"..",
		"..",
		"testdata",
		"inventory.sql",
	)
}

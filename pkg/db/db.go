package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type SchedulerDB struct {
	db *sql.DB
}

var ErrNoRows = sql.ErrNoRows

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX IF NOT EXISTS idx_date ON scheduler (date);
`

func Open(dbFile string) (*SchedulerDB, error) {

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &SchedulerDB{db: db}, nil
}

func (s *SchedulerDB) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

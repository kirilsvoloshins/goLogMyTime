package store

import (
	"database/sql"
	"goLogMyTime/common/globals"
	"goLogMyTime/utils"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

const FILE_PATH = globals.DATA_DIR + "db.db"

type DbStore struct {
	db *sql.DB
}

func InitDbStore(DROP_FIRST bool) (s *DbStore) {
	db, err := sql.Open("sqlite3", FILE_PATH)
	utils.AssertQuery(err, "failed to start sqlite")

	TaskDefsInit(db, DROP_FIRST)
	TaskRecsInit(db, DROP_FIRST)

	return &DbStore{
		db: db,
	}
}

func (s *DbStore) Close() error {
	return s.db.Close()
}

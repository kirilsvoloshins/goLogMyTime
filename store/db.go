package store

import (
	"database/sql"
	"errors"
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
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

	taskDefsInit(db, DROP_FIRST)
	taskRecsInit(db, DROP_FIRST)

	return &DbStore{
		db: db,
	}
}

func (s *DbStore) Close() error {
	return s.db.Close()
}

func taskDefsInit(db *sql.DB, DROP_FIRST bool) {
	var query string
	var err error

	// TODO: make this a launch flag
	if DROP_FIRST {
		query = `DROP TABLE IF EXISTS taskDefinitions`
		_, err = db.Exec(query)
		utils.AssertQuery(err, query)
	}

	query = `CREATE TABLE IF NOT EXISTS taskDefinitions (
				ticket TEXT PRIMARY KEY NOT NULL,
				title TEXT NOT NULL,
				isFavorite BOOLEAN NOT NULL DEFAULT FALSE,
				timestampOfLastActivity INTEGER NOT NULL DEFAULT 0
			);`
	_, err = db.Exec(query)
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskDefCreate(ticket string, title string) {
	query := `INSERT INTO taskDefinitions (ticket, title)
			  VALUES (?, ?);`

	_, err := s.db.Exec(query, ticket, title)
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskDefGetBox(ticket string) types.TaskDefBox {
	query := `SELECT title, isFavorite, timestampOfLastActivity
			  FROM taskDefinitions
			  WHERE ticket = ?;`

	taskDef := types.TaskDefinition{Ticket: ticket}

	err := s.db.QueryRow(query, ticket).Scan(
		&taskDef.Info,
		&taskDef.IsFavorite,
		&taskDef.TimestampOfLastActivity,
	)

	isPresent := !errors.Is(err, sql.ErrNoRows)

	return types.TaskDefBox{
		IsPresent: isPresent,
		IsNew:     !isPresent,
		Get: func() types.TaskDefinition {
			utils.Assert(isPresent, "must also be present")
			return taskDef
		},
	}
}

func (s *DbStore) TaskDefUpdateActivityTimestamp(ticket types.Ticket) {
	query := `UPDATE taskDefinitions
			  SET timestampOfLastActivity = ?
			  WHERE ticket = ?;`
	_, err := s.db.Exec(query, utils.GetTimestamp(), ticket)
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskDefToggleFavorite(ticket types.Ticket) {
	query := `UPDATE taskDefinitions
			  SET isFavorite = NOT isFavorite
			  WHERE ticket = ?;`
	_, err := s.db.Exec(query, ticket)
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskDefsGetRecent(taskActiveBox types.TaskActiveBox) types.TaskDefinitions {
	taskDefs := types.TaskDefinitions{}
	ticketActive := ""
	if taskActiveBox.IsActive {
		ticketActive = taskActiveBox.GetRecord().Ticket
	}

	query := `SELECT ticket, title, isFavorite, timestampOfLastActivity
			  FROM taskDefinitions
			  WHERE ticket != ?
			  ORDER BY timestampOfLastActivity DESC
			  LIMIT 8;`

	rows, err := s.db.Query(query, ticketActive)
	utils.AssertQuery(err, query)
	defer rows.Close()

	for rows.Next() {
		taskDef := types.TaskDefinition{}
		err := rows.Scan(&taskDef.Ticket, &taskDef.Info, &taskDef.IsFavorite, &taskDef.TimestampOfLastActivity)
		utils.AssertQuery(err, "rows.Next() on:"+query)

		taskDefs = append(taskDefs, taskDef)
	}

	utils.AssertQuery(rows.Err(), "rows.Err() on:"+query)

	return taskDefs
}

func (s *DbStore) TaskDefsGetFavorite() types.TaskDefinitions {
	taskDefs := types.TaskDefinitions{}

	query := `SELECT ticket, title, timestampOfLastActivity
			  FROM taskDefinitions
			  WHERE isFavorite = true
			  ORDER BY rowid ASC
			  LIMIT 8;`

	rows, err := s.db.Query(query)
	utils.AssertQuery(err, query)
	defer rows.Close()

	for rows.Next() {
		taskDef := types.TaskDefinition{IsFavorite: true}
		err := rows.Scan(&taskDef.Ticket, &taskDef.Info, &taskDef.TimestampOfLastActivity)
		utils.AssertQuery(err, "rows.Next() on:"+query)

		taskDefs = append(taskDefs, taskDef)
	}

	utils.AssertQuery(rows.Err(), "rows.Err() on:"+query)

	return taskDefs
}

func taskRecsInit(db *sql.DB, DROP_FIRST bool) {
	var query string
	var err error

	// TODO: make this a launch flag
	if DROP_FIRST {
		query = `DROP TABLE IF EXISTS taskRecords`
		_, err = db.Exec(query)
		utils.AssertQuery(err, query)
	}

	query = `CREATE TABLE IF NOT EXISTS taskRecords (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				date STRING NOT NULL,
				ticket TEXT NOT NULL,
				title TEXT NOT NULL,
				timestampOfStart INTEGER NOT NULL,
				isActive BOOLEAN NOT NULL,
				timestampOfEnd INTEGER DEFAULT 0
			);`
	_, err = db.Exec(query)
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskRecCreate(taskDef types.TaskDefinition) {
	query := `INSERT INTO taskRecords (date, ticket, title, timestampOfStart, isActive)
		      VALUES (?, ?, ?, ?, ?);`

	_, err := s.db.Exec(query, utils.TodaysString(), taskDef.Ticket, taskDef.Info, utils.GetTimestamp(), true)
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskRecsStop() {
	query := `UPDATE taskRecords
			  SET isActive = false, timestampOfEnd = ?
			  WHERE isActive = TRUE;`
	_, err := s.db.Exec(query, utils.GetTimestamp())
	utils.AssertQuery(err, query)
}

func (s *DbStore) TaskGetActiveBox() types.TaskActiveBox {
	query := `SELECT ticket, title, timestampOfStart
			  FROM taskRecords
			  WHERE isActive = true AND date = ?;`

	taskRecord := types.TaskRecord{
		IsActive:       true,
		TimestampOfEnd: 0,
	}
	err := s.db.QueryRow(query, utils.TodaysString()).Scan(
		&taskRecord.Ticket,
		&taskRecord.Description,
		&taskRecord.TimestampOfStart,
	)
	isPresent := !errors.Is(err, sql.ErrNoRows)

	if isPresent {
		return types.TaskActiveBox{
			IsActive: isPresent,
			GetRecord: func() types.TaskRecord {
				return taskRecord
			},
			GetDef: func() types.TaskDefinition {
				return s.TaskDefGetBox(taskRecord.Ticket).Get()
			},
		}
	}

	return types.TaskActiveBox{
		IsActive: isPresent,
		GetRecord: func() types.TaskRecord {
			utils.Assert(false, "no record there is")
			return types.TaskRecord{}
		},
		GetDef: func() types.TaskDefinition {
			utils.Assert(false, "no def there is")
			return types.TaskDefinition{}
		},
	}
}

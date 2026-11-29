package store

import (
	"database/sql"
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
	"goLogMyTime/utils"

	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

const FILE_PATH = globals.DATA_DIR + "db.db"

type DbStore struct {
	db *sql.DB
}

func InitDbStore() (s *DbStore) {
	var query string
	db, err := sql.Open("sqlite3", FILE_PATH)
	utils.AssertQuery(err == nil, "failed to start sqlite", err)

	query = `DROP TABLE taskDefinitions`
	_, err = db.Exec(query)
	utils.AssertQuery(err == nil, query, err)

	query = `DROP TABLE taskRecords`
	_, err = db.Exec(query)
	utils.AssertQuery(err == nil, query, err)

	query = `CREATE TABLE IF NOT EXISTS taskDefinitions (
				ticket TEXT PRIMARY KEY NOT NULL,
				title TEXT NOT NULL,
				isFavorite BOOLEAN NOT NULL DEFAULT FALSE,
				timestampOfLastActivity INTEGER NOT NULL DEFAULT 0
			);`
	_, err = db.Exec(query)
	utils.AssertQuery(err == nil, query, err)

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
	utils.AssertQuery(err == nil, query, err)

	return &DbStore{
		db: db,
	}
}

func (s *DbStore) ReadTaskDefMap() types.TaskDefinitionMap {
	query := "SELECT * FROM taskDefinitions"
	rows, err := s.db.Query(query)
	utils.AssertQuery(err == nil, query, err)

	taskDefMap := types.TaskDefinitionMap{}

	for rows.Next() {
		var id int
		var ticket, info string
		var isFavorite bool
		var lastActivity int64

		if err := rows.Scan(&id, &ticket, &info, &isFavorite, &lastActivity); err != nil {
			utils.Assert(false, "Failed to run: "+query)
		}

		taskDefMap[ticket] = types.TaskDefinition{
			Ticket:                  ticket,
			Info:                    info,
			IsFavorite:              isFavorite,
			TimestampOfLastActivity: lastActivity,
		}
	}

	if err := rows.Err(); err != nil {
		utils.Assert(false, "Error during iteration over result of: "+query)
	}

	return taskDefMap
}

func (s *DbStore) TaskDefCreate(ticket string, title string) {
	query := `INSERT INTO taskDefinitions (ticket, title)
			  VALUES (?, ?);`
	_, err := s.db.Exec(query, ticket, title)
	utils.AssertQuery(err == nil, query, err)
}

func (s *DbStore) TaskFavoriteToggle(ticket types.Ticket) {
	query := `UPDATE taskDefinitions
			  SET isFavorite = NOT isFavorite
			  WHERE ticket = ?;`
	_, err := s.db.Exec(query, ticket)
	utils.AssertQuery(err == nil, query, err)
}

func (s *DbStore) TasksStart(taskDef types.TaskDefinition) {
	dateString := utils.TodaysString()
	query := `INSERT INTO taskRecords (date, ticket, title, timestampOfStart, isActive)
		      VALUES (?, ?, ?, ?, ?);`
	_, err := s.db.Exec(query, dateString, taskDef.Ticket, taskDef.Info, utils.GetTimestamp(), true)
	utils.AssertQuery(err == nil, query, err)
}

func (s *DbStore) TasksStopAtDate(dateString string) {
	query := `UPDATE taskRecords SET isActive = false, timestampOfEnd = ? where isActive = TRUE and date = ?;`
	_, err := s.db.Exec(query, utils.GetTimestamp(), dateString)
	utils.AssertQuery(err == nil, query, err)
}

func (s *DbStore) UpdateLastActivityTimestamp(taskDefMap types.TaskDefinitionMap, ticket string) {
	query := `UPDATE taskDefinitions
			  SET timestampOfLastActivity = ?
			  WHERE ticket = ?;`
	_, err := s.db.Exec(query, utils.GetTimestamp(), ticket)
	utils.AssertQuery(err == nil, query, err)
}

// TODO: maybe more reporting can be moved here, so app stores less data?
func (s *DbStore) ReadTaskRecordsByDateMap() types.TaskRecordsByDateMap {
	return types.TaskRecordsByDateMap{}
	// TODO: finish...
	// query := "SELECT * FROM taskDefinitions;"
	// rows, err := s.db.Query(query)
	// utils.AssertQuery(err == nil, query, err)

	// taskDefMap := types.TaskDefinitionMap{}

	// for rows.Next() {
	// 	var id int
	// 	var ticket, info string
	// 	var isFavorite bool
	// 	var lastActivity int64

	// 	if err := rows.Scan(&id, &ticket, &info, &isFavorite, &lastActivity); err != nil {
	// 		utils.Assert(false, "Failed to run: "+query)
	// 	}

	// 	taskDefMap[ticket] = types.TaskDefinition{
	// 		Ticket:                  ticket,
	// 		Info:                    info,
	// 		IsFavorite:              isFavorite,
	// 		TimestampOfLastActivity: lastActivity,
	// 	}
	// }

	// if err := rows.Err(); err != nil {
	// 	utils.Assert(false, "Error during iteration over result of: "+query)
	// }

	// return taskDefMap

	// return types.TaskRecordsByDateMap{}
	// return s.File.ReadTaskRecordsByDateMap()
}

package store

import (
	"database/sql"
	"errors"
	"goLogMyTime/types"
	"goLogMyTime/utils"
)

func TaskDefsInit(db *sql.DB, DROP_FIRST bool) {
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

	isAbsent := errors.Is(err, sql.ErrNoRows)
	isPresent := err == nil

	return types.TaskDefBox{
		IsPresent: isPresent,
		IsNew:     isAbsent,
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

package store

import (
	"database/sql"
	"errors"
	"fmt"
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
	"goLogMyTime/utils"
	"time"
)

func TaskRecsInit(db *sql.DB, DROP_FIRST bool) {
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

func (s *DbStore) GetTaskActiveBox() types.TaskActiveBox {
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

	if errors.Is(err, sql.ErrNoRows) {
		return types.TaskActiveBox{
			IsActive: false,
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

	utils.AssertQuery(err, query)

	return types.TaskActiveBox{
		IsActive: true,
		GetRecord: func() types.TaskRecord {
			return taskRecord
		},
		GetDef: func() types.TaskDefinition {
			return s.TaskDefGetBox(taskRecord.Ticket).Get()
		},
	}
}

func (s *DbStore) GetTaskRecordsBox(dateOffset int) types.TaskRecordsBox {
	dateTodays := time.Now()
	dateWithOffset := dateTodays.AddDate(0, 0, dateOffset)
	dateWithOffsetStr := utils.DateToString(dateWithOffset)

	timeTableEntries := types.TimeTableEntries{}
	minutesTotal := 0

	query := `SELECT ticket, title,
			       SUM(
			           (CASE
			               WHEN timestampOfEnd > 0 THEN timestampOfEnd
			               ELSE ?
			            END - timestampOfStart) / 60000
			       ) AS minutes
				FROM taskRecords
				WHERE date = ?
				GROUP BY ticket
				ORDER BY minutes DESC, ticket ASC;`

	tst := time.Now().UnixMilli()
	rows, err := s.db.Query(query, tst, dateWithOffsetStr)
	hasRecords := err == nil

	if errors.Is(err, sql.ErrNoRows) {
		return types.TaskRecordsBox{
			HasRecords:          hasRecords,
			TimeTableEntries:    timeTableEntries,
			WorkTimeTotal:       "no time logged",
			DaysProgressNorm:    0,
			DaysProgressPercent: 0,
			Date:                dateWithOffset,
			DateString:          dateWithOffsetStr,
		}
	}

	utils.AssertQuery(err, query)
	defer rows.Close()

	for rows.Next() {
		entry := types.TimeTableEntry{}

		err := rows.Scan(&entry.Ticket, &entry.Info, &entry.MinutesTotal)
		utils.AssertQuery(err, "rows.Next() on:"+query)

		hours, minutes := utils.MinutesToHoursMinutes(entry.MinutesTotal)
		entry.Hours = hours
		entry.Minutes = minutes
		entry.TimeDiff = time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
		timeTableEntries = append(timeTableEntries, entry)

		minutesTotal += entry.MinutesTotal
	}

	utils.AssertQuery(rows.Err(), "rows.Err() on:"+query)

	hours, minutes := utils.MinutesToHoursMinutes(minutesTotal)
	workTimeTotal := fmt.Sprintf("total - %dh %02dmin", hours, minutes)

	daysProgress := float32(float32(minutesTotal) / globals.WORK_DAY_IN_MINUTES)

	return types.TaskRecordsBox{
		HasRecords:          hasRecords,
		TimeTableEntries:    timeTableEntries,
		WorkTimeTotal:       workTimeTotal,
		DaysProgressNorm:    daysProgress,
		DaysProgressPercent: int(daysProgress * 100),
		Date:                dateWithOffset,
		DateString:          dateWithOffsetStr,
	}
}

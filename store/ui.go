package store

import (
	"fmt"
	"goLogMyTime/common/colors"
	"goLogMyTime/common/globals"
	"goLogMyTime/common/styles"
	"goLogMyTime/types"
	"goLogMyTime/utils"
	"time"
)

type UiStore struct {
	RootStore              *RootStore
	ThemeIndex             int
	Style                  styles.Style
	FocusedZone            types.Zone
	InputTitle             string
	InputTicket            string
	TasksRecentCursor      int
	TasksFavoriteCursor    int
	TodaysDate             time.Time
	TodaysDateString       string
	TodaysProgress         float32
	TimeTableDateOffset    int
	TimeTableDate          time.Time
	TimeTableDateString    string
	TimeTableAlignmentMode bool
	TimeTable              *types.TimeTable
	TimeTableWorkTimeSum   string
}

func (s *UiStore) ChangeThemeIndex(next bool) {
	step := -1

	if next {
		step = 1
	}

	cursor := utils.ClampCursor(s.ThemeIndex+step, len(colors.Palettes))
	s.ThemeIndex = cursor
	s.Style = styles.GetStyle(s.ThemeIndex)
	s.RootStore.Storage.File.WriteSettings(types.Settings{
		ThemeIndex: cursor,
	})
}

func (s *UiStore) IncrementCursor(pCursor *int, numTasks int) bool {
	if numTasks == 0 {
		return false
	}

	next := utils.ClampCursor(*pCursor+1, numTasks)
	if next <= *pCursor {
		return false
	}

	*pCursor++
	return true
}

func (s *UiStore) DecrementCursor(pCursor *int, numTasks int) bool {
	if numTasks == 0 {
		return false
	}

	next := utils.ClampCursor(*pCursor-1, numTasks)
	if next >= *pCursor {
		return false
	}

	*pCursor--
	return true
}

func (s *UiStore) GetTodaysProgress() float32 {
	// todaysTimeTable := s.GetTimeTable(s.TodaysDate)
	var todaysTimeTable *types.TimeTable
	return s.getProgressFromTimetable(todaysTimeTable)
}

func (s *UiStore) getProgressFromTimetable(timetable *types.TimeTable) float32 {
	if timetable == nil {
		return 0
	}

	var workTimeMin int
	for _, entry := range *timetable {
		workTimeMin += entry.Minutes
	}

	return float32(float32(workTimeMin) / globals.WORK_DAY_IN_MINUTES)
}

func (s *UiStore) TimeTableToggleAlignmentMode() {
	s.TimeTableAlignmentMode = !s.TimeTableAlignmentMode
}

func (s *UiStore) TimeTableChangeDateOffset(increment bool) {
	if increment {
		s.TimeTableDateOffset++
	} else {
		s.TimeTableDateOffset--
	}

	s.TimeTableDate = s.TodaysDate.AddDate(0, 0, s.TimeTableDateOffset)
	s.TimeTableDateString = utils.DateToString(s.TimeTableDate)
	// s.TimeTable = s.GetTimeTable(s.TimeTableDate)
	s.TimeTableWorkTimeSum = s.GetTimetableWorkTimeSum()
}

// func (s *UiStore) GetTimeTable(date time.Time) *types.TimeTable {
// 	dateStr := utils.DateToString(date)
// 	allRecordsAtDate, dateHasRecords := s.RootStore.Task.TaskRecordsByDateMap[dateStr]
// 	if !dateHasRecords || len(allRecordsAtDate) == 0 {
// 		return nil
// 	}

// 	timeMap := types.TimeMap{}

// 	for _, taskRecord := range allRecordsAtDate {
// 		ticket := taskRecord.Ticket
// 		endTimestamp := taskRecord.TimestampOfEnd

// 		if taskRecord.TimestampOfEnd == 0 {
// 			endTimestamp = utils.GetTimestamp()
// 		}

// 		diffMs := int(endTimestamp - taskRecord.TimestampOfStart)

// 		_, present := timeMap[ticket]
// 		if !present {
// 			timeMap[ticket] = types.TimeMapEntry{
// 				Info:   taskRecord.Description,
// 				Ticket: ticket,
// 				Millis: diffMs,
// 			}
// 		} else {
// 			entry := timeMap[ticket]
// 			entry.Millis += diffMs
// 			timeMap[ticket] = entry
// 		}
// 	}

// 	var timetable types.TimeTable

// 	// TODO: better way of converting map to array
// 	for _, timeEntry := range timeMap {
// 		timetable = append(timetable, types.TimeTableEntry{
// 			Info:    timeEntry.Info,
// 			Ticket:  timeEntry.Ticket,
// 			Minutes: int(utils.MsToMinutes(timeEntry.Millis)),
// 		})
// 	}

// 	sort.Slice(timetable, func(i, j int) bool {
// 		if timetable[i].Minutes != timetable[j].Minutes {
// 			return timetable[i].Minutes > timetable[j].Minutes
// 		}
// 		return timetable[i].Ticket < timetable[j].Ticket
// 	})

// 	return &timetable
// }

func (s *UiStore) GetTimetableWorkTimeSum() string {
	timetable := s.TimeTable

	if timetable == nil {
		return "no work logged"
	}

	var workTimeMin int
	for _, entry := range *timetable {
		workTimeMin += entry.Minutes
	}

	hours, minutes := utils.MinutesToHoursMinutes(workTimeMin)
	return fmt.Sprintf("total - %dh %02dmin", hours, minutes)
}

func (s *UiStore) GetZone(next bool) types.Zone {
	if next {
		switch s.FocusedZone {
		case globals.InteractiveSections.NowDoing.Zone:
			return globals.InteractiveSections.TasksRecent.Zone
		case globals.InteractiveSections.TasksRecent.Zone:
			return globals.InteractiveSections.TasksFavorite.Zone
		case globals.InteractiveSections.TasksFavorite.Zone:
			return globals.InteractiveSections.TimeTable.Zone
		case globals.InteractiveSections.TimeTable.Zone:
			return globals.InteractiveSections.TimeTable.Zone
		}
	}

	switch s.FocusedZone {
	case globals.InteractiveSections.NowDoing.Zone:
		return globals.InteractiveSections.NowDoing.Zone
	case globals.InteractiveSections.TasksRecent.Zone:
		return globals.InteractiveSections.NowDoing.Zone
	case globals.InteractiveSections.TasksFavorite.Zone:
		return globals.InteractiveSections.TasksRecent.Zone
	case globals.InteractiveSections.TimeTable.Zone:
		return globals.InteractiveSections.TasksFavorite.Zone
	}

	return globals.InteractiveSections.NowDoing.Zone
}

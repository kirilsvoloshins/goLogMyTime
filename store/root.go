package store

import (
	"goLogMyTime/common/colors"
	"goLogMyTime/common/globals"
	"goLogMyTime/common/styles"
	"goLogMyTime/utils"
	"time"
)

type RootStore struct {
	Storage *StorageStore
	Task    *TaskStore
	Ui      *UiStore
}

func New() *RootStore {
	rootStore := &RootStore{}
	rootStore.Storage = InitStorageStore(rootStore, false)
	rootStore.Task = &TaskStore{
		RootStore: rootStore,
	}
	themeIndex := utils.ClampCursor(rootStore.Storage.ReadSettings().ThemeIndex, len(colors.Palettes))

	rootStore.Ui = &UiStore{
		RootStore:   rootStore,
		ThemeIndex:  themeIndex,
		FocusedZone: globals.ZoneUnfocused,
	}

	rootStore.Sync()
	return rootStore
}

func (s *RootStore) Sync() {
	s.Ui.TodaysDate = time.Now()
	s.Task.TaskDefinitionMap = s.Storage.ReadTaskDefMap()
	s.Task.TaskRecordsByDateMap = s.Storage.ReadTaskRecordsByDateMap()
	s.Task.TaskRecordActive = s.Task.GetTaskRecordActive()
	s.Task.TaskDefinitionActive = s.Task.GetTaskDefFromRecord(s.Task.TaskRecordActive)
	s.Task.TaskDefinitionsFavorite = s.Task.GetTaskDefsFavorite()
	s.Task.TaskDefinitionsRecent = s.Task.GetTaskDefsRecent()

	todaysDateString := utils.DateToString(s.Ui.TodaysDate)
	if todaysDateString != s.Ui.TodaysDateString {
		// FIXME: crashes the app at midnight
		// s.TasksStopAtDate(s.TodaysDateString)
		s.Ui.TodaysDateString = todaysDateString
	}

	s.Ui.TasksFavoriteCursor = utils.ClampCursor(s.Ui.TasksFavoriteCursor, len(s.Task.TaskDefinitionsFavorite))
	s.Ui.TasksRecentCursor = utils.ClampCursor(s.Ui.TasksRecentCursor, len(s.Task.TaskDefinitionsRecent))

	s.Ui.Style = styles.GetStyle(s.Ui.ThemeIndex)
	s.Ui.TimeTableDate = s.Ui.TodaysDate.AddDate(0, 0, s.Ui.TimeTableDateOffset)
	s.Ui.TimeTableDateString = utils.DateToString(s.Ui.TimeTableDate)
	s.Ui.TimeTable = s.Ui.GetTimeTable(s.Ui.TimeTableDate)
	s.Ui.TimeTableWorkTimeSum = s.Ui.GetTimetableWorkTimeSum()
	s.Ui.TodaysProgress = s.Ui.GetTodaysProgress()
}

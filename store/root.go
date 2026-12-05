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
	DROP_FIRST := false
	rootStore := &RootStore{}
	rootStore.Storage = InitStorageStore(rootStore, DROP_FIRST)
	rootStore.Task = &TaskStore{
		RootStore: rootStore,
	}
	themeIndex := utils.ClampCursor(rootStore.Storage.File.ReadSettings().ThemeIndex, len(colors.Palettes))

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
	s.Task.TaskActiveBox = s.Storage.DB.TaskGetActiveBox()
	s.Task.TaskDefsFavorite = s.Storage.DB.TaskDefsGetFavorite()
	s.Task.TaskDefsRecent = s.Storage.DB.TaskDefsGetRecent(s.Task.TaskActiveBox)

	todaysDateString := utils.DateToString(s.Ui.TodaysDate)
	if todaysDateString != s.Ui.TodaysDateString {
		// FIXME: crashes the app at midnight
		// s.TasksStop(s.TodaysDateString)
		s.Ui.TodaysDateString = todaysDateString
	}

	s.Ui.TasksFavoriteCursor = utils.ClampCursor(s.Ui.TasksFavoriteCursor, len(s.Task.TaskDefsFavorite))
	s.Ui.TasksRecentCursor = utils.ClampCursor(s.Ui.TasksRecentCursor, len(s.Task.TaskDefsRecent))

	s.Ui.Style = styles.GetStyle(s.Ui.ThemeIndex)
	s.Ui.TimeTableDate = s.Ui.TodaysDate.AddDate(0, 0, s.Ui.TimeTableDateOffset)
	s.Ui.TimeTableDateString = utils.DateToString(s.Ui.TimeTableDate)
	// s.Ui.TimeTable = s.Ui.GetTimeTable(s.Ui.TimeTableDate)
	s.Ui.TimeTableWorkTimeSum = s.Ui.GetTimetableWorkTimeSum()
	s.Ui.TodaysProgress = s.Ui.GetTodaysProgress()
}

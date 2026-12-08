package store

import (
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
	TodaysDate             time.Time
	TasksRecentCursor      int
	TasksFavoriteCursor    int
	TimeTableDateOffset    int
	TimeTableAlignmentMode bool
	TaskRecordsBox         types.TaskRecordsBox
	TaskRecordsBoxToday    types.TaskRecordsBox
	InputTitle             string
	InputTicket            string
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

func (s *UiStore) SetInputTitle(title string) {
	s.InputTitle = title
}

func (s *UiStore) SetInputTicket(ticket string) {
	s.InputTicket = ticket
}

func (s *UiStore) GetTaskInputBox() types.TaskInputBox {
	ticket := s.InputTicket
	title := s.InputTitle
	taskDefBox := s.RootStore.Storage.DB.TaskDefGetBox(ticket)
	isValidInput := utils.IsTaskValid(ticket, title)
	state := globals.TASK_INVALID

	if taskDefBox.IsPresent {
		s.SetInputTitle(taskDefBox.Get().Info)

		if s.RootStore.Task.IsTaskStarted(ticket) {
			state = globals.TASK_ACTIVE
		} else {
			state = globals.TASK_INACTIVE
		}
	} else if utils.IsTaskValid(ticket, s.InputTitle) && s.RootStore.Storage.DB.TaskDefGetBox(ticket).IsNew {
		state = globals.TASK_VALID_NEW
	}

	return types.TaskInputBox{
		IsPresent:     taskDefBox.IsPresent,
		IsValidAndNew: isValidInput && taskDefBox.IsNew,
		Ticket:        ticket,
		Title:         title,
		State:         state,
	}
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

// TODO: fix 100% being shown while bar is not filled yet...
func (s *UiStore) TimeTableToggleAlignmentMode() {
	s.TimeTableAlignmentMode = !s.TimeTableAlignmentMode
}

func (s *UiStore) TimeTableChangeDateOffset(increment bool) {
	if increment {
		s.TimeTableDateOffset++
	} else {
		s.TimeTableDateOffset--
	}

	s.RootStore.Sync()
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

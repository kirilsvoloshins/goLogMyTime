package store

import (
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
	"slices"
)

type TaskStore struct {
	RootStore        *RootStore
	TaskActiveBox    types.TaskActiveBox
	TaskDefsRecent   types.TaskDefinitions
	TaskDefsFavorite types.TaskDefinitions
}

func (s *TaskStore) TaskCreate(ticket string, title string) {
	s.RootStore.Storage.DB.TaskDefCreate(ticket, title)
}

func (s *TaskStore) TaskStart(ticket string) {
	s.RootStore.Storage.DB.TaskRecsStop()
	s.RootStore.Storage.DB.TaskRecCreate(
		s.RootStore.Storage.DB.TaskDefGetBox(ticket).Get(),
	)
	s.RootStore.Storage.DB.TaskDefUpdateActivityTimestamp(ticket)
	s.RootStore.Sync()
}

func (s *TaskStore) IsTaskStarted(ticket string) bool {
	return s.TaskActiveBox.IsActive &&
		ticket == s.TaskActiveBox.GetDef().Ticket
}

func (s *TaskStore) TaskToggleFavorite(ticket types.Ticket) {
	s.RootStore.Storage.DB.TaskDefToggleFavorite(ticket)
	s.RootStore.Sync()
}

func (s *TaskStore) IsTaskFavorite(ticket types.Ticket) bool {
	return slices.ContainsFunc(
		s.TaskDefsFavorite,
		func(d types.TaskDefinition) bool {
			return d.Ticket == ticket
		},
	)
}

func (s *TaskStore) TasksStop() {
	s.RootStore.Storage.DB.TaskRecsStop()
	s.RootStore.Sync()
}

// TODO: merge into 1 func
func (s *TaskStore) TaskToggleState(ticket string) types.TaskStateChange {
	if s.IsTaskStarted(ticket) {
		s.TasksStop()
		return globals.TASK_GOT_STOPPED
	}

	s.TaskStart(ticket)
	return globals.TASK_GOT_STARTED
}

func (s *TaskStore) TaskToggleStateIfValid() types.TaskStateChange {
	taskInputBox := s.RootStore.Ui.GetTaskInputBox()

	if taskInputBox.IsPresent {
		return s.TaskToggleState(taskInputBox.Ticket)
	}

	if taskInputBox.IsValidAndNew {
		s.TaskCreate(taskInputBox.Ticket, taskInputBox.Title)
		s.TaskStart(taskInputBox.Ticket)
		return globals.TASK_GOT_STARTED
	}

	return globals.TASK_NOTHING_HAPPENED
}

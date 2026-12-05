package store

import (
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
	"goLogMyTime/utils"
	"slices"
)

type TaskStore struct {
	RootStore        *RootStore
	TaskActiveBox    types.TaskActiveBox
	TaskDefsRecent   types.TaskDefinitions
	TaskDefsFavorite types.TaskDefinitions
}

func (s *TaskStore) IsTaskValidAndNew(ticket types.Ticket, title string) bool {
	if len(ticket) == 0 || len(title) == 0 {
		return false
	}

	return s.RootStore.Storage.DB.TaskDefGetBox(ticket).IsNew
}

func (s *TaskStore) TaskCreate(ticket string, title string) {
	isValidAndNew := s.IsTaskValidAndNew(ticket, title)
	utils.Assert(isValidAndNew, "New task must have valid and unique 'ticket'")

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

func (s *TaskStore) TaskToggleStateIfValid(ticket string, title string) types.TaskStateChange {
	taskDefBox := s.RootStore.Storage.DB.TaskDefGetBox(ticket)

	if taskDefBox.IsPresent {
		return s.TaskToggleState(taskDefBox.Get().Ticket)
	}

	if s.IsTaskValidAndNew(ticket, title) {
		s.TaskCreate(ticket, title)
		s.TaskStart(ticket)
		return globals.TASK_GOT_STARTED
	}

	return globals.TASK_NOTHING_HAPPENED
}

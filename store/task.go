package store

import (
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
	"goLogMyTime/utils"
)

type TaskStore struct {
	RootStore               *RootStore
	TaskDefinitionMap       types.TaskDefinitionMap
	TaskRecordsByDateMap    types.TaskRecordsByDateMap
	TaskRecordActive        *types.TaskRecord
	TaskDefinitionActive    *types.TaskDefinition
	TaskDefinitionsFavorite types.TaskDefinitions
	TaskDefinitionsRecent   types.TaskDefinitions
}

func (s *TaskStore) GetTaskRecordActive() *types.TaskRecord {
	tasksToday := s.TaskRecordsByDateMap[utils.TodaysString()]
	return utils.GetTaskRecordActive(&tasksToday)
}

func (s *TaskStore) GetTaskDefOrThrow(ticket types.Ticket) types.TaskDefinition {
	taskDef, exists := s.TaskDefinitionMap[ticket]
	utils.Assert(exists, "task does not exist")
	return taskDef
}

func (s *TaskStore) GetTaskDef(ticket types.Ticket) (types.TaskDefinition, bool) {
	taskDef, exists := s.TaskDefinitionMap[ticket]
	return taskDef, exists
}

func (s *TaskStore) GetTaskDefFromRecord(taskRecord *types.TaskRecord) *types.TaskDefinition {
	if taskRecord == nil {
		return nil
	}

	taskDef := s.GetTaskDefOrThrow(taskRecord.Ticket)
	return &taskDef
}

func (s *TaskStore) GetTaskDefsFavorite() types.TaskDefinitions {
	return utils.MapPointerToArrayFavorite(&s.TaskDefinitionMap)
}

func (s *TaskStore) GetTaskDefsRecent() types.TaskDefinitions {
	taskDefsRecent := utils.MapPointerToArrayRecent(&s.TaskDefinitionMap)
	if s.TaskRecordActive == nil {
		return taskDefsRecent
	}

	var taskDefs types.TaskDefinitions
	taskDefActive := s.GetTaskDefOrThrow(s.TaskRecordActive.Ticket)
	for _, taskDef := range taskDefsRecent {
		if taskDef.Ticket != taskDefActive.Ticket {
			taskDefs = append(taskDefs, taskDef)
		}
	}
	return taskDefs
}

func (s *TaskStore) IsTaskValidAndNew(ticket types.Ticket, title string) bool {
	if len(ticket) == 0 || len(title) == 0 {
		return false
	}

	_, exists := s.GetTaskDef(ticket)
	return !exists
}

func (s *TaskStore) IsTaskStarted(ticket string) bool {
	if s.TaskRecordActive == nil {
		return false
	}

	return ticket == s.TaskRecordActive.Ticket
}

func (s *TaskStore) IsTaskFavorite(ticket types.Ticket) bool {
	return s.GetTaskDefOrThrow(ticket).IsFavorite
}

func (s *TaskStore) TaskCreate(ticket string, title string) {
	isValidAndNew := s.IsTaskValidAndNew(ticket, title)
	utils.Assert(isValidAndNew, "New task must have valid and unique 'ticket'")

	s.RootStore.Storage.TaskDefCreate(ticket, title)
}

func (s *TaskStore) TaskStart(ticket string) {
	s.TasksStopAtDate(utils.TodaysString())
	s.RootStore.Storage.TaskStart(s.GetTaskDefOrThrow(ticket))
	s.RootStore.Sync()
}

func (s *TaskStore) TasksStopAtDate(dateString string) {
	s.RootStore.Storage.TasksStopAtDate(dateString)
	s.RootStore.Sync()
}

func (s *TaskStore) TaskToggleState(ticket string) types.TaskStateChange {
	if s.IsTaskStarted(ticket) {
		s.TasksStopAtDate(utils.TodaysString())
		return globals.TASK_GOT_STOPPED
	}

	s.TaskStart(ticket)
	return globals.TASK_GOT_STARTED
}

func (s *TaskStore) TaskToggleStateIfValid(ticket string, title string) types.TaskStateChange {
	taskDef, exists := s.GetTaskDef(ticket)
	if exists {
		return s.TaskToggleState(taskDef.Ticket)
	}

	if s.IsTaskValidAndNew(ticket, title) {
		s.TaskCreate(ticket, title)
		s.TaskStart(ticket)
		return globals.TASK_GOT_STARTED
	}

	return globals.TASK_NOTHING_HAPPENED
}

func (s *TaskStore) TaskToggleFavorite(ticket types.Ticket) {
	s.RootStore.Storage.TaskFavoriteToggle(ticket)
	s.RootStore.Sync()
}

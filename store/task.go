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

func (s *TaskStore) DoesTaskExist(ticket types.Ticket) (*types.TaskDefinition, bool) {
	if len(ticket) == 0 {
		return nil, false
	}

	taskDef, exists := s.GetTaskDefinition(ticket)
	return &taskDef, exists
}

func (s *TaskStore) GetTaskDefinition(ticket types.Ticket) (types.TaskDefinition, bool) {
	taskDef, exists := s.TaskDefinitionMap[ticket]
	return taskDef, exists
}

func (s *TaskStore) GetTaskDefinitionFromRecord(taskRecord *types.TaskRecord) *types.TaskDefinition {
	if taskRecord == nil {
		return nil
	}

	taskDef, _ := s.GetTaskDefinition(taskRecord.Ticket)
	return &taskDef
}

func (s *TaskStore) IsTaskValidAndNew(ticket types.Ticket, title string) bool {
	if len(ticket) == 0 || len(title) == 0 {
		return false
	}

	_, exists := s.DoesTaskExist(ticket)
	return !exists
}

func (s *TaskStore) IsTaskStarted(ticket string) bool {
	if s.TaskRecordActive == nil {
		return false
	}

	return ticket == s.TaskRecordActive.Ticket
}

func (s *TaskStore) TaskCreateAndStart(ticket string, title string) {
	utils.Assert(s.IsTaskValidAndNew(ticket, title), "New task must have valid and unique 'ticket'")

	s.TaskDefinitionMap[ticket] = types.TaskDefinition{
		Ticket:                  ticket,
		Info:                    title,
		IsFavorite:              false,
		TimestampOfLastActivity: 0,
	}
	s.RootStore.Storage.WriteTaskDefinitionMap(s.TaskDefinitionMap)

	s.TaskStart(ticket)
}

func (s *TaskStore) TaskToggle(ticket string) types.TaskStateChange {
	if s.IsTaskStarted(ticket) {
		s.TasksStopAtDate(utils.TodaysString())
		return globals.TASK_GOT_STOPPED
	}

	s.TaskStart(ticket)
	return globals.TASK_GOT_STARTED
}

func (s *TaskStore) TaskToggleIfValid(ticket string, title string) types.TaskStateChange {
	taskDef, exists := s.GetTaskDefinition(ticket)
	if exists {
		return s.TaskToggle(taskDef.Ticket)
	}

	if s.IsTaskValidAndNew(ticket, title) {
		s.TaskCreateAndStart(ticket, title)
		return globals.TASK_GOT_STARTED
	}

	return globals.TASK_NOTHING_HAPPENED
}

func (s *TaskStore) TaskStart(ticket string) {
	todaysString := utils.TodaysString()
	s.TasksStopAtDate(todaysString)

	var taskRecordsAtDate, ok = s.TaskRecordsByDateMap[todaysString]
	if !ok {
		// TODO: find a better way :)
		s.TaskRecordsByDateMap[todaysString] = []types.TaskRecord{}
		taskRecordsAtDate, ok = s.TaskRecordsByDateMap[todaysString]
		utils.Assert(ok, "come on, should have worked now")
	}

	taskDefinition, ok := s.GetTaskDefinition(ticket)
	utils.Assert(ok, "missing task def")

	s.TaskRecordsByDateMap[todaysString] = append(
		taskRecordsAtDate,
		types.TaskRecord{
			Ticket:           taskDefinition.Ticket,
			Description:      taskDefinition.Info,
			TimestampOfStart: utils.GetTimestamp(),
			IsActive:         true,
			TimestampOfEnd:   0,
		},
	)

	s.RootStore.Storage.WriteTaskRecordsByDateMap(s.TaskRecordsByDateMap)
	s.RootStore.Storage.WriteTimestampOfLastActivity(s.TaskDefinitionMap, ticket)

	s.RootStore.Sync()
}

func (s *TaskStore) TasksStopAtDate(dateString string) {
	taskRecordsAtDate, ok := s.TaskRecordsByDateMap[dateString]
	if !ok {
		return
	}

	// TODO: make a util for stopping a record...
	for i := range taskRecordsAtDate {
		if taskRecordsAtDate[i].IsActive {
			taskRecordsAtDate[i].IsActive = false
			taskRecordsAtDate[i].TimestampOfEnd = utils.GetTimestamp()
			taskDefinition, ok := s.TaskDefinitionMap[taskRecordsAtDate[i].Ticket]
			utils.Assert(ok, "failed to map task record to its definition")

			s.RootStore.Storage.WriteTimestampOfLastActivity(s.TaskDefinitionMap, taskDefinition.Ticket)
		}
	}

	s.RootStore.Storage.WriteTaskRecordsByDateMap(s.TaskRecordsByDateMap)

	s.RootStore.Sync()
}

func (s *TaskStore) IsTaskFavorite(ticket types.Ticket) bool {
	taskDef, exists := s.GetTaskDefinition(ticket)
	return exists && taskDef.IsFavorite
}

func (s *TaskStore) TaskFavoriteToggle(ticket types.Ticket) {
	taskDef, exists := s.GetTaskDefinition(ticket)
	utils.Assert(exists, "does not exist")
	taskDef.IsFavorite = !taskDef.IsFavorite
	s.TaskDefinitionMap[ticket] = taskDef
	s.RootStore.Storage.WriteTaskDefinitionMap(s.TaskDefinitionMap)
	s.RootStore.Sync()
}

// Sync time only below
func (s *TaskStore) GetTaskDefinitionsFavorite() types.TaskDefinitions {
	return utils.MapPointerToArrayFavorite(&s.TaskDefinitionMap)
}

func (s *TaskStore) GetTaskDefinitionsRecent() types.TaskDefinitions {
	taskDefsRecent := utils.MapPointerToArrayRecent(&s.TaskDefinitionMap)
	if s.TaskRecordActive == nil {
		return taskDefsRecent
	}

	var taskDefs types.TaskDefinitions
	taskDefActive, exists := s.GetTaskDefinition(s.TaskRecordActive.Ticket)
	for _, taskDef := range taskDefsRecent {
		if !exists || taskDef.Ticket != taskDefActive.Ticket {
			taskDefs = append(taskDefs, taskDef)
		}
	}
	return taskDefs
}

func (s *TaskStore) GetTaskRecordActive() *types.TaskRecord {
	tasksToday := s.TaskRecordsByDateMap[utils.TodaysString()]
	return utils.GetTaskRecordActive(&tasksToday)
}

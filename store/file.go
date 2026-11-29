package store

import (
	"encoding/json"
	"errors"
	"goLogMyTime/common/globals"
	"goLogMyTime/types"
	"goLogMyTime/utils"
	"io/fs"
	"os"
)

const TASK_DEFINITIONS_PATH = globals.DATA_DIR + "taskDefinitions.json"
const TASK_RECORDS_PATH = globals.DATA_DIR + "taskRecords.json"
const SETTINGS_PATH = globals.DATA_DIR + "settings.json"
const READ_FAILED = "> read file failed"
const WRITE_FAILED = "> write file failed"
const CREATE_FAILED = "> create file failed"
const MARSHAL_FAILED = "> marshal failed"
const UNMARSHAL_FAILED = "> unmarshal failed"

type FileStore struct {
	RootStore *RootStore
}

func InitFileStore(rootStore *RootStore) *FileStore {
	_, err := os.ReadDir(globals.DATA_DIR)
	utils.Assert(err == nil, "you have to manually create a './data' directory inside the project")

	createTasksFileIfMissing(TASK_DEFINITIONS_PATH)
	createTasksFileIfMissing(TASK_RECORDS_PATH)
	createSettingsFileIfMissing()

	return &FileStore{
		RootStore: rootStore,
	}
}

func (s *FileStore) WriteTaskDefMap(taskDefinitionMap types.TaskDefinitionMap) {
	formatted, err := json.MarshalIndent(taskDefinitionMap, "", " ")
	utils.Assert(err == nil, "WriteTaskDefMap"+MARSHAL_FAILED)

	err = os.WriteFile(TASK_DEFINITIONS_PATH, formatted, globals.READ_WRITE_PERM)
	utils.Assert(err == nil, "WriteTaskDefMap"+WRITE_FAILED)
}

func (s *FileStore) ReadTaskDefOrThrow(taskDefMap types.TaskDefinitionMap, ticket string) types.TaskDefinition {
	record, ok := taskDefMap[ticket]
	utils.Assert(ok, "Task definition missing for "+ticket)

	return record
}

func (s *FileStore) ReadTaskDefMap() types.TaskDefinitionMap {
	bytes, err := os.ReadFile(TASK_DEFINITIONS_PATH)
	utils.Assert(err == nil, "ReadTaskDefMap"+READ_FAILED)

	var taskDefMap types.TaskDefinitionMap
	err = json.Unmarshal(bytes, &taskDefMap)
	utils.Assert(err == nil, "ReadTaskDefMap"+UNMARSHAL_FAILED)

	return taskDefMap
}

func (s *FileStore) TaskDefCreate(ticket string, title string) {
	taskDefMap := s.RootStore.Task.TaskDefinitionMap
	taskDefMap[ticket] = types.TaskDefinition{
		Ticket:                  ticket,
		Info:                    title,
		IsFavorite:              false,
		TimestampOfLastActivity: 0,
	}
	s.WriteTaskDefMap(taskDefMap)
}

func (s *FileStore) TaskStart(taskDef types.TaskDefinition) {
	dateString := utils.TodaysString()

	var taskRecordsAtDate, dayExists = s.RootStore.Task.TaskRecordsByDateMap[dateString]
	if !dayExists {
		taskRecordsAtDate = []types.TaskRecord{}
	}

	s.RootStore.Task.TaskRecordsByDateMap[dateString] = append(
		taskRecordsAtDate,
		types.TaskRecord{
			Ticket:           taskDef.Ticket,
			Description:      taskDef.Info,
			TimestampOfStart: utils.GetTimestamp(),
			IsActive:         true,
			TimestampOfEnd:   0,
		},
	)

	s.writeTaskRecordsByDateMap(s.RootStore.Task.TaskRecordsByDateMap)
	s.UpdateLastActivityTimestamp(s.RootStore.Task.TaskDefinitionMap, taskDef.Ticket)
}

func (s *FileStore) TasksStopAtDate(dateString string) {
	taskRecordsAtDate, dateHasTasks := s.RootStore.Task.TaskRecordsByDateMap[dateString]
	if !dateHasTasks {
		return
	}

	// TODO: make a util for stopping a record...
	for i := range taskRecordsAtDate {
		if taskRecordsAtDate[i].IsActive {
			taskRecordsAtDate[i].IsActive = false
			taskRecordsAtDate[i].TimestampOfEnd = utils.GetTimestamp()
			ticket := taskRecordsAtDate[i].Ticket
			taskDef, ok := s.RootStore.Task.TaskDefinitionMap[ticket]
			utils.Assert(ok, "failed to map task record to its definition")

			s.UpdateLastActivityTimestamp(s.RootStore.Task.TaskDefinitionMap, taskDef.Ticket)
		}
	}

	s.writeTaskRecordsByDateMap(s.RootStore.Task.TaskRecordsByDateMap)
}

func (s *FileStore) TaskFavoriteToggle(ticket types.Ticket) {
	taskDefMap := s.RootStore.Task.TaskDefinitionMap
	taskDef := s.RootStore.Task.GetTaskDefOrThrow(ticket)
	taskDef.IsFavorite = !taskDef.IsFavorite
	taskDefMap[ticket] = taskDef
	s.WriteTaskDefMap(taskDefMap)
}

func (s *FileStore) UpdateLastActivityTimestamp(taskDefMap types.TaskDefinitionMap, ticket string) {
	taskDef := s.ReadTaskDefOrThrow(taskDefMap, ticket)
	taskDef.TimestampOfLastActivity = utils.GetTimestamp()
	taskDefMap[ticket] = taskDef
	s.WriteTaskDefMap(taskDefMap)
}

func (s *FileStore) ReadTaskRecordsByDateMap() types.TaskRecordsByDateMap {
	bytes, err := os.ReadFile(TASK_RECORDS_PATH)
	utils.Assert(err == nil, "ReadTaskRecordsByDateMap"+READ_FAILED)

	var taskRecordsByDateMap types.TaskRecordsByDateMap
	err = json.Unmarshal(bytes, &taskRecordsByDateMap)
	utils.Assert(err == nil, "ReadTaskRecordsByDateMap"+UNMARSHAL_FAILED)

	return taskRecordsByDateMap
}

func (s *FileStore) writeTaskRecordsByDateMap(taskRecordsByDateMap types.TaskRecordsByDateMap) {
	formatted, err := json.MarshalIndent(taskRecordsByDateMap, "", " ")
	utils.Assert(err == nil, "WriteTaskRecordsByDateMap"+MARSHAL_FAILED)

	err = os.WriteFile(TASK_RECORDS_PATH, formatted, globals.READ_WRITE_PERM)
	utils.Assert(err == nil, "WriteTaskRecordsByDateMap"+WRITE_FAILED)
}

func (s *FileStore) ReadSettings() *types.Settings {
	bytes, err := os.ReadFile(SETTINGS_PATH)
	utils.Assert(err == nil, "ReadSettings"+READ_FAILED)

	var settings types.Settings
	err = json.Unmarshal(bytes, &settings)
	utils.Assert(err == nil, "ReadSettings"+UNMARSHAL_FAILED)

	return &settings
}

func (s *FileStore) WriteSettings(settings types.Settings) {
	marshalled, err := json.MarshalIndent(settings, "", " ")
	utils.Assert(err == nil, "WriteSettings"+MARSHAL_FAILED)

	err = os.WriteFile(SETTINGS_PATH, marshalled, globals.READ_WRITE_PERM)
	utils.Assert(err == nil, "WriteSettings"+WRITE_FAILED)
}

func createTasksFileIfMissing(path string) {
	_, err := os.ReadFile(path)

	if errors.Is(err, fs.ErrNotExist) {
		content := []byte("{}")
		err := os.WriteFile(path, content, globals.READ_WRITE_PERM)
		utils.Assert(err == nil, CREATE_FAILED)
		return
	}

	utils.Assert(err == nil, READ_FAILED)
}

func createSettingsFileIfMissing() {
	_, err := os.ReadFile(SETTINGS_PATH)

	if errors.Is(err, fs.ErrNotExist) {
		content, err := json.MarshalIndent(
			types.Settings{
				ThemeIndex: 0,
			},
			"",
			" ",
		)
		utils.Assert(err == nil, "createSettingsFileIfMissing"+MARSHAL_FAILED)

		err = os.WriteFile(SETTINGS_PATH, content, globals.READ_WRITE_PERM)
		utils.Assert(err == nil, "createSettingsFileIfMissing"+CREATE_FAILED)
	}
}

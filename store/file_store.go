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

type FileStore struct{}

func InitFileStore() *FileStore {
	_, err := os.ReadDir(globals.DATA_DIR)
	utils.Assert(err == nil, "you have to manually create a './data' directory inside the project")

	createTasksFileIfMissing(TASK_DEFINITIONS_PATH)
	createTasksFileIfMissing(TASK_RECORDS_PATH)
	createSettingsFileIfMissing()

	return &FileStore{}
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

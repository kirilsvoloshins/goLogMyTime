package store

import (
	"goLogMyTime/types"
)

type StorageStore struct {
	UseDB     bool
	RootStore *RootStore
	File      *FileStore
	DB        *DbStore
}

func InitStorageStore(rootStore *RootStore, useDB bool) *StorageStore {
	var dbStore *DbStore = nil

	if useDB {
		dbStore = InitDbStore()
	}

	return &StorageStore{
		UseDB:     useDB,
		RootStore: rootStore,
		File:      InitFileStore(rootStore),
		DB:        dbStore,
	}
}

func (s *StorageStore) ReadSettings() *types.Settings {
	return s.File.ReadSettings()
}

func (s *StorageStore) WriteSettings(settings types.Settings) {
	s.File.WriteSettings(settings)
}

func (s *StorageStore) ReadTaskDefMap() types.TaskDefinitionMap {
	if s.UseDB {
		return s.DB.ReadTaskDefMap()
	}

	return s.File.ReadTaskDefMap()
}

func (s *StorageStore) TaskDefCreate(ticket string, title string) {
	if s.UseDB {
		s.DB.TaskDefCreate(ticket, title)
		return
	}

	s.File.TaskDefCreate(ticket, title)
}

func (s *StorageStore) TasksStopAtDate(dateString string) {
	if s.UseDB {
		s.DB.TasksStopAtDate(dateString)
		return
	}

	s.File.TasksStopAtDate(dateString)
}

func (s *StorageStore) TaskFavoriteToggle(ticket types.Ticket) {
	if s.UseDB {
		s.DB.TaskFavoriteToggle(ticket)
		return
	}

	s.File.TaskFavoriteToggle(ticket)
}

func (s *StorageStore) UpdateLastActivityTimestamp(taskDefinitionMap types.TaskDefinitionMap, ticket string) {
	if s.UseDB {
		s.DB.UpdateLastActivityTimestamp(taskDefinitionMap, ticket)
	}

	s.File.UpdateLastActivityTimestamp(taskDefinitionMap, ticket)
}

func (s *StorageStore) ReadTaskRecordsByDateMap() types.TaskRecordsByDateMap {
	if s.UseDB {
		return s.DB.ReadTaskRecordsByDateMap()
	}

	return s.File.ReadTaskRecordsByDateMap()
}

func (s *StorageStore) TaskStart(taskDef types.TaskDefinition) {
	if s.UseDB {
		s.DB.TasksStart(taskDef)
		return
	}

	s.File.TaskStart(taskDef)
}

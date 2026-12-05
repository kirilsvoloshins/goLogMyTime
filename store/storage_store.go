package store

type StorageStore struct {
	RootStore *RootStore
	File      *FileStore
	DB        *DbStore
}

func InitStorageStore(rootStore *RootStore, DROP_FIRST bool) *StorageStore {
	return &StorageStore{
		File: InitFileStore(),
		DB:   InitDbStore(DROP_FIRST),
	}
}

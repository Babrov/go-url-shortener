package main

type Storage struct {
}

type StorageConfig struct {
}

func (storage *Storage) Save() {

}

func InitiateStorage(config *StorageConfig) *Storage {
	return &Storage{}
}

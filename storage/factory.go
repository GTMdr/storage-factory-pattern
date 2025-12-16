package storage

import "fmt"

func NewStorage(storageType string) (Storage, error) {
    switch storageType {
    case "memory":
        return NewMemoryStorage(), nil
    case "postgres":
        return NewPostgresStorage("postgres://localhost/test"), nil
    default:
        return nil, fmt.Errorf("unknown storage type: %s", storageType)
    }
}

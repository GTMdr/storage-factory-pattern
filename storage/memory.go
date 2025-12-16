package storage

import "fmt"

type MemoryStorage struct {
    data map[string]string
}

func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{
        data: make(map[string]string),
    }
}

func (ms *MemoryStorage) Save(key string, value string) error {
    ms.data[key] = value
    fmt.Printf("[MEMORY] Saved key=%s value=%s\n", key, value)
    return nil
}

func (ms *MemoryStorage) Get(key string) (string, error) {
    value, ok := ms.data[key]
    if !ok {
        fmt.Printf("[MEMORY] Key %s not found\n", key)
        return "", fmt.Errorf("key not found")
    }
    fmt.Printf("[MEMORY] Retrieved key=%s\n", key)
    return value, nil
}

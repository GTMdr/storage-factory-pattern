package storage

import "fmt"

type PostgresStorage struct {
    connString string
}

func NewPostgresStorage(connString string) *PostgresStorage {
    return &PostgresStorage{
        connString: connString,
    }
}

func (ps *PostgresStorage) Save(key string, value string) error {
    fmt.Printf("[POSTGRES] INSERT INTO storage (key, value) VALUES ('%s', '%s')\n", key, value)
    return nil
}

func (ps *PostgresStorage) Get(key string) (string, error) {
    fmt.Printf("[POSTGRES] SELECT * FROM storage WHERE key = '%s'\n", key)
    return "mock_value", nil
}

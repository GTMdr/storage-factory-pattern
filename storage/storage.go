package storage

type Storage interface {
	Save(key string, value string) error
	Get(key string) (string, error)
}

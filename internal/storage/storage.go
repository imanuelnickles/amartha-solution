package storage

type storage struct {
}

type Storage interface {
	// TODO : implement storage related APIs here
}

func NewStorage() Storage {
	return &storage{}
}

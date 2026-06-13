// Package store - will store all the to dos and have methods to retrieve them
package store

type Store struct {
	db map[int]Todo
}

func NewStore() *Store {
	db := map[int]Todo{}

	return &Store{
		db: db,
	}
}

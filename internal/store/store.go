// a temporary object store in luie of a database

package store

import "github.com/RicLMCR/bookservice/graph/model"

type Store struct {
	Users  map[string]*model.User
	Books  map[string]*model.Book
	Shares map[string][]string
}

func New() *Store {
	return &Store{
		Users: map[string]*model.User{
			"1": {ID: "1", Name: "Alice"},
			"2": {ID: "2", Name: "Bob"},
		},
		Books: map[string]*model.Book{
			"b1": {ID: "b1", Title: "Dune", Author: "Frank Herbert", OwnerID: "1"},
			"b2": {ID: "b2", Title: "1984", Author: "George Orwell", OwnerID: "1"},
		},
		Shares: map[string][]string{},
	}
}

func (s *Store) GetUser(id string) (*model.User, bool) {
	u, ok := s.Users[id]
	return u, ok
}

func (s *Store) GetBook(id string) (*model.Book, bool) {
	b, ok := s.Books[id]
	return b, ok
}

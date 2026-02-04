package service

import (
	"errors"

	"github.com/JorgeFi18/books-api-go/internal/model"
	"github.com/JorgeFi18/books-api-go/internal/store"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{
		store: s,
	}
}

func (s *Service) validateBook(book *model.Book) error {
	if book.Title == "" {
		return errors.New("Title is required")
	}

	if book.Author == "" {
		return errors.New("Author is required")
	}

	return nil
}

func (s *Service) GetAllBooks() ([]*model.Book, error) {
	return s.store.GetAll()
}

func (s *Service) GetBookByID(id int) (*model.Book, error) {
	return s.store.GetByID(id)
}

func (s *Service) CreateBook(book *model.Book) (*model.Book, error) {
	err := s.validateBook(book)

	if err != nil {
		return nil, err
	}

	return s.store.Create(book)
}

func (s *Service) UpdateBook(id int, book model.Book) (*model.Book, error) {
	err := s.validateBook(&book)

	if err != nil {
		return nil, err
	}

	return s.store.Update(id, &book)
}

func (s *Service) DeleteBook(id int) error {
	return s.store.Delete(id)
}

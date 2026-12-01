package api

import (
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"gobook/internal/models"
)

type bookInput struct {
	GenreID     uint   `json:"genre_id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	Description string `json:"description"`
	PublishedOn string `json:"published_on"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
}

func (s *Server) listBooks(w http.ResponseWriter, r *http.Request) {
	query := s.db.Model(&models.Book{}).Preload("Genre")

	if raw := r.URL.Query().Get("genre_id"); raw != "" {
		if genreID, err := strconv.Atoi(raw); err == nil && genreID > 0 {
			query = query.Where("genre_id = ?", genreID)
		}
	}

	switch r.URL.Query().Get("sort") {
	case "price_asc":
		query = query.Order("price ASC")
	case "price_desc":
		query = query.Order("price DESC")
	case "new":
		query = query.Order("id DESC")
	default:
		query = query.Order("title ASC")
	}

	books := []models.Book{}
	if err := query.Find(&books).Error; err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, books)
}

func (s *Server) getBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	var book models.Book
	if err := s.db.Preload("Genre").First(&book, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "Книга не найдена")
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (s *Server) createBook(w http.ResponseWriter, r *http.Request) {
	var in bookInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if !s.validateBook(w, &in) {
		return
	}

	book := models.Book{
		GenreID:     in.GenreID,
		Title:       in.Title,
		Author:      in.Author,
		Description: in.Description,
		PublishedOn: in.PublishedOn,
		Price:       in.Price,
		Stock:       in.Stock,
	}
	if err := s.db.Create(&book).Error; err != nil {
		s.internal(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, s.bookWithGenre(book.ID))
}

func (s *Server) updateBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	var book models.Book
	if err := s.db.First(&book, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "Книга не найдена")
		return
	}

	var in bookInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if !s.validateBook(w, &in) {
		return
	}

	book.GenreID = in.GenreID
	book.Title = in.Title
	book.Author = in.Author
	book.Description = in.Description
	book.PublishedOn = in.PublishedOn
	book.Price = in.Price
	book.Stock = in.Stock
	if err := s.db.Save(&book).Error; err != nil {
		s.internal(w, err)
		return
	}

	writeJSON(w, http.StatusOK, s.bookWithGenre(book.ID))
}

func (s *Server) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("book_id = ?", id).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Book{}, id).Error
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) validateBook(w http.ResponseWriter, in *bookInput) bool {
	in.Title = strings.TrimSpace(in.Title)
	in.Author = strings.TrimSpace(in.Author)
	in.Description = strings.TrimSpace(in.Description)
	in.PublishedOn = strings.TrimSpace(in.PublishedOn)

	if in.Title == "" || in.Author == "" {
		writeError(w, http.StatusBadRequest, "Укажите название и автора")
		return false
	}
	if in.Price < 0 || in.Stock < 0 {
		writeError(w, http.StatusBadRequest, "Цена и остаток не могут быть отрицательными")
		return false
	}
	if in.GenreID == 0 {
		writeError(w, http.StatusBadRequest, "Выберите жанр")
		return false
	}

	var genre models.Genre
	if err := s.db.First(&genre, in.GenreID).Error; err != nil {
		writeError(w, http.StatusBadRequest, "Жанр не найден")
		return false
	}
	return true
}

func (s *Server) bookWithGenre(id uint) models.Book {
	var book models.Book
	s.db.Preload("Genre").First(&book, id)
	return book
}

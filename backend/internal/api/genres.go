package api

import (
	"errors"
	"net/http"
	"strings"

	"gorm.io/gorm"

	"gobook/internal/models"
)

type genreInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) listGenres(w http.ResponseWriter, r *http.Request) {
	genres := []models.Genre{}
	if err := s.db.Order("name").Find(&genres).Error; err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, genres)
}

func (s *Server) createGenre(w http.ResponseWriter, r *http.Request) {
	var in genreInput
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "Укажите название жанра")
		return
	}

	var existing models.Genre
	err := s.db.Where("name = ?", in.Name).First(&existing).Error
	if err == nil {
		writeError(w, http.StatusConflict, "Жанр с таким названием уже есть")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		s.internal(w, err)
		return
	}

	genre := models.Genre{Name: in.Name, Description: in.Description}
	if err := s.db.Create(&genre).Error; err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, genre)
}

func (s *Server) updateGenre(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	var genre models.Genre
	if err := s.db.First(&genre, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "Жанр не найден")
		return
	}

	var in genreInput
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Name == "" {
		writeError(w, http.StatusBadRequest, "Укажите название жанра")
		return
	}

	var existing models.Genre
	err := s.db.Where("name = ? AND id <> ?", in.Name, id).First(&existing).Error
	if err == nil {
		writeError(w, http.StatusConflict, "Жанр с таким названием уже есть")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		s.internal(w, err)
		return
	}

	genre.Name = in.Name
	genre.Description = in.Description
	if err := s.db.Save(&genre).Error; err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, genre)
}

func (s *Server) deleteGenre(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	var bookCount int64
	if err := s.db.Model(&models.Book{}).Where("genre_id = ?", id).Count(&bookCount).Error; err != nil {
		s.internal(w, err)
		return
	}
	if bookCount > 0 {
		writeError(w, http.StatusConflict, "Сначала удалите или перенесите книги этого жанра")
		return
	}

	result := s.db.Delete(&models.Genre{}, id)
	if result.Error != nil {
		s.internal(w, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "Жанр не найден")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

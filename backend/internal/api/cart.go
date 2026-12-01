package api

import (
	"errors"
	"fmt"
	"net/http"

	"gorm.io/gorm"

	"gobook/internal/models"
)

type cartLine struct {
	BookID      uint   `json:"book_id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	PublishedOn string `json:"published_on"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
	Quantity    int    `json:"quantity"`
}

type cartView struct {
	Items []cartLine `json:"items"`
	Total int64      `json:"total"`
	Count int        `json:"count"`
}

type cartInput struct {
	BookID uint `json:"book_id"`
}

func (s *Server) getCart(w http.ResponseWriter, r *http.Request) {
	s.respondCart(w, currentUser(r).ID)
}

func (s *Server) addToCart(w http.ResponseWriter, r *http.Request) {
	var in cartInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.BookID == 0 {
		writeError(w, http.StatusBadRequest, "Не указана книга")
		return
	}

	user := currentUser(r)

	var book models.Book
	if err := s.db.First(&book, in.BookID).Error; err != nil {
		writeError(w, http.StatusNotFound, "Книга не найдена")
		return
	}
	if book.Stock <= 0 {
		writeError(w, http.StatusConflict, "Книга закончилась на складе")
		return
	}

	var item models.CartItem
	err := s.db.Where("user_id = ? AND book_id = ?", user.ID, book.ID).First(&item).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		item = models.CartItem{UserID: user.ID, BookID: book.ID, Quantity: 1}
		if err := s.db.Create(&item).Error; err != nil {
			s.internal(w, err)
			return
		}
	case err != nil:
		s.internal(w, err)
		return
	default:
		if item.Quantity >= book.Stock {
			writeError(w, http.StatusConflict, fmt.Sprintf("На складе только %d шт.", book.Stock))
			return
		}
		item.Quantity++
		if err := s.db.Save(&item).Error; err != nil {
			s.internal(w, err)
			return
		}
	}

	s.respondCart(w, user.ID)
}

func (s *Server) incrementCart(w http.ResponseWriter, r *http.Request) {
	s.changeQuantity(w, r, 1)
}

func (s *Server) decrementCart(w http.ResponseWriter, r *http.Request) {
	s.changeQuantity(w, r, -1)
}

func (s *Server) changeQuantity(w http.ResponseWriter, r *http.Request, delta int) {
	bookID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	user := currentUser(r)

	var item models.CartItem
	if err := s.db.Where("user_id = ? AND book_id = ?", user.ID, bookID).First(&item).Error; err != nil {
		writeError(w, http.StatusNotFound, "Книги нет в корзине")
		return
	}

	if delta > 0 {
		var book models.Book
		if err := s.db.First(&book, bookID).Error; err != nil {
			writeError(w, http.StatusNotFound, "Книга не найдена")
			return
		}
		if item.Quantity >= book.Stock {
			writeError(w, http.StatusConflict, fmt.Sprintf("На складе только %d шт.", book.Stock))
			return
		}
		item.Quantity++
		if err := s.db.Save(&item).Error; err != nil {
			s.internal(w, err)
			return
		}
	} else {
		if item.Quantity <= 1 {
			if err := s.db.Delete(&item).Error; err != nil {
				s.internal(w, err)
				return
			}
		} else {
			item.Quantity--
			if err := s.db.Save(&item).Error; err != nil {
				s.internal(w, err)
				return
			}
		}
	}

	s.respondCart(w, user.ID)
}

func (s *Server) removeFromCart(w http.ResponseWriter, r *http.Request) {
	bookID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор")
		return
	}

	user := currentUser(r)
	if err := s.db.Where("user_id = ? AND book_id = ?", user.ID, bookID).Delete(&models.CartItem{}).Error; err != nil {
		s.internal(w, err)
		return
	}
	s.respondCart(w, user.ID)
}

func (s *Server) clearCart(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if err := s.db.Where("user_id = ?", user.ID).Delete(&models.CartItem{}).Error; err != nil {
		s.internal(w, err)
		return
	}
	s.respondCart(w, user.ID)
}

func (s *Server) respondCart(w http.ResponseWriter, userID uint) {
	view, err := s.cartFor(userID)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) cartFor(userID uint) (cartView, error) {
	var items []models.CartItem
	if err := s.db.Preload("Book").Where("user_id = ?", userID).Order("id").Find(&items).Error; err != nil {
		return cartView{}, err
	}

	view := cartView{Items: []cartLine{}}
	for _, item := range items {
		view.Items = append(view.Items, cartLine{
			BookID:      item.BookID,
			Title:       item.Book.Title,
			Author:      item.Book.Author,
			PublishedOn: item.Book.PublishedOn,
			Price:       item.Book.Price,
			Stock:       item.Book.Stock,
			Quantity:    item.Quantity,
		})
		view.Total += item.Book.Price * int64(item.Quantity)
		view.Count += item.Quantity
	}
	return view, nil
}

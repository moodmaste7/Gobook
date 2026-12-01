package api

import (
	"log/slog"
	"net/http"
	"time"

	"gorm.io/gorm"

	"gobook/internal/config"
)

type Server struct {
	db  *gorm.DB
	cfg config.Config
	log *slog.Logger
}

func New(database *gorm.DB, cfg config.Config, logger *slog.Logger) http.Handler {
	s := &Server{db: database, cfg: cfg, log: logger}
	mux := http.NewServeMux()

	// Служебные и публичные маршруты.
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/genres", s.listGenres)
	mux.HandleFunc("GET /api/books", s.listBooks)
	mux.HandleFunc("GET /api/books/{id}", s.getBook)

	// Авторизация.
	mux.HandleFunc("POST /api/auth/register", s.register)
	mux.HandleFunc("POST /api/auth/login", s.login)
	mux.HandleFunc("POST /api/auth/logout", s.logout)
	mux.HandleFunc("GET /api/auth/me", s.me)

	// Корзина (только для вошедших пользователей).
	mux.HandleFunc("GET /api/cart", s.requireAuth(s.getCart))
	mux.HandleFunc("POST /api/cart/items", s.requireAuth(s.addToCart))
	mux.HandleFunc("POST /api/cart/books/{id}/increment", s.requireAuth(s.incrementCart))
	mux.HandleFunc("POST /api/cart/books/{id}/decrement", s.requireAuth(s.decrementCart))
	mux.HandleFunc("DELETE /api/cart/books/{id}", s.requireAuth(s.removeFromCart))
	mux.HandleFunc("DELETE /api/cart", s.requireAuth(s.clearCart))

	// Управление каталогом (только администратор).
	mux.HandleFunc("POST /api/admin/genres", s.requireAdmin(s.createGenre))
	mux.HandleFunc("PUT /api/admin/genres/{id}", s.requireAdmin(s.updateGenre))
	mux.HandleFunc("DELETE /api/admin/genres/{id}", s.requireAdmin(s.deleteGenre))
	mux.HandleFunc("POST /api/admin/books", s.requireAdmin(s.createBook))
	mux.HandleFunc("PUT /api/admin/books/{id}", s.requireAdmin(s.updateBook))
	mux.HandleFunc("DELETE /api/admin/books/{id}", s.requireAdmin(s.deleteBook))

	// Статика: index.html, login.html, admin.html и assets.
	mux.Handle("/", http.FileServer(http.Dir(cfg.FrontendDir)))

	return withLogging(logger, mux)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}

func (s *Server) internal(w http.ResponseWriter, err error) {
	s.log.Error("внутренняя ошибка", "err", err)
	writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}

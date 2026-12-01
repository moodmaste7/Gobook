package api

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gobook/internal/models"
)

const sessionCookie = "gobook_session"

type authInput struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in authInput
	if !decodeJSON(w, r, &in) {
		return
	}

	login := normalizeLogin(in.Login)
	if !validLogin(login) {
		writeError(w, http.StatusBadRequest, "Логин: от 3 до 60 символов, буквы, цифры, точка, дефис или подчёркивание")
		return
	}
	if len(in.Password) < 6 {
		writeError(w, http.StatusBadRequest, "Пароль должен быть не короче 6 символов")
		return
	}

	var existing models.User
	err := s.db.Where("login = ?", login).First(&existing).Error
	if err == nil {
		writeError(w, http.StatusConflict, "Этот логин уже занят")
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		s.internal(w, err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		s.internal(w, err)
		return
	}

	user := models.User{
		Login:        login,
		PasswordHash: string(hash),
		Role:         models.RoleClient,
	}
	if err := s.db.Create(&user).Error; err != nil {
		s.internal(w, err)
		return
	}

	if err := s.startSession(w, user.ID); err != nil {
		s.internal(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in authInput
	if !decodeJSON(w, r, &in) {
		return
	}

	login := normalizeLogin(in.Login)

	var user models.User
	err := s.db.Where("login = ?", login).First(&user).Error
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "Неверный логин или пароль")
		return
	}

	if err := s.startSession(w, user.ID); err != nil {
		s.internal(w, err)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := s.db.Where("token = ?", cookie.Value).Delete(&models.Session{}).Error; err != nil {
			s.internal(w, err)
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, err := s.userFromRequest(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Вы не авторизованы")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) startSession(w http.ResponseWriter, userID uint) error {
	token, err := randomToken()
	if err != nil {
		return err
	}

	expires := time.Now().Add(s.cfg.SessionTTL)
	session := models.Session{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expires,
	}
	if err := s.db.Create(&session).Error; err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(s.cfg.SessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *Server) userFromRequest(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, err
	}

	var session models.Session
	err = s.db.Where("token = ? AND expires_at > ?", cookie.Value, time.Now()).First(&session).Error
	if err != nil {
		return nil, err
	}

	var user models.User
	if err := s.db.First(&user, session.UserID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func normalizeLogin(login string) string {
	return strings.ToLower(strings.TrimSpace(login))
}

func validLogin(login string) bool {
	length := len([]rune(login))
	if length < 3 || length > 60 {
		return false
	}
	for _, r := range login {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.' {
			continue
		}
		return false
	}
	return true
}

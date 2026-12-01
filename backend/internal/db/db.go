package db

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"gobook/internal/models"
)

func Open(path string) (*gorm.DB, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("создать папку для БД: %w", err)
		}
	}

	gormLogger := logger.New(
		log.New(os.Stdout, "", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: gormLogger})
	if err != nil {
		return nil, fmt.Errorf("открыть БД: %w", err)
	}

	gdb.Exec("PRAGMA journal_mode=WAL")
	gdb.Exec("PRAGMA busy_timeout=5000")

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("получить sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := gdb.AutoMigrate(
		&models.User{},
		&models.Session{},
		&models.Genre{},
		&models.Book{},
		&models.CartItem{},
	); err != nil {
		return nil, fmt.Errorf("миграции: %w", err)
	}

	return gdb, nil
}

// Seed создаёт администратора и демонстрационный каталог, если база пустая.
func Seed(gdb *gorm.DB, adminLogin, adminPassword string) error {
	adminLogin = strings.ToLower(strings.TrimSpace(adminLogin))

	var admin models.User
	err := gdb.Where("login = ?", adminLogin).First(&admin).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
		if hashErr != nil {
			return fmt.Errorf("хеш пароля администратора: %w", hashErr)
		}
		admin = models.User{
			Login:        adminLogin,
			PasswordHash: string(hash),
			Role:         models.RoleAdmin,
		}
		if err := gdb.Create(&admin).Error; err != nil {
			return fmt.Errorf("создать администратора: %w", err)
		}
		slog.Info("создан администратор", "login", adminLogin)
	case err != nil:
		return fmt.Errorf("найти администратора: %w", err)
	}

	var genreCount int64
	if err := gdb.Model(&models.Genre{}).Count(&genreCount).Error; err != nil {
		return fmt.Errorf("посчитать жанры: %w", err)
	}
	if genreCount > 0 {
		return nil
	}

	genres := []models.Genre{
		{Name: "Фантастика", Description: "Космос, будущее и технологии"},
		{Name: "Классика", Description: "Проверенные временем произведения"},
		{Name: "Психология", Description: "О мышлении, эмоциях и поведении"},
		{Name: "Детективы", Description: "Расследования и загадки"},
		{Name: "Нон-фикшн", Description: "Реальные истории и научные факты"},
		{Name: "Романы", Description: "Истории о любви"},
	}
	if err := gdb.Create(&genres).Error; err != nil {
		return fmt.Errorf("создать жанры: %w", err)
	}

	genreID := make(map[string]uint, len(genres))
	for _, g := range genres {
		genreID[g.Name] = g.ID
	}

	books := []models.Book{
		{GenreID: genreID["Фантастика"], Title: "Солярис", Author: "Станислав Лем", PublishedOn: "1961", Price: 890, Stock: 5, Description: "Разумный океан планеты пытается понять людей."},
		{GenreID: genreID["Фантастика"], Title: "451° по Фаренгейту", Author: "Рэй Брэдбери", PublishedOn: "1953", Price: 750, Stock: 4, Description: "Мир, в котором книги подлежат сожжению."},
		{GenreID: genreID["Фантастика"], Title: "Пикник на обочине", Author: "Аркадий и Борис Стругацкие", PublishedOn: "1972", Price: 820, Stock: 6, Description: "Сталкеры и Зона, оставленная пришельцами."},
		{GenreID: genreID["Классика"], Title: "Преступление и наказание", Author: "Фёдор Достоевский", PublishedOn: "1866", Price: 690, Stock: 8, Description: "История бывшего студента Родиона Раскольникова."},
		{GenreID: genreID["Классика"], Title: "Война и мир. Том 1", Author: "Лев Толстой", PublishedOn: "1869", Price: 990, Stock: 3, Description: "-"},
		{GenreID: genreID["Классика"], Title: "Мастер и Маргарита", Author: "Михаил Булгаков", PublishedOn: "1967", Price: 850, Stock: 7, Description: "Москва 1930-х и роман о Понтии Пилате."},
		{GenreID: genreID["Психология"], Title: "Думай медленно… решай быстро", Author: "Даниэль Канеман", PublishedOn: "2011", Price: 1290, Stock: 4, Description: "-."},
		{GenreID: genreID["Психология"], Title: "Поток", Author: "Михаил Чиксентмихайи", PublishedOn: "1990", Price: 1100, Stock: 2, Description: "Как достигать состояния полной вовлечённости."},
		{GenreID: genreID["Детективы"], Title: "Убийство в «Восточном экспрессе»", Author: "Агата Кристи", PublishedOn: "1934", Price: 640, Stock: 5, Description: "Эркюль Пуаро расследует убийство в поезде."},
		{GenreID: genreID["Детективы"], Title: "Собака Баскервилей", Author: "Артур Конан Дойл", PublishedOn: "1902", Price: 720, Stock: 3, Description: "Шерлок Холмс и легенда о чудовище болот."},
		{GenreID: genreID["Нон-фикшн"], Title: "Sapiens. Краткая история человечества", Author: "Юваль Ной Харари", PublishedOn: "2011", Price: 1350, Stock: 6, Description: "-"},
		{GenreID: genreID["Нон-фикшн"], Title: "Краткая история времени", Author: "Стивен Хокинг", PublishedOn: "1988", Price: 780, Stock: 4, Description: "О Большом взрыве, чёрных дырах и времени."},
	}
	if err := gdb.Create(&books).Error; err != nil {
		return fmt.Errorf("создать книги: %w", err)
	}

	slog.Info("создан демонстрационный каталог", "жанров", len(genres), "книг", len(books))
	return nil
}

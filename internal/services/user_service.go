package services

import (
	"errors"
	"fmt"

	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/pkg/utils"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// CreateUser создает нового пользователя
func (s *UserService) CreateUser(telegramID int64, firstName, lastName, username string) (*models.User, error) {
	user := &models.User{
		TelegramID: telegramID,
		FirstName:  firstName,
		LastName:   lastName,
		Username:   username,
		Role:       models.RoleClient,
		IsActive:   true,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserByTelegramID получает пользователя по Telegram ID
func (s *UserService) GetUserByTelegramID(telegramID int64) (*models.User, error) {
	var user models.User
	err := s.db.Where("telegram_id = ?", telegramID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// GetOrCreateUser получает существующего пользователя или создает нового
func (s *UserService) GetOrCreateUser(telegramID int64, firstName, lastName, username string) (*models.User, error) {
	user, err := s.GetUserByTelegramID(telegramID)
	if err != nil {
		return nil, err
	}

	if user != nil {
		return user, nil
	}

	return s.CreateUser(telegramID, firstName, lastName, username)
}

// GetUserByID получает пользователя по ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := s.db.First(&user, id).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

// CreateWorker создает нового работника
func (s *UserService) CreateWorker(telegramID int64, firstName, lastName, username, pin string, isAdmin bool) (*models.User, error) {
	role := models.RoleWorker
	if isAdmin {
		role = models.RoleAdmin
	}

	user := &models.User{
		TelegramID: telegramID,
		FirstName:  firstName,
		LastName:   lastName,
		Username:   username,
		Role:       role,
		WorkerPIN:  pin,
		IsActive:   true,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to create worker: %w", err)
	}

	return user, nil
}

// AuthenticateWorker аутентифицирует работника по PIN-коду
func (s *UserService) AuthenticateWorker(telegramID int64, pin string) (*models.User, error) {
	var user models.User
	err := s.db.Where("telegram_id = ? AND worker_pin = ? AND is_active = ?", telegramID, pin, true).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("неверный PIN-код")
		}
		return nil, fmt.Errorf("failed to authenticate worker: %w", err)
	}

	if !user.IsWorker() {
		return nil, errors.New("пользователь не является работником")
	}

	return &user, nil
}

// PromoteToWorker повышает клиента до работника
func (s *UserService) PromoteToWorker(userID uint, pin string, isAdmin bool) error {
	role := models.RoleWorker
	if isAdmin {
		role = models.RoleAdmin
	}

	if pin == "" {
		pin = utils.GenerateWorkerPIN(userID)
	}

	err := s.db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"role":       role,
		"worker_pin": pin,
	}).Error

	if err != nil {
		return fmt.Errorf("failed to promote user: %w", err)
	}

	return nil
}

// RemoveWorker удаляет работника (деактивирует)
func (s *UserService) RemoveWorker(userID uint) error {
	err := s.db.Model(&models.User{}).Where("id = ?", userID).Update("is_active", false).Error
	if err != nil {
		return fmt.Errorf("failed to remove worker: %w", err)
	}
	return nil
}

// GetAllWorkers получает список всех активных работников
func (s *UserService) GetAllWorkers() ([]models.User, error) {
	var workers []models.User
	err := s.db.Where("role IN (?, ?) AND is_active = ?", models.RoleWorker, models.RoleAdmin, true).Find(&workers).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get workers: %w", err)
	}
	return workers, nil
}

// UpdateUserPhone обновляет телефон пользователя
func (s *UserService) UpdateUserPhone(userID uint, phone string) error {
	err := s.db.Model(&models.User{}).Where("id = ?", userID).Update("phone", phone).Error
	if err != nil {
		return fmt.Errorf("failed to update phone: %w", err)
	}
	return nil
}


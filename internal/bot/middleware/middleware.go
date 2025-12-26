package middleware

import (
	"log"

	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/internal/services"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Middleware struct {
	userService *services.UserService
}

func NewMiddleware(userService *services.UserService) *Middleware {
	return &Middleware{
		userService: userService,
	}
}

// GetOrCreateUser получает или создает пользователя из сообщения
func (m *Middleware) GetOrCreateUser(message *tgbotapi.Message) (*models.User, error) {
	telegramID := message.From.ID
	firstName := message.From.FirstName
	lastName := message.From.LastName
	username := message.From.UserName

	user, err := m.userService.GetOrCreateUser(telegramID, firstName, lastName, username)
	if err != nil {
		log.Printf("Error getting/creating user: %v", err)
		return nil, err
	}

	return user, nil
}

// CheckWorkerRole проверяет является ли пользователь работником
func (m *Middleware) CheckWorkerRole(user *models.User) bool {
	return user.IsWorker()
}

// CheckAdminRole проверяет является ли пользователь администратором
func (m *Middleware) CheckAdminRole(user *models.User) bool {
	return user.IsAdmin()
}


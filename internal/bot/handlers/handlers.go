package handlers

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/internal/services"
)

type UserContext struct {
	User  *models.User
	State string                 // Для отслеживания состояний диалога
	Data  map[string]interface{} // Временные данные
}

type Handlers struct {
	bot                 *tgbotapi.BotAPI
	userService         *services.UserService
	orderService        *services.OrderService
	analyticsService    *services.AnalyticsService
	notificationService *services.NotificationService

	// Хранилище состояний пользователей (в продакшене использовать Redis)
	userStates map[int64]*UserContext
}

func NewHandlers(bot *tgbotapi.BotAPI, userService *services.UserService, orderService *services.OrderService,
	analyticsService *services.AnalyticsService, notificationService *services.NotificationService) *Handlers {

	return &Handlers{
		bot:                 bot,
		userService:         userService,
		orderService:        orderService,
		analyticsService:    analyticsService,
		notificationService: notificationService,
		userStates:          make(map[int64]*UserContext),
	}
}

// sendMessage отправляет сообщение пользователю
func (h *Handlers) sendMessage(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	_, err := h.bot.Send(msg)
	return err
}

// sendMessageWithKeyboard отправляет сообщение с клавиатурой
func (h *Handlers) sendMessageWithKeyboard(chatID int64, text string, keyboard interface{}) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboard
	_, err := h.bot.Send(msg)
	return err
}

// getUserContext получает или создает контекст пользователя
func (h *Handlers) getUserContext(telegramID int64, user *models.User) *UserContext {
	if ctx, exists := h.userStates[telegramID]; exists {
		ctx.User = user // Обновляем данные пользователя
		return ctx
	}

	ctx := &UserContext{
		User:  user,
		State: "",
		Data:  make(map[string]interface{}),
	}
	h.userStates[telegramID] = ctx
	return ctx
}

// GetUserContextPublic публичная версия getUserContext для использования в bot.go
func (h *Handlers) GetUserContextPublic(telegramID int64, user *models.User) *UserContext {
	return h.getUserContext(telegramID, user)
}

// setState устанавливает состояние для пользователя
func (h *Handlers) setState(telegramID int64, state string) {
	if ctx, exists := h.userStates[telegramID]; exists {
		ctx.State = state
	}
}

// clearState очищает состояние пользователя
func (h *Handlers) clearState(telegramID int64) {
	if ctx, exists := h.userStates[telegramID]; exists {
		ctx.State = ""
		ctx.Data = make(map[string]interface{})
	}
}

// setData сохраняет временные данные
func (h *Handlers) setData(telegramID int64, key string, value interface{}) {
	if ctx, exists := h.userStates[telegramID]; exists {
		ctx.Data[key] = value
	}
}

// getData получает временные данные
func (h *Handlers) getData(telegramID int64, key string) (interface{}, bool) {
	if ctx, exists := h.userStates[telegramID]; exists {
		val, ok := ctx.Data[key]
		return val, ok
	}
	return nil, false
}

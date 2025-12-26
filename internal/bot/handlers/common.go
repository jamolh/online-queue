package handlers

import (
	"fmt"

	"github.com/jamolh/online-queue/internal/database/models"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandleStart обрабатывает команду /start
func (h *Handlers) HandleStart(message *tgbotapi.Message, userCtx *UserContext) {
	user := userCtx.User

	welcomeText := fmt.Sprintf(
		"👋 Добро пожаловать, <b>%s</b>!\n\n"+
			"Это бот для управления очередью на складе.\n\n"+
			"Используйте /help для просмотра доступных команд.\n"+
			"Используйте /menu для быстрого доступа к функциям.",
		user.FullName(),
	)

	// Создаем клавиатуру в зависимости от роли
	keyboard := h.getMainKeyboard(user)

	h.sendMessageWithKeyboard(message.Chat.ID, welcomeText, keyboard)
}

// HandleHelp обрабатывает команду /help
func (h *Handlers) HandleHelp(message *tgbotapi.Message, userCtx *UserContext) {
	user := userCtx.User

	helpText := "📖 <b>Доступные команды:</b>\n\n"

	// Общие команды
	helpText += "<b>Общие:</b>\n"
	helpText += "/start - Начало работы\n"
	helpText += "/help - Справка\n"
	helpText += "/menu - Главное меню\n\n"

	// Команды клиента
	helpText += "<b>Для клиентов:</b>\n"
	helpText += "/new_order - Создать новый заказ\n"
	helpText += "/my_orders - Мои заказы\n"
	helpText += "/status &lt;токен&gt; - Статус заказа\n"
	helpText += "/cancel &lt;токен&gt; - Отменить заказ\n\n"

	// Команды работника
	if user.IsWorker() {
		helpText += "<b>Для работников:</b>\n"
		helpText += "/worker_login &lt;PIN&gt; - Авторизация работника\n"
		helpText += "/orders_queue - Очередь заказов\n"
		helpText += "/queue_all - Все активные заказы\n"
		helpText += "/process &lt;токен&gt; - Взять заказ в работу\n"
		helpText += "/ready &lt;токен&gt; - Отметить как готовый\n"
		helpText += "/complete &lt;токен&gt; - Отметить как выданный\n"
		helpText += "/my_stats - Моя статистика\n"
		helpText += "/my_current - Мои текущие заказы\n\n"
	}

	// Команды администратора
	if user.IsAdmin() {
		helpText += "<b>Для администраторов:</b>\n"
		helpText += "/add_worker - Добавить работника\n"
		helpText += "/remove_worker &lt;ID&gt; - Удалить работника\n"
		helpText += "/list_workers - Список работников\n"
		helpText += "/rating day|week|month - Рейтинг работников\n"
		helpText += "/worker_stats &lt;ID&gt; - Статистика работника\n"
		helpText += "/analytics - Общая аналитика\n"
	}

	h.sendMessage(message.Chat.ID, helpText)
}

// HandleMenu обрабатывает команду /menu
func (h *Handlers) HandleMenu(message *tgbotapi.Message, userCtx *UserContext) {
	user := userCtx.User
	keyboard := h.getMainKeyboard(user)

	h.sendMessageWithKeyboard(message.Chat.ID, "📱 Главное меню:", keyboard)
}

// HandleUnknownCommand обрабатывает неизвестные команды
func (h *Handlers) HandleUnknownCommand(message *tgbotapi.Message, userCtx *UserContext) {
	h.sendMessage(message.Chat.ID, "❌ Неизвестная команда. Используйте /help для просмотра доступных команд.")
}

// HandleText обрабатывает текстовые сообщения (для состояний)
func (h *Handlers) HandleText(message *tgbotapi.Message, userCtx *UserContext) {
	ctx := h.getUserContext(message.From.ID, userCtx.User)

	switch ctx.State {
	case "awaiting_order_description":
		h.handleOrderDescription(message, ctx)
	case "awaiting_cashier_number":
		h.handleCashierNumber(message, ctx)
	case "awaiting_worker_pin":
		h.handleWorkerPIN(message, ctx)
	default:
		h.sendMessage(message.Chat.ID, "Используйте команды для взаимодействия с ботом. /help для справки.")
	}
}

// getMainKeyboard возвращает главную клавиатуру в зависимости от роли
func (h *Handlers) getMainKeyboard(user *models.User) tgbotapi.ReplyKeyboardMarkup {
	var rows [][]tgbotapi.KeyboardButton

	// Кнопки для всех
	rows = append(rows, tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("📦 Создать заказ"),
		tgbotapi.NewKeyboardButton("📋 Мои заказы"),
	))

	// Кнопки для работников
	if user.IsWorker() {
		rows = append(rows, tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📊 Очередь"),
			tgbotapi.NewKeyboardButton("📈 Моя статистика"),
		))
	}

	// Кнопки для администраторов
	if user.IsAdmin() {
		rows = append(rows, tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("👥 Работники"),
			tgbotapi.NewKeyboardButton("🏆 Рейтинг"),
		))
	}

	rows = append(rows, tgbotapi.NewKeyboardButtonRow(
		tgbotapi.NewKeyboardButton("ℹ️ Помощь"),
	))

	return tgbotapi.NewReplyKeyboard(rows...)
}


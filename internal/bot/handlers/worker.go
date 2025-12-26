package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/pkg/utils"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandleWorkerLogin обрабатывает команду /worker_login
func (h *Handlers) HandleWorkerLogin(message *tgbotapi.Message, userCtx *UserContext) {
	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /worker_login &lt;PIN-код&gt;\n\nНапример: /worker_login 1234")
		return
	}

	pin := args[1]
	user, err := h.userService.AuthenticateWorker(message.From.ID, pin)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		return
	}

	responseText := fmt.Sprintf(
		"✅ <b>Вы авторизованы как работник!</b>\n\n"+
			"Имя: %s\n"+
			"Роль: %s\n\n"+
			"Используйте /help для просмотра доступных команд.",
		user.FullName(),
		h.getRoleText(user.Role),
	)

	// Обновляем контекст пользователя
	userCtx.User = user

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleOrdersQueue обрабатывает команду /orders_queue
func (h *Handlers) HandleOrdersQueue(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	orders, err := h.orderService.GetOrdersQueue()
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	if len(orders) == 0 {
		h.sendMessage(message.Chat.ID, "📋 Очередь заказов пуста.")
		return
	}

	responseText := fmt.Sprintf("📋 <b>Очередь заказов (%d):</b>\n\n", len(orders))

	for i, order := range orders {
		timeAgo := time.Since(order.CreatedAt).Minutes()
		responseText += fmt.Sprintf(
			"%d. <code>%s</code>\n"+
				"   Клиент: %s\n"+
				"   Создан: %.0f мин назад\n"+
				"   Описание: %s\n\n",
			i+1,
			order.Token,
			order.Client.FullName(),
			timeAgo,
			h.truncateText(order.Description, 50),
		)
	}

	responseText += "\nДля взятия заказа используйте:\n/process &lt;токен&gt;"

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleAllActiveOrders обрабатывает команду /queue_all
func (h *Handlers) HandleAllActiveOrders(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	orders, err := h.orderService.GetAllActiveOrders()
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	if len(orders) == 0 {
		h.sendMessage(message.Chat.ID, "📋 Нет активных заказов.")
		return
	}

	responseText := fmt.Sprintf("📋 <b>Все активные заказы (%d):</b>\n\n", len(orders))

	for i, order := range orders {
		status := h.getStatusEmoji(order.Status)
		responseText += fmt.Sprintf(
			"%d. <code>%s</code> %s\n"+
				"   Клиент: %s\n",
			i+1,
			order.Token,
			status,
			order.Client.FullName(),
		)

		if order.Worker != nil {
			responseText += fmt.Sprintf("   Работник: %s\n", order.Worker.FullName())
		}

		responseText += "\n"
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleProcessOrder обрабатывает команду /process
func (h *Handlers) HandleProcessOrder(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /process &lt;токен заказа&gt;\n\nНапример: /process ORD-2024-00001")
		return
	}

	token := args[1]
	order, err := h.orderService.TakeOrderInProgress(token, userCtx.User.ID)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		return
	}

	responseText := fmt.Sprintf(
		"✅ <b>Заказ взят в работу!</b>\n\n"+
			"Номер: <code>%s</code>\n"+
			"Клиент: %s\n"+
			"Описание:\n%s\n\n"+
			"После сборки товаров используйте:\n/ready %s",
		order.Token,
		order.Client.FullName(),
		order.Description,
		order.Token,
	)

	h.sendMessage(message.Chat.ID, responseText)

	// Отправляем уведомление клиенту
	h.notificationService.NotifyOrderTaken(order)
}

// HandleMarkReady обрабатывает команду /ready
func (h *Handlers) HandleMarkReady(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /ready &lt;токен заказа&gt;\n\nНапример: /ready ORD-2024-00001")
		return
	}

	token := args[1]

	// Сохраняем токен для следующего шага
	h.setData(message.From.ID, "ready_token", token)
	h.setState(message.From.ID, "awaiting_cashier_number")

	h.sendMessage(message.Chat.ID, "К какой кассе отнесли товары? (введите номер от 1 до 10)")
}

// handleCashierNumber обрабатывает ввод номера кассы
func (h *Handlers) handleCashierNumber(message *tgbotapi.Message, ctx *UserContext) {
	cashierNum, err := strconv.Atoi(strings.TrimSpace(message.Text))
	if err != nil || cashierNum < 1 || cashierNum > 10 {
		h.sendMessage(message.Chat.ID, "❌ Пожалуйста, введите корректный номер кассы (1-10):")
		return
	}

	// Получаем сохраненный токен
	tokenInterface, exists := h.getData(message.From.ID, "ready_token")
	if !exists {
		h.sendMessage(message.Chat.ID, "❌ Ошибка: токен не найден. Начните сначала с /ready")
		h.clearState(message.From.ID)
		return
	}

	token := tokenInterface.(string)

	// Отмечаем заказ как готовый
	order, err := h.orderService.MarkOrderReady(token, cashierNum)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		h.clearState(message.From.ID)
		return
	}

	responseText := fmt.Sprintf(
		"✅ <b>Заказ отмечен как готовый!</b>\n\n"+
			"Номер: <code>%s</code>\n"+
			"Касса: №%d\n\n"+
			"Клиент уведомлен. После выдачи используйте:\n/complete %s",
		order.Token,
		cashierNum,
		order.Token,
	)

	h.sendMessage(message.Chat.ID, responseText)
	h.clearState(message.From.ID)

	// Отправляем уведомление клиенту
	h.notificationService.NotifyOrderReady(order)
}

// HandleCompleteOrder обрабатывает команду /complete
func (h *Handlers) HandleCompleteOrder(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /complete &lt;токен заказа&gt;\n\nНапример: /complete ORD-2024-00001")
		return
	}

	token := args[1]
	order, err := h.orderService.CompleteOrder(token)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		return
	}

	// Обновляем статистику работника
	h.analyticsService.UpdateWorkerStats(order)

	processingTime := utils.FormatDuration(order.GetProcessingTime())

	responseText := fmt.Sprintf(
		"✅ <b>Заказ выдан!</b>\n\n"+
			"Номер: <code>%s</code>\n"+
			"Время обработки: %s\n\n"+
			"Отличная работа! 👍",
		order.Token,
		processingTime,
	)

	h.sendMessage(message.Chat.ID, responseText)

	// Отправляем уведомление клиенту
	h.notificationService.NotifyOrderCompleted(order)
}

// HandleMyCurrentOrders обрабатывает команду /my_current
func (h *Handlers) HandleMyCurrentOrders(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	orders, err := h.orderService.GetWorkerCurrentOrders(userCtx.User.ID)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	if len(orders) == 0 {
		h.sendMessage(message.Chat.ID, "У вас нет заказов в работе.")
		return
	}

	responseText := fmt.Sprintf("📦 <b>Ваши текущие заказы (%d):</b>\n\n", len(orders))

	for i, order := range orders {
		status := h.getStatusEmoji(order.Status)
		responseText += fmt.Sprintf(
			"%d. <code>%s</code> %s\n"+
				"   Клиент: %s\n"+
				"   Описание: %s\n",
			i+1,
			order.Token,
			status,
			order.Client.FullName(),
			h.truncateText(order.Description, 50),
		)

		if order.Status == models.StatusReady && order.CashierNumber != nil {
			responseText += fmt.Sprintf("   Касса: №%d\n", *order.CashierNumber)
		}

		responseText += "\n"
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleMyStats обрабатывает команду /my_stats
func (h *Handlers) HandleMyStats(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только работникам.")
		return
	}

	// Статистика за сегодня
	todayStats, err := h.analyticsService.GetWorkerDailyStats(userCtx.User.ID, time.Now())
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	responseText := "📈 <b>Ваша статистика за сегодня:</b>\n\n"

	if todayStats == nil || todayStats.OrdersCompleted == 0 {
		responseText += "Пока нет обработанных заказов.\n\n"
		responseText += "Начните работу с команды /orders_queue"
	} else {
		avgTime := utils.FormatDuration(todayStats.AverageProcessingTime)

		responseText += fmt.Sprintf(
			"Обработано заказов: <b>%d</b>\n"+
				"Среднее время: <b>%s</b>\n"+
				"Рейтинг: <b>%.2f</b> баллов\n",
			todayStats.OrdersCompleted,
			avgTime,
			todayStats.RatingPoints,
		)

		if todayStats.FastestOrder != nil {
			responseText += fmt.Sprintf("Самый быстрый: %s\n", utils.FormatDuration(*todayStats.FastestOrder))
		}

		if todayStats.SlowestOrder != nil {
			responseText += fmt.Sprintf("Самый медленный: %s\n", utils.FormatDuration(*todayStats.SlowestOrder))
		}

		if todayStats.OrdersCancelled > 0 {
			responseText += fmt.Sprintf("Отменено: %d\n", todayStats.OrdersCancelled)
		}
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// handleWorkerPIN обрабатывает ввод PIN-кода работника
func (h *Handlers) handleWorkerPIN(message *tgbotapi.Message, ctx *UserContext) {
	// Placeholder for future implementation
	h.sendMessage(message.Chat.ID, "Эта функция в разработке.")
	h.clearState(message.From.ID)
}

// Helper functions

func (h *Handlers) getRoleText(role models.UserRole) string {
	switch role {
	case models.RoleClient:
		return "Клиент"
	case models.RoleWorker:
		return "Работник"
	case models.RoleAdmin:
		return "Администратор"
	default:
		return string(role)
	}
}

func (h *Handlers) truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}


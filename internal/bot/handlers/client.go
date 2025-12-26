package handlers

import (
	"fmt"
	"strings"

	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/pkg/utils"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandleNewOrder обрабатывает команду /new_order
func (h *Handlers) HandleNewOrder(message *tgbotapi.Message, userCtx *UserContext) {
	h.setState(message.From.ID, "awaiting_order_description")
	h.sendMessage(message.Chat.ID, "📝 Опишите товары, которые нужно найти:\n\n(Например: Молоко 2л, Хлеб белый, Яйца 10шт)")
}

// handleOrderDescription обрабатывает описание заказа
func (h *Handlers) handleOrderDescription(message *tgbotapi.Message, ctx *UserContext) {
	description := strings.TrimSpace(message.Text)

	if description == "" {
		h.sendMessage(message.Chat.ID, "❌ Описание не может быть пустым. Попробуйте еще раз:")
		return
	}

	// Создаем заказ
	order, err := h.orderService.CreateOrder(ctx.User.ID, description)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка при создании заказа: %v", err))
		h.clearState(message.From.ID)
		return
	}

	// Получаем позицию в очереди
	position, _ := h.orderService.GetQueuePosition(order.ID)

	responseText := fmt.Sprintf(
		"✅ <b>Заказ создан!</b>\n\n"+
			"Ваш номер: <code>%s</code>\n"+
			"Статус: <b>Ожидает обработки</b>\n"+
			"Позиция в очереди: <b>%d</b>\n\n"+
			"Вы получите уведомление, когда заказ будет взят в работу.",
		order.Token,
		position,
	)

	h.sendMessage(message.Chat.ID, responseText)
	h.clearState(message.From.ID)
}

// HandleMyOrders обрабатывает команду /my_orders
func (h *Handlers) HandleMyOrders(message *tgbotapi.Message, userCtx *UserContext) {
	orders, err := h.orderService.GetOrdersByClientID(userCtx.User.ID, true)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	if len(orders) == 0 {
		h.sendMessage(message.Chat.ID, "У вас нет активных заказов.\n\nСоздайте новый заказ: /new_order")
		return
	}

	responseText := "📋 <b>Ваши активные заказы:</b>\n\n"

	for i, order := range orders {
		status := h.getStatusEmoji(order.Status)
		responseText += fmt.Sprintf(
			"%d. <code>%s</code>\n"+
				"   Статус: %s <b>%s</b>\n"+
				"   Создан: %s\n",
			i+1,
			order.Token,
			status,
			h.getStatusText(order.Status),
			utils.FormatTime(order.CreatedAt),
		)

		if order.Status == models.StatusInProgress && order.Worker != nil {
			responseText += fmt.Sprintf("   Работник: %s\n", order.Worker.FullName())
		}

		if order.Status == models.StatusReady && order.CashierNumber != nil {
			responseText += fmt.Sprintf("   Касса: №%d\n", *order.CashierNumber)
		}

		responseText += "\n"
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleStatus обрабатывает команду /status
func (h *Handlers) HandleStatus(message *tgbotapi.Message, userCtx *UserContext) {
	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /status &lt;токен заказа&gt;\n\nНапример: /status ORD-2024-00001")
		return
	}

	token := args[1]
	order, err := h.orderService.GetOrderByToken(token)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		return
	}

	// Проверяем, что заказ принадлежит этому пользователю
	if order.ClientID != userCtx.User.ID {
		h.sendMessage(message.Chat.ID, "❌ Это не ваш заказ.")
		return
	}

	status := h.getStatusEmoji(order.Status)
	responseText := fmt.Sprintf(
		"📦 <b>Информация о заказе</b>\n\n"+
			"Номер: <code>%s</code>\n"+
			"Статус: %s <b>%s</b>\n"+
			"Создан: %s\n",
		order.Token,
		status,
		h.getStatusText(order.Status),
		utils.FormatTime(order.CreatedAt),
	)

	if order.Status == models.StatusNew {
		position, _ := h.orderService.GetQueuePosition(order.ID)
		responseText += fmt.Sprintf("Позиция в очереди: <b>%d</b>\n", position)
	}

	if order.Status == models.StatusInProgress && order.Worker != nil {
		responseText += fmt.Sprintf("Работник: %s\n", order.Worker.FullName())
		if order.StartedAt != nil {
			responseText += fmt.Sprintf("Взято в работу: %s\n", utils.FormatTime(*order.StartedAt))
		}
	}

	if order.Status == models.StatusReady {
		if order.CashierNumber != nil {
			responseText += fmt.Sprintf("\n🏪 <b>Подойдите к кассе №%d</b>\n", *order.CashierNumber)
		}
		if order.ReadyAt != nil {
			responseText += fmt.Sprintf("Готов с: %s\n", utils.FormatTime(*order.ReadyAt))
		}
	}

	if order.Status == models.StatusCompleted && order.CompletedAt != nil {
		responseText += fmt.Sprintf("Выдан: %s\n", utils.FormatTime(*order.CompletedAt))
		if order.ProcessingDuration != nil {
			responseText += fmt.Sprintf("Время обработки: %s\n", utils.FormatDuration(*order.ProcessingDuration))
		}
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleCancelOrder обрабатывает команду /cancel
func (h *Handlers) HandleCancelOrder(message *tgbotapi.Message, userCtx *UserContext) {
	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /cancel &lt;токен заказа&gt;\n\nНапример: /cancel ORD-2024-00001")
		return
	}

	token := args[1]
	order, err := h.orderService.GetOrderByToken(token)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		return
	}

	// Проверяем, что заказ принадлежит этому пользователю
	if order.ClientID != userCtx.User.ID {
		h.sendMessage(message.Chat.ID, "❌ Это не ваш заказ.")
		return
	}

	// Отменяем заказ
	order, err = h.orderService.CancelOrder(token)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ %v", err))
		return
	}

	// Обновляем статистику если был работник
	if order.WorkerID != nil {
		h.analyticsService.UpdateCancelledOrder(order)
	}

	// Отправляем уведомление
	h.notificationService.NotifyOrderCancelled(order)

	h.sendMessage(message.Chat.ID, fmt.Sprintf("✅ Заказ <code>%s</code> отменен.", order.Token))
}

// Helper functions

func (h *Handlers) getStatusEmoji(status models.OrderStatus) string {
	switch status {
	case models.StatusNew:
		return "🆕"
	case models.StatusInProgress:
		return "⏳"
	case models.StatusReady:
		return "✅"
	case models.StatusCompleted:
		return "🎉"
	case models.StatusCancelled:
		return "❌"
	default:
		return "❓"
	}
}

func (h *Handlers) getStatusText(status models.OrderStatus) string {
	switch status {
	case models.StatusNew:
		return "Ожидает обработки"
	case models.StatusInProgress:
		return "В работе"
	case models.StatusReady:
		return "Готов к выдаче"
	case models.StatusCompleted:
		return "Выдан"
	case models.StatusCancelled:
		return "Отменен"
	default:
		return string(status)
	}
}


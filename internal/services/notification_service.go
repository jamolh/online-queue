package services

import (
	"fmt"
	"log"
	"time"

	"github.com/jamolh/online-queue/internal/database/models"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gorm.io/gorm"
)

type NotificationService struct {
	db  *gorm.DB
	bot *tgbotapi.BotAPI
}

func NewNotificationService(db *gorm.DB, bot *tgbotapi.BotAPI) *NotificationService {
	return &NotificationService{
		db:  db,
		bot: bot,
	}
}

// CreateNotification создает уведомление в БД
func (s *NotificationService) CreateNotification(userID uint, orderID *uint, notifType models.NotificationType, message string) error {
	notification := &models.Notification{
		UserID:  userID,
		OrderID: orderID,
		Type:    notifType,
		Message: message,
		IsRead:  false,
		SentAt:  time.Now(),
	}

	if err := s.db.Create(notification).Error; err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}

	return nil
}

// SendNotification отправляет уведомление пользователю через Telegram
func (s *NotificationService) SendNotification(telegramID int64, message string) error {
	msg := tgbotapi.NewMessage(telegramID, message)
	msg.ParseMode = "HTML"

	_, err := s.bot.Send(msg)
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %w", err)
	}

	return nil
}

// NotifyOrderTaken уведомляет клиента что заказ взят в работу
func (s *NotificationService) NotifyOrderTaken(order *models.Order) error {
	message := fmt.Sprintf(
		"📦 <b>Ваш заказ взят в работу!</b>\n\n"+
			"Номер заказа: <code>%s</code>\n"+
			"Работник: %s\n"+
			"Время: %s\n\n"+
			"Мы начали собирать ваш заказ. Вы получите уведомление, когда он будет готов.",
		order.Token,
		order.Worker.FullName(),
		time.Now().Format("15:04"),
	)

	if err := s.SendNotification(order.Client.TelegramID, message); err != nil {
		log.Printf("Failed to send notification: %v", err)
	}

	return s.CreateNotification(order.ClientID, &order.ID, models.NotificationOrderTaken, message)
}

// NotifyOrderReady уведомляет клиента что заказ готов
func (s *NotificationService) NotifyOrderReady(order *models.Order) error {
	cashierInfo := ""
	if order.CashierNumber != nil {
		cashierInfo = fmt.Sprintf("Касса №%d", *order.CashierNumber)
	}

	message := fmt.Sprintf(
		"✅ <b>Ваш заказ готов!</b>\n\n"+
			"Номер заказа: <code>%s</code>\n"+
			"Время: %s\n"+
			"%s\n\n"+
			"Пожалуйста, подойдите к кассе для оплаты и получения заказа.",
		order.Token,
		time.Now().Format("15:04"),
		cashierInfo,
	)

	if err := s.SendNotification(order.Client.TelegramID, message); err != nil {
		log.Printf("Failed to send notification: %v", err)
	}

	return s.CreateNotification(order.ClientID, &order.ID, models.NotificationOrderReady, message)
}

// NotifyOrderCompleted уведомляет клиента что заказ выдан
func (s *NotificationService) NotifyOrderCompleted(order *models.Order) error {
	message := fmt.Sprintf(
		"🎉 <b>Заказ выдан!</b>\n\n"+
			"Номер заказа: <code>%s</code>\n"+
			"Время выдачи: %s\n\n"+
			"Спасибо за использование нашего сервиса! Приходите еще! 😊",
		order.Token,
		time.Now().Format("15:04"),
	)

	if err := s.SendNotification(order.Client.TelegramID, message); err != nil {
		log.Printf("Failed to send notification: %v", err)
	}

	return s.CreateNotification(order.ClientID, &order.ID, models.NotificationOrderCompleted, message)
}

// NotifyOrderCancelled уведомляет клиента что заказ отменен
func (s *NotificationService) NotifyOrderCancelled(order *models.Order) error {
	message := fmt.Sprintf(
		"❌ <b>Заказ отменен</b>\n\n"+
			"Номер заказа: <code>%s</code>\n"+
			"Время отмены: %s\n\n"+
			"Если у вас есть вопросы, обратитесь к администратору.",
		order.Token,
		time.Now().Format("15:04"),
	)

	if err := s.SendNotification(order.Client.TelegramID, message); err != nil {
		log.Printf("Failed to send notification: %v", err)
	}

	return s.CreateNotification(order.ClientID, &order.ID, models.NotificationOrderCancelled, message)
}

// GetUserNotifications получает уведомления пользователя
func (s *NotificationService) GetUserNotifications(userID uint, limit int, unreadOnly bool) ([]models.Notification, error) {
	var notifications []models.Notification
	query := s.db.Where("user_id = ?", userID).Order("sent_at DESC").Limit(limit)

	if unreadOnly {
		query = query.Where("is_read = ?", false)
	}

	err := query.Find(&notifications).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}

	return notifications, nil
}

// MarkAsRead помечает уведомление как прочитанное
func (s *NotificationService) MarkAsRead(notificationID uint) error {
	err := s.db.Model(&models.Notification{}).Where("id = ?", notificationID).Update("is_read", true).Error
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}
	return nil
}

// MarkAllAsRead помечает все уведомления пользователя как прочитанные
func (s *NotificationService) MarkAllAsRead(userID uint) error {
	err := s.db.Model(&models.Notification{}).Where("user_id = ?", userID).Update("is_read", true).Error
	if err != nil {
		return fmt.Errorf("failed to mark all notifications as read: %w", err)
	}
	return nil
}


package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/pkg/utils"
	"gorm.io/gorm"
)

type OrderService struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

// CreateOrder создает новый заказ
func (s *OrderService) CreateOrder(clientID uint, description string) (*models.Order, error) {
	order := &models.Order{
		ClientID:    clientID,
		Description: description,
		Status:      models.StatusNew,
	}

	if err := s.db.Create(order).Error; err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Генерируем токен после создания (чтобы получить ID)
	order.Token = utils.GenerateOrderToken(order.ID)
	if err := s.db.Save(order).Error; err != nil {
		return nil, fmt.Errorf("failed to update order token: %w", err)
	}

	return order, nil
}

// GetOrderByToken получает заказ по токену
func (s *OrderService) GetOrderByToken(token string) (*models.Order, error) {
	var order models.Order
	err := s.db.Preload("Client").Preload("Worker").Where("token = ?", token).First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("заказ не найден")
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &order, nil
}

// GetOrdersByClientID получает заказы клиента
func (s *OrderService) GetOrdersByClientID(clientID uint, activeOnly bool) ([]models.Order, error) {
	var orders []models.Order
	query := s.db.Where("client_id = ?", clientID).Order("created_at DESC")

	if activeOnly {
		query = query.Where("status NOT IN (?)", []models.OrderStatus{models.StatusCompleted, models.StatusCancelled})
	}

	err := query.Find(&orders).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	return orders, nil
}

// GetOrdersQueue получает очередь заказов (только NEW)
func (s *OrderService) GetOrdersQueue() ([]models.Order, error) {
	var orders []models.Order
	err := s.db.Where("status = ?", models.StatusNew).
		Order("created_at ASC").
		Preload("Client").
		Find(&orders).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get orders queue: %w", err)
	}
	return orders, nil
}

// GetAllActiveOrders получает все активные заказы
func (s *OrderService) GetAllActiveOrders() ([]models.Order, error) {
	var orders []models.Order
	err := s.db.Where("status IN (?)", []models.OrderStatus{
		models.StatusNew,
		models.StatusInProgress,
		models.StatusReady,
	}).Order("created_at ASC").
		Preload("Client").
		Preload("Worker").
		Find(&orders).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get active orders: %w", err)
	}
	return orders, nil
}

// TakeOrderInProgress переводит заказ в статус IN_PROGRESS
func (s *OrderService) TakeOrderInProgress(token string, workerID uint) (*models.Order, error) {
	order, err := s.GetOrderByToken(token)
	if err != nil {
		return nil, err
	}

	if !order.CanBeTakenByWorker() {
		return nil, errors.New("заказ не может быть взят в работу (статус: " + string(order.Status) + ")")
	}

	now := time.Now()
	order.Status = models.StatusInProgress
	order.WorkerID = &workerID
	order.StartedAt = &now

	if err := s.db.Save(order).Error; err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	// Загружаем связанные данные
	s.db.Preload("Client").Preload("Worker").First(order, order.ID)

	return order, nil
}

// MarkOrderReady переводит заказ в статус READY
func (s *OrderService) MarkOrderReady(token string, cashierNumber int) (*models.Order, error) {
	order, err := s.GetOrderByToken(token)
	if err != nil {
		return nil, err
	}

	if !order.CanBeMarkedReady() {
		return nil, errors.New("заказ не может быть отмечен как готовый (статус: " + string(order.Status) + ")")
	}

	now := time.Now()
	order.Status = models.StatusReady
	order.ReadyAt = &now
	order.CashierNumber = &cashierNumber

	if err := s.db.Save(order).Error; err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	// Загружаем связанные данные
	s.db.Preload("Client").Preload("Worker").First(order, order.ID)

	return order, nil
}

// CompleteOrder завершает заказ
func (s *OrderService) CompleteOrder(token string) (*models.Order, error) {
	order, err := s.GetOrderByToken(token)
	if err != nil {
		return nil, err
	}

	if !order.CanBeCompleted() {
		return nil, errors.New("заказ не может быть завершен (статус: " + string(order.Status) + ")")
	}

	now := time.Now()
	order.Status = models.StatusCompleted
	order.CompletedAt = &now
	order.CalculateProcessingDuration()

	if err := s.db.Save(order).Error; err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	// Загружаем связанные данные
	s.db.Preload("Client").Preload("Worker").First(order, order.ID)

	return order, nil
}

// CancelOrder отменяет заказ
func (s *OrderService) CancelOrder(token string) (*models.Order, error) {
	order, err := s.GetOrderByToken(token)
	if err != nil {
		return nil, err
	}

	if !order.CanBeCancelled() {
		return nil, errors.New("заказ не может быть отменен (статус: " + string(order.Status) + ")")
	}

	now := time.Now()
	order.Status = models.StatusCancelled
	order.CancelledAt = &now

	if err := s.db.Save(order).Error; err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	return order, nil
}

// GetWorkerCurrentOrders получает текущие заказы работника
func (s *OrderService) GetWorkerCurrentOrders(workerID uint) ([]models.Order, error) {
	var orders []models.Order
	err := s.db.Where("worker_id = ? AND status IN (?)", workerID, []models.OrderStatus{
		models.StatusInProgress,
		models.StatusReady,
	}).Order("created_at ASC").
		Preload("Client").
		Find(&orders).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get worker orders: %w", err)
	}
	return orders, nil
}

// GetQueuePosition получает позицию заказа в очереди
func (s *OrderService) GetQueuePosition(orderID uint) (int, error) {
	var count int64
	err := s.db.Model(&models.Order{}).
		Where("status = ? AND id <= ?", models.StatusNew, orderID).
		Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to get queue position: %w", err)
	}
	return int(count), nil
}


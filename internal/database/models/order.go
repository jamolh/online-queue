package models

import (
	"time"

	"gorm.io/gorm"
)

type OrderStatus string

const (
	StatusNew        OrderStatus = "NEW"
	StatusInProgress OrderStatus = "IN_PROGRESS"
	StatusReady      OrderStatus = "READY"
	StatusCompleted  OrderStatus = "COMPLETED"
	StatusCancelled  OrderStatus = "CANCELLED"
)

type Order struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Token       string         `gorm:"uniqueIndex;type:varchar(50);not null" json:"token"`
	ClientID    uint           `gorm:"not null;index" json:"client_id"`
	WorkerID    *uint          `gorm:"index" json:"worker_id,omitempty"`
	Description string         `gorm:"type:text" json:"description"`
	Status      OrderStatus    `gorm:"type:varchar(20);not null;default:'NEW';index" json:"status"`
	CashierNumber *int         `json:"cashier_number,omitempty"`
	
	// Timestamps для отслеживания этапов
	CreatedAt   time.Time      `json:"created_at"`
	StartedAt   *time.Time     `json:"started_at,omitempty"`
	ReadyAt     *time.Time     `json:"ready_at,omitempty"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	CancelledAt *time.Time     `json:"cancelled_at,omitempty"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Время обработки в секундах
	ProcessingDuration *int `json:"processing_duration,omitempty"`

	// Relationships
	Client       User            `gorm:"foreignKey:ClientID" json:"client,omitempty"`
	Worker       *User           `gorm:"foreignKey:WorkerID" json:"worker,omitempty"`
	Notifications []Notification `gorm:"foreignKey:OrderID" json:"notifications,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}

// GetProcessingTime возвращает время обработки заказа в секундах
func (o *Order) GetProcessingTime() int {
	if o.ProcessingDuration != nil {
		return *o.ProcessingDuration
	}

	if o.StartedAt != nil && o.CompletedAt != nil {
		duration := int(o.CompletedAt.Sub(*o.StartedAt).Seconds())
		return duration
	}

	return 0
}

// CalculateProcessingDuration вычисляет и устанавливает время обработки
func (o *Order) CalculateProcessingDuration() {
	if o.StartedAt != nil && o.CompletedAt != nil {
		duration := int(o.CompletedAt.Sub(*o.StartedAt).Seconds())
		o.ProcessingDuration = &duration
	}
}

// IsActive проверяет активен ли заказ
func (o *Order) IsActive() bool {
	return o.Status != StatusCompleted && o.Status != StatusCancelled
}

// CanBeTakenByWorker проверяет может ли заказ быть взят в работу
func (o *Order) CanBeTakenByWorker() bool {
	return o.Status == StatusNew
}

// CanBeMarkedReady проверяет может ли заказ быть отмечен как готовый
func (o *Order) CanBeMarkedReady() bool {
	return o.Status == StatusInProgress
}

// CanBeCompleted проверяет может ли заказ быть завершен
func (o *Order) CanBeCompleted() bool {
	return o.Status == StatusReady
}

// CanBeCancelled проверяет может ли заказ быть отменен
func (o *Order) CanBeCancelled() bool {
	return o.Status == StatusNew || o.Status == StatusInProgress
}


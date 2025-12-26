package models

import (
	"time"

	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationOrderTaken     NotificationType = "ORDER_TAKEN"
	NotificationOrderReady     NotificationType = "ORDER_READY"
	NotificationOrderCompleted NotificationType = "ORDER_COMPLETED"
	NotificationOrderCancelled NotificationType = "ORDER_CANCELLED"
	NotificationGeneral        NotificationType = "GENERAL"
)

type Notification struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	UserID    uint             `gorm:"not null;index" json:"user_id"`
	OrderID   *uint            `gorm:"index" json:"order_id,omitempty"`
	Type      NotificationType `gorm:"type:varchar(50);not null" json:"type"`
	Message   string           `gorm:"type:text;not null" json:"message"`
	IsRead    bool             `gorm:"default:false" json:"is_read"`
	SentAt    time.Time        `gorm:"not null" json:"sent_at"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	DeletedAt gorm.DeletedAt   `gorm:"index" json:"-"`

	// Relationships
	User  User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Order *Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`
}

func (Notification) TableName() string {
	return "notifications"
}

// MarkAsRead помечает уведомление как прочитанное
func (n *Notification) MarkAsRead() {
	n.IsRead = true
}


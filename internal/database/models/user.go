package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleClient UserRole = "client"
	RoleWorker UserRole = "worker"
	RoleAdmin  UserRole = "admin"
)

type User struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	TelegramID int64          `gorm:"uniqueIndex;not null" json:"telegram_id"`
	Username   string         `gorm:"type:varchar(255)" json:"username"`
	FirstName  string         `gorm:"type:varchar(255);not null" json:"first_name"`
	LastName   string         `gorm:"type:varchar(255)" json:"last_name"`
	Phone      string         `gorm:"type:varchar(50)" json:"phone"`
	Role       UserRole       `gorm:"type:varchar(20);not null;default:'client'" json:"role"`
	WorkerPIN  string         `gorm:"type:varchar(10)" json:"worker_pin,omitempty"`
	IsActive   bool           `gorm:"default:true" json:"is_active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Orders       []Order       `gorm:"foreignKey:ClientID" json:"orders,omitempty"`
	WorkerOrders []Order       `gorm:"foreignKey:WorkerID" json:"worker_orders,omitempty"`
	WorkerStats  []WorkerStats `gorm:"foreignKey:WorkerID" json:"worker_stats,omitempty"`
	Notifications []Notification `gorm:"foreignKey:UserID" json:"notifications,omitempty"`
}

func (User) TableName() string {
	return "users"
}

// IsWorker проверяет является ли пользователь работником
func (u *User) IsWorker() bool {
	return u.Role == RoleWorker || u.Role == RoleAdmin
}

// IsAdmin проверяет является ли пользователь администратором
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// FullName возвращает полное имя пользователя
func (u *User) FullName() string {
	if u.LastName != "" {
		return u.FirstName + " " + u.LastName
	}
	return u.FirstName
}


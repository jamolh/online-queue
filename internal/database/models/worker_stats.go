package models

import (
	"time"

	"gorm.io/gorm"
)

type WorkerStats struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	WorkerID               uint           `gorm:"not null;index" json:"worker_id"`
	Date                   time.Time      `gorm:"type:date;not null;index" json:"date"`
	OrdersCompleted        int            `gorm:"default:0" json:"orders_completed"`
	TotalProcessingTime    int            `gorm:"default:0" json:"total_processing_time"`    // в секундах
	AverageProcessingTime  int            `gorm:"default:0" json:"average_processing_time"`  // в секундах
	FastestOrder           *int           `json:"fastest_order,omitempty"`                   // в секундах
	SlowestOrder           *int           `json:"slowest_order,omitempty"`                   // в секундах
	RatingPoints           float64        `gorm:"type:decimal(10,2);default:0" json:"rating_points"`
	OrdersCancelled        int            `gorm:"default:0" json:"orders_cancelled"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Worker User `gorm:"foreignKey:WorkerID" json:"worker,omitempty"`
}

func (WorkerStats) TableName() string {
	return "worker_stats"
}

// UpdateStats обновляет статистику после завершения заказа
func (ws *WorkerStats) UpdateStats(processingTime int) {
	ws.OrdersCompleted++
	ws.TotalProcessingTime += processingTime

	// Обновляем среднее время
	if ws.OrdersCompleted > 0 {
		ws.AverageProcessingTime = ws.TotalProcessingTime / ws.OrdersCompleted
	}

	// Обновляем самый быстрый заказ
	if ws.FastestOrder == nil || processingTime < *ws.FastestOrder {
		ws.FastestOrder = &processingTime
	}

	// Обновляем самый медленный заказ
	if ws.SlowestOrder == nil || processingTime > *ws.SlowestOrder {
		ws.SlowestOrder = &processingTime
	}
}

// CalculateRating вычисляет рейтинг на основе конфигурации
func (ws *WorkerStats) CalculateRating(config RatingConfig) {
	rating := float64(ws.OrdersCompleted * config.PointsPerOrder)

	// Вычитаем штраф за среднее время
	if ws.AverageProcessingTime > 0 {
		rating -= float64(ws.AverageProcessingTime) / 60.0
	}

	// Добавляем бонусы за скорость
	if ws.AverageProcessingTime > 0 && ws.AverageProcessingTime < 300 { // < 5 минут
		rating += float64(ws.OrdersCompleted * config.BonusFast5Min)
	} else if ws.AverageProcessingTime > 0 && ws.AverageProcessingTime < 600 { // < 10 минут
		rating += float64(ws.OrdersCompleted * config.BonusFast10Min)
	}

	// Бонус за количество заказов
	if ws.OrdersCompleted > 50 {
		rating += float64(config.Bonus50OrdersDay)
	}

	// Штраф за медленную обработку
	if ws.AverageProcessingTime > 1800 { // > 30 минут
		rating += float64(config.PenaltySlow30Min)
	}

	// Штраф за отмененные заказы
	if ws.OrdersCancelled > 3 {
		rating += float64(config.Penalty3CancelledDay)
	}

	ws.RatingPoints = rating
}

type RatingConfig struct {
	PointsPerOrder       int
	BonusFast5Min        int
	BonusFast10Min       int
	Bonus50OrdersDay     int
	Bonus200OrdersWeek   int
	PenaltySlow30Min     int
	Penalty3CancelledDay int
}


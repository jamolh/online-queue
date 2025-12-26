package services

import (
	"fmt"
	"time"

	"github.com/jamolh/online-queue/internal/config"
	"github.com/jamolh/online-queue/internal/database/models"
	"github.com/jamolh/online-queue/pkg/utils"
	"gorm.io/gorm"
)

type AnalyticsService struct {
	db           *gorm.DB
	ratingConfig config.RatingConfig
}

func NewAnalyticsService(db *gorm.DB, ratingConfig config.RatingConfig) *AnalyticsService {
	return &AnalyticsService{
		db:           db,
		ratingConfig: ratingConfig,
	}
}

// UpdateWorkerStats обновляет статистику работника после завершения заказа
func (s *AnalyticsService) UpdateWorkerStats(order *models.Order) error {
	if order.WorkerID == nil || order.Status != models.StatusCompleted {
		return nil
	}

	date := utils.GetStartOfDay(time.Now())

	// Получаем или создаем статистику за сегодня
	var stats models.WorkerStats
	err := s.db.Where("worker_id = ? AND date = ?", *order.WorkerID, date).First(&stats).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			stats = models.WorkerStats{
				WorkerID: *order.WorkerID,
				Date:     date,
			}
		} else {
			return fmt.Errorf("failed to get worker stats: %w", err)
		}
	}

	// Обновляем статистику
	processingTime := order.GetProcessingTime()
	stats.UpdateStats(processingTime)

	// Вычисляем рейтинг
	ratingConfig := models.RatingConfig{
		PointsPerOrder:       s.ratingConfig.PointsPerOrder,
		BonusFast5Min:        s.ratingConfig.BonusFast5Min,
		BonusFast10Min:       s.ratingConfig.BonusFast10Min,
		Bonus50OrdersDay:     s.ratingConfig.Bonus50OrdersDay,
		Bonus200OrdersWeek:   s.ratingConfig.Bonus200OrdersWeek,
		PenaltySlow30Min:     s.ratingConfig.PenaltySlow30Min,
		Penalty3CancelledDay: s.ratingConfig.Penalty3CancelledDay,
	}
	stats.CalculateRating(ratingConfig)

	// Сохраняем статистику
	if err := s.db.Save(&stats).Error; err != nil {
		return fmt.Errorf("failed to save worker stats: %w", err)
	}

	return nil
}

// UpdateCancelledOrder обновляет статистику отмененных заказов
func (s *AnalyticsService) UpdateCancelledOrder(order *models.Order) error {
	if order.WorkerID == nil || order.Status != models.StatusCancelled {
		return nil
	}

	date := utils.GetStartOfDay(time.Now())

	var stats models.WorkerStats
	err := s.db.Where("worker_id = ? AND date = ?", *order.WorkerID, date).First(&stats).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			stats = models.WorkerStats{
				WorkerID: *order.WorkerID,
				Date:     date,
			}
		} else {
			return fmt.Errorf("failed to get worker stats: %w", err)
		}
	}

	stats.OrdersCancelled++

	// Пересчитываем рейтинг
	ratingConfig := models.RatingConfig{
		PointsPerOrder:       s.ratingConfig.PointsPerOrder,
		BonusFast5Min:        s.ratingConfig.BonusFast5Min,
		BonusFast10Min:       s.ratingConfig.BonusFast10Min,
		Bonus50OrdersDay:     s.ratingConfig.Bonus50OrdersDay,
		Bonus200OrdersWeek:   s.ratingConfig.Bonus200OrdersWeek,
		PenaltySlow30Min:     s.ratingConfig.PenaltySlow30Min,
		Penalty3CancelledDay: s.ratingConfig.Penalty3CancelledDay,
	}
	stats.CalculateRating(ratingConfig)

	if err := s.db.Save(&stats).Error; err != nil {
		return fmt.Errorf("failed to save worker stats: %w", err)
	}

	return nil
}

// GetWorkerStatsForPeriod получает статистику работника за период
func (s *AnalyticsService) GetWorkerStatsForPeriod(workerID uint, startDate, endDate time.Time) ([]models.WorkerStats, error) {
	var stats []models.WorkerStats
	err := s.db.Where("worker_id = ? AND date BETWEEN ? AND ?", workerID, startDate, endDate).
		Order("date DESC").
		Find(&stats).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get worker stats: %w", err)
	}
	return stats, nil
}

// GetWorkerDailyStats получает статистику работника за день
func (s *AnalyticsService) GetWorkerDailyStats(workerID uint, date time.Time) (*models.WorkerStats, error) {
	startOfDay := utils.GetStartOfDay(date)

	var stats models.WorkerStats
	err := s.db.Where("worker_id = ? AND date = ?", workerID, startOfDay).First(&stats).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get worker stats: %w", err)
	}
	return &stats, nil
}

// GetTopWorkersByPeriod получает топ работников за период
func (s *AnalyticsService) GetTopWorkersByPeriod(startDate, endDate time.Time, limit int) ([]WorkerRating, error) {
	var results []WorkerRating

	err := s.db.Model(&models.WorkerStats{}).
		Select("worker_id, SUM(orders_completed) as total_orders, AVG(average_processing_time) as avg_time, SUM(rating_points) as total_rating").
		Where("date BETWEEN ? AND ?", startDate, endDate).
		Group("worker_id").
		Order("total_rating DESC").
		Limit(limit).
		Scan(&results).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get top workers: %w", err)
	}

	// Загружаем информацию о работниках
	for i := range results {
		var user models.User
		if err := s.db.First(&user, results[i].WorkerID).Error; err == nil {
			results[i].WorkerName = user.FullName()
		}
	}

	return results, nil
}

// GetDailyRating получает рейтинг за день
func (s *AnalyticsService) GetDailyRating(date time.Time, limit int) ([]WorkerRating, error) {
	startOfDay := utils.GetStartOfDay(date)
	endOfDay := utils.GetEndOfDay(date)
	return s.GetTopWorkersByPeriod(startOfDay, endOfDay, limit)
}

// GetWeeklyRating получает рейтинг за неделю
func (s *AnalyticsService) GetWeeklyRating(date time.Time, limit int) ([]WorkerRating, error) {
	startOfWeek := utils.GetStartOfWeek(date)
	endOfWeek := startOfWeek.AddDate(0, 0, 6)
	endOfWeek = utils.GetEndOfDay(endOfWeek)
	return s.GetTopWorkersByPeriod(startOfWeek, endOfWeek, limit)
}

// GetMonthlyRating получает рейтинг за месяц
func (s *AnalyticsService) GetMonthlyRating(date time.Time, limit int) ([]WorkerRating, error) {
	startOfMonth := utils.GetStartOfMonth(date)
	endOfMonth := startOfMonth.AddDate(0, 1, -1)
	endOfMonth = utils.GetEndOfDay(endOfMonth)
	return s.GetTopWorkersByPeriod(startOfMonth, endOfMonth, limit)
}

// GetGeneralAnalytics получает общую аналитику
func (s *AnalyticsService) GetGeneralAnalytics(startDate, endDate time.Time) (*GeneralAnalytics, error) {
	analytics := &GeneralAnalytics{
		Period: fmt.Sprintf("%s - %s", utils.FormatTime(startDate), utils.FormatTime(endDate)),
	}

	// Общее количество заказов
	var totalOrders int64
	s.db.Model(&models.Order{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Count(&totalOrders)
	analytics.TotalOrders = int(totalOrders)

	// Завершенные заказы
	var completedOrders int64
	s.db.Model(&models.Order{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startDate, endDate, models.StatusCompleted).
		Count(&completedOrders)
	analytics.CompletedOrders = int(completedOrders)

	// Отмененные заказы
	var cancelledOrders int64
	s.db.Model(&models.Order{}).
		Where("created_at BETWEEN ? AND ? AND status = ?", startDate, endDate, models.StatusCancelled).
		Count(&cancelledOrders)
	analytics.CancelledOrders = int(cancelledOrders)

	// Активные заказы
	var activeOrders int64
	s.db.Model(&models.Order{}).
		Where("status IN (?)", []models.OrderStatus{models.StatusNew, models.StatusInProgress, models.StatusReady}).
		Count(&activeOrders)
	analytics.ActiveOrders = int(activeOrders)

	// Среднее время обработки
	var avgTime float64
	s.db.Model(&models.Order{}).
		Select("AVG(processing_duration)").
		Where("created_at BETWEEN ? AND ? AND status = ? AND processing_duration IS NOT NULL", startDate, endDate, models.StatusCompleted).
		Scan(&avgTime)
	analytics.AverageProcessingTime = int(avgTime)

	// Процент выполненных заказов
	if analytics.TotalOrders > 0 {
		analytics.CompletionRate = float64(analytics.CompletedOrders) / float64(analytics.TotalOrders) * 100
	}

	return analytics, nil
}

type WorkerRating struct {
	WorkerID     uint    `json:"worker_id"`
	WorkerName   string  `json:"worker_name"`
	TotalOrders  int     `json:"total_orders"`
	AvgTime      float64 `json:"avg_time"`
	TotalRating  float64 `json:"total_rating"`
}

type GeneralAnalytics struct {
	Period                 string  `json:"period"`
	TotalOrders            int     `json:"total_orders"`
	CompletedOrders        int     `json:"completed_orders"`
	CancelledOrders        int     `json:"cancelled_orders"`
	ActiveOrders           int     `json:"active_orders"`
	AverageProcessingTime  int     `json:"average_processing_time"`
	CompletionRate         float64 `json:"completion_rate"`
}


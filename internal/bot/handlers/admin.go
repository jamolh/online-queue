package handlers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jamolh/online-queue/internal/services"
	"github.com/jamolh/online-queue/pkg/utils"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandleAddWorker обрабатывает команду /add_worker
func (h *Handlers) HandleAddWorker(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsAdmin() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только администраторам.")
		return
	}

	h.sendMessage(message.Chat.ID,
		"👤 <b>Добавление работника</b>\n\n"+
			"Для добавления работника:\n"+
			"1. Попросите его начать диалог с ботом (/start)\n"+
			"2. Узнайте его Telegram ID\n"+
			"3. Используйте команду для повышения до работника\n\n"+
			"Или используйте /list_workers для просмотра существующих пользователей.",
	)
}

// HandleRemoveWorker обрабатывает команду /remove_worker
func (h *Handlers) HandleRemoveWorker(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsAdmin() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только администраторам.")
		return
	}

	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /remove_worker &lt;ID работника&gt;\n\nНапример: /remove_worker 123")
		return
	}

	workerID, err := strconv.ParseUint(args[1], 10, 32)
	if err != nil {
		h.sendMessage(message.Chat.ID, "❌ Неверный ID работника.")
		return
	}

	err = h.userService.RemoveWorker(uint(workerID))
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	h.sendMessage(message.Chat.ID, fmt.Sprintf("✅ Работник с ID %d деактивирован.", workerID))
}

// HandleListWorkers обрабатывает команду /list_workers
func (h *Handlers) HandleListWorkers(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsAdmin() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только администраторам.")
		return
	}

	workers, err := h.userService.GetAllWorkers()
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	if len(workers) == 0 {
		h.sendMessage(message.Chat.ID, "Список работников пуст.")
		return
	}

	responseText := fmt.Sprintf("👥 <b>Список работников (%d):</b>\n\n", len(workers))

	for i, worker := range workers {
		responseText += fmt.Sprintf(
			"%d. <b>%s</b>\n"+
				"   ID: <code>%d</code>\n"+
				"   Username: @%s\n"+
				"   Роль: %s\n"+
				"   PIN: <code>%s</code>\n\n",
			i+1,
			worker.FullName(),
			worker.ID,
			worker.Username,
			h.getRoleText(worker.Role),
			worker.WorkerPIN,
		)
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleRating обрабатывает команду /rating
func (h *Handlers) HandleRating(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsAdmin() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только администраторам.")
		return
	}

	args := strings.Fields(message.Text)
	period := "day"
	if len(args) >= 2 {
		period = strings.ToLower(args[1])
	}

	var rating []services.WorkerRating
	var err error
	var periodText string

	switch period {
	case "day", "today":
		rating, err = h.analyticsService.GetDailyRating(time.Now(), 10)
		periodText = "сегодня"
	case "week":
		rating, err = h.analyticsService.GetWeeklyRating(time.Now(), 10)
		periodText = "за неделю"
	case "month":
		rating, err = h.analyticsService.GetMonthlyRating(time.Now(), 10)
		periodText = "за месяц"
	default:
		h.sendMessage(message.Chat.ID, "❌ Использование: /rating [day|week|month]\n\nНапример: /rating day")
		return
	}

	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	if len(rating) == 0 {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("📊 Нет данных для рейтинга %s.", periodText))
		return
	}

	responseText := fmt.Sprintf("🏆 <b>Рейтинг работников %s:</b>\n\n", periodText)

	medals := []string{"🥇", "🥈", "🥉"}

	for i, worker := range rating {
		medal := ""
		if i < 3 {
			medal = medals[i] + " "
		}

		avgTime := utils.FormatDuration(int(worker.AvgTime))

		responseText += fmt.Sprintf(
			"%s%d. <b>%s</b>\n"+
				"   Баллов: <b>%.2f</b>\n"+
				"   Заказов: %d\n"+
				"   Среднее время: %s\n\n",
			medal,
			i+1,
			worker.WorkerName,
			worker.TotalRating,
			worker.TotalOrders,
			avgTime,
		)
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleWorkerStats обрабатывает команду /worker_stats
func (h *Handlers) HandleWorkerStats(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsAdmin() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только администраторам.")
		return
	}

	args := strings.Fields(message.Text)
	if len(args) < 2 {
		h.sendMessage(message.Chat.ID, "❌ Использование: /worker_stats &lt;ID работника&gt; [day|week|month]\n\nНапример: /worker_stats 123 week")
		return
	}

	workerID, err := strconv.ParseUint(args[1], 10, 32)
	if err != nil {
		h.sendMessage(message.Chat.ID, "❌ Неверный ID работника.")
		return
	}

	// Получаем информацию о работнике
	worker, err := h.userService.GetUserByID(uint(workerID))
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Работник не найден: %v", err))
		return
	}

	if !worker.IsWorker() {
		h.sendMessage(message.Chat.ID, "❌ Указанный пользователь не является работником.")
		return
	}

	period := "week"
	if len(args) >= 3 {
		period = strings.ToLower(args[2])
	}

	var startDate, endDate time.Time
	var periodText string

	switch period {
	case "day", "today":
		startDate = utils.GetStartOfDay(time.Now())
		endDate = utils.GetEndOfDay(time.Now())
		periodText = "за сегодня"
	case "week":
		startDate = utils.GetStartOfWeek(time.Now())
		endDate = utils.GetEndOfDay(time.Now())
		periodText = "за неделю"
	case "month":
		startDate = utils.GetStartOfMonth(time.Now())
		endDate = utils.GetEndOfDay(time.Now())
		periodText = "за месяц"
	default:
		h.sendMessage(message.Chat.ID, "❌ Неверный период. Используйте: day, week или month")
		return
	}

	stats, err := h.analyticsService.GetWorkerStatsForPeriod(uint(workerID), startDate, endDate)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	responseText := fmt.Sprintf("📊 <b>Статистика работника %s</b>\n", periodText)
	responseText += fmt.Sprintf("<b>Имя:</b> %s\n\n", worker.FullName())

	if len(stats) == 0 {
		responseText += "Нет данных за выбранный период."
	} else {
		totalOrders := 0
		totalTime := 0
		totalRating := 0.0
		totalCancelled := 0

		for _, s := range stats {
			totalOrders += s.OrdersCompleted
			totalTime += s.TotalProcessingTime
			totalRating += s.RatingPoints
			totalCancelled += s.OrdersCancelled
		}

		avgTime := 0
		if totalOrders > 0 {
			avgTime = totalTime / totalOrders
		}

		responseText += fmt.Sprintf(
			"Обработано заказов: <b>%d</b>\n"+
				"Среднее время: <b>%s</b>\n"+
				"Всего баллов: <b>%.2f</b>\n",
			totalOrders,
			utils.FormatDuration(avgTime),
			totalRating,
		)

		if totalCancelled > 0 {
			responseText += fmt.Sprintf("Отменено: %d\n", totalCancelled)
		}

		// Добавляем детали по дням (последние 7 дней для недели/месяца)
		if len(stats) > 1 {
			responseText += "\n<b>Детали по дням:</b>\n"
			limit := len(stats)
			if limit > 7 {
				limit = 7
			}
			for i := 0; i < limit && i < len(stats); i++ {
				s := stats[i]
				responseText += fmt.Sprintf(
					"%s: %d заказов, %.2f баллов\n",
					utils.FormatTime(s.Date),
					s.OrdersCompleted,
					s.RatingPoints,
				)
			}
		}
	}

	h.sendMessage(message.Chat.ID, responseText)
}

// HandleAnalytics обрабатывает команду /analytics
func (h *Handlers) HandleAnalytics(message *tgbotapi.Message, userCtx *UserContext) {
	if !userCtx.User.IsAdmin() {
		h.sendMessage(message.Chat.ID, "❌ Эта команда доступна только администраторам.")
		return
	}

	args := strings.Fields(message.Text)
	period := "day"
	if len(args) >= 2 {
		period = strings.ToLower(args[1])
	}

	var startDate, endDate time.Time
	var periodText string

	switch period {
	case "day", "today":
		startDate = utils.GetStartOfDay(time.Now())
		endDate = utils.GetEndOfDay(time.Now())
		periodText = "за сегодня"
	case "week":
		startDate = utils.GetStartOfWeek(time.Now())
		endDate = utils.GetEndOfDay(time.Now())
		periodText = "за неделю"
	case "month":
		startDate = utils.GetStartOfMonth(time.Now())
		endDate = utils.GetEndOfDay(time.Now())
		periodText = "за месяц"
	default:
		h.sendMessage(message.Chat.ID, "❌ Использование: /analytics [day|week|month]\n\nНапример: /analytics week")
		return
	}

	analytics, err := h.analyticsService.GetGeneralAnalytics(startDate, endDate)
	if err != nil {
		h.sendMessage(message.Chat.ID, fmt.Sprintf("❌ Ошибка: %v", err))
		return
	}

	responseText := fmt.Sprintf("📈 <b>Общая аналитика %s:</b>\n\n", periodText)

	responseText += fmt.Sprintf(
		"Всего заказов: <b>%d</b>\n"+
			"Завершено: <b>%d</b> (%.1f%%)\n"+
			"Отменено: <b>%d</b>\n"+
			"Активных: <b>%d</b>\n\n",
		analytics.TotalOrders,
		analytics.CompletedOrders,
		analytics.CompletionRate,
		analytics.CancelledOrders,
		analytics.ActiveOrders,
	)

	if analytics.AverageProcessingTime > 0 {
		responseText += fmt.Sprintf(
			"Среднее время обработки: <b>%s</b>\n",
			utils.FormatDuration(analytics.AverageProcessingTime),
		)
	}

	h.sendMessage(message.Chat.ID, responseText)
}


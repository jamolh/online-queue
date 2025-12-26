package utils

import (
	"fmt"
	"time"
)

// FormatDuration форматирует длительность в читаемый вид
func FormatDuration(seconds int) string {
	duration := time.Duration(seconds) * time.Second

	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	secs := int(duration.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dч %dм %dс", hours, minutes, secs)
	} else if minutes > 0 {
		return fmt.Sprintf("%dм %dс", minutes, secs)
	}
	return fmt.Sprintf("%dс", secs)
}

// FormatTime форматирует время в читаемый вид
func FormatTime(t time.Time) string {
	return t.Format("02.01.2006 15:04")
}

// GetStartOfDay возвращает начало дня для указанной даты
func GetStartOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

// GetEndOfDay возвращает конец дня для указанной даты
func GetEndOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 23, 59, 59, 999999999, t.Location())
}

// GetStartOfWeek возвращает начало недели (понедельник)
func GetStartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // Воскресенье считаем последним днем недели
	}
	return GetStartOfDay(t.AddDate(0, 0, -weekday+1))
}

// GetStartOfMonth возвращает начало месяца
func GetStartOfMonth(t time.Time) time.Time {
	year, month, _ := t.Date()
	return time.Date(year, month, 1, 0, 0, 0, 0, t.Location())
}


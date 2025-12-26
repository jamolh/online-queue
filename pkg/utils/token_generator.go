package utils

import (
	"fmt"
	"time"
)

// GenerateOrderToken генерирует уникальный токен для заказа
// Формат: ORD-YYYY-NNNNN
func GenerateOrderToken(orderID uint) string {
	year := time.Now().Year()
	return fmt.Sprintf("ORD-%d-%05d", year, orderID)
}

// GenerateWorkerPIN генерирует PIN-код для работника
func GenerateWorkerPIN(workerID uint) string {
	return fmt.Sprintf("%04d", workerID)
}


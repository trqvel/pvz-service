package models

import "time"

// OrderHistoryItem - Элемент истории изменения статуса заказа
// Используется для отслеживания всех изменений статуса заказа с временными метками
type OrderHistoryItem struct {
	OrderID   string    `json:"order_id"`
	Status    Status    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

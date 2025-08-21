package models

import "time"

// Status - Статус заказа
// Определяет текущее состояние заказа в системе
type Status string

const (
	StatusNew       Status = "NEW"
	StatusIssued    Status = "ISSUED"
	StatusReturned  Status = "RETURNED"
	StatusCompleted Status = "COMPLETED"
)

// PackageType - Тип упаковки заказа
// Определяет способ упаковки товара при выдаче
type PackageType string

const (
	PackageNone    PackageType = ""
	PackageBag     PackageType = "bag"
	PackageBox     PackageType = "box"
	PackageFilm    PackageType = "envelope"
	PackageBagFilm PackageType = "bag+envelope"
	PackageBoxFilm PackageType = "box+envelope"
)

// Order - Модель заказа в системе
// Содержит всю информацию о заказе, включая идентификаторы, статус, сроки и параметры
type Order struct {
	ID         string      `json:"id"`
	UserID     string      `json:"user_id"`
	ExpiresAt  time.Time   `json:"expires_at"`
	Status     Status      `json:"status"`
	CreatedAt  time.Time   `json:"created_at"`
	ReturnedAt *time.Time  `json:"returned_at,omitempty"`
	Package    PackageType `json:"package,omitempty"`
	Weight     float64     `json:"weight,omitempty"`
	Price      float64     `json:"price,omitempty"`
}

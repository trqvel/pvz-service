package repository

import (
	"context"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
)

// OrderRepository - интерфейс для хранилища заказов.
// Определяет методы для сохранения, обновления и получения заказов из хранилища.
type OrderRepository interface {
	Save(ctx context.Context, order models.Order) error
	SaveBatch(ctx context.Context, batch []models.Order) error
	Update(ctx context.Context, order models.Order) error
	Find(ctx context.Context, id string) (*models.Order, error)
	ListByUser(ctx context.Context, userID string) ([]*models.Order, error)
	ListReturns(ctx context.Context) ([]*models.Order, error)
	History(ctx context.Context) ([]models.OrderHistoryItem, error)
	HistoryByOrder(ctx context.Context, id string) ([]models.OrderHistoryItem, error)
}

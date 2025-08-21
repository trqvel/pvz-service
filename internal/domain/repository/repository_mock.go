package repository

import (
	"context"
	"time"

	minimock "github.com/gojuno/minimock/v3"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
)

type OrderRepositoryMock struct {
	t minimock.Tester

	SaveFunc           func(ctx context.Context, order models.Order) error
	SaveBatchFunc      func(ctx context.Context, batch []models.Order) error
	UpdateFunc         func(ctx context.Context, order models.Order) error
	FindFunc           func(ctx context.Context, id string) (*models.Order, error)
	ListByUserFunc     func(ctx context.Context, userID string) ([]*models.Order, error)
	ListReturnsFunc    func(ctx context.Context) ([]*models.Order, error)
	HistoryFunc        func(ctx context.Context) ([]models.OrderHistoryItem, error)
	HistoryByOrderFunc func(ctx context.Context, id string) ([]models.OrderHistoryItem, error)
}

func NewOrderRepositoryMock(t minimock.Tester) *OrderRepositoryMock {
	m := &OrderRepositoryMock{t: t}
	if ctrl, ok := t.(*minimock.Controller); ok {
		ctrl.RegisterMocker(m)
	}
	return m
}

func (m *OrderRepositoryMock) MinimockFinish() {}

func (m *OrderRepositoryMock) MinimockWait(_ time.Duration) {}

func (m *OrderRepositoryMock) Save(ctx context.Context, order models.Order) error {
	if m.SaveFunc == nil {
		m.t.Fatalf("unexpected call to Save")
		return nil
	}
	return m.SaveFunc(ctx, order)
}

func (m *OrderRepositoryMock) SaveBatch(ctx context.Context, batch []models.Order) error {
	if m.SaveBatchFunc == nil {
		m.t.Fatalf("unexpected call to SaveBatch")
		return nil
	}
	return m.SaveBatchFunc(ctx, batch)
}

func (m *OrderRepositoryMock) Update(ctx context.Context, order models.Order) error {
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected call to Update")
		return nil
	}
	return m.UpdateFunc(ctx, order)
}

func (m *OrderRepositoryMock) Find(ctx context.Context, id string) (*models.Order, error) {
	if m.FindFunc == nil {
		m.t.Fatalf("unexpected call to Find")
		return nil, nil
	}
	return m.FindFunc(ctx, id)
}

func (m *OrderRepositoryMock) ListByUser(ctx context.Context, userID string) ([]*models.Order, error) {
	if m.ListByUserFunc == nil {
		m.t.Fatalf("unexpected call to ListByUser")
		return nil, nil
	}
	return m.ListByUserFunc(ctx, userID)
}

func (m *OrderRepositoryMock) ListReturns(ctx context.Context) ([]*models.Order, error) {
	if m.ListReturnsFunc == nil {
		m.t.Fatalf("unexpected call to ListReturns")
		return nil, nil
	}
	return m.ListReturnsFunc(ctx)
}

func (m *OrderRepositoryMock) History(ctx context.Context) ([]models.OrderHistoryItem, error) {
	if m.HistoryFunc == nil {
		m.t.Fatalf("unexpected call to History")
		return nil, nil
	}
	return m.HistoryFunc(ctx)
}

func (m *OrderRepositoryMock) HistoryByOrder(ctx context.Context, id string) ([]models.OrderHistoryItem, error) {
	if m.HistoryByOrderFunc == nil {
		m.t.Fatalf("unexpected call to HistoryByOrder")
		return nil, nil
	}
	return m.HistoryByOrderFunc(ctx, id)
}

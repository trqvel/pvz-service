package services

import (
	"context"
	"sync"
	"time"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
	"gitlab.ozon.dev/trqvel/homework/internal/metrics"
	"gitlab.ozon.dev/trqvel/homework/internal/workerpool"
)

type Service struct {
	repo repository.OrderRepository
	now  func() time.Time
	pool *workerpool.Pool
}

func New(repo repository.OrderRepository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func NewWithPool(repo repository.OrderRepository, pool *workerpool.Pool) *Service {
	return &Service{repo: repo, now: time.Now, pool: pool}
}

func (s *Service) Accept(ctx context.Context, orderID, userID string, expires time.Time, weight, price float64, packageType models.PackageType) (float64, error) {
	if orderID == "" || userID == "" || !expires.After(s.now()) || weight <= 0 || price <= 0 {
		return 0, errdefs.ErrValidationFailed
	}

	finalPrice := price
	if packageType != "" {
		strategy, err := Factory(packageType)
		if err != nil {
			return 0, err
		}
		finalPrice, err = strategy.Apply(weight, price)
		if err != nil {
			return 0, err
		}
	}

	order := models.Order{
		ID:        orderID,
		UserID:    userID,
		ExpiresAt: expires,
		Status:    models.StatusNew,
		CreatedAt: s.now(),
		Package:   packageType,
		Weight:    weight,
		Price:     finalPrice,
	}

	if err := s.repo.Save(ctx, order); err != nil {
		return 0, err
	}
	return finalPrice, nil
}

func (s *Service) ReturnCourier(ctx context.Context, orderID string) error {
	orderPtr, err := s.repo.Find(ctx, orderID)
	if err != nil {
		return err
	}
	if orderPtr.Status == models.StatusIssued {
		return errdefs.ErrOrderIssued
	}
	if orderPtr.Status == models.StatusNew && s.now().Before(orderPtr.ExpiresAt) {
		return errdefs.ErrStorageExpired
	}
	orderPtr.Status = models.StatusCompleted
	return s.repo.Update(ctx, *orderPtr)
}

func (s *Service) withPool(fn func(p *workerpool.Pool)) {
	if s.pool != nil {
		fn(s.pool)
		return
	}
	p := workerpool.New(workerpool.DefaultSize())
	defer p.Stop()
	fn(p)
}

func (s *Service) Issue(ctx context.Context, userID string, ids []string) ([]string, map[string]error) {
	successOrders := make([]string, 0, len(ids))
	errors := make(map[string]error, len(ids))

	var mu sync.Mutex
	s.withPool(func(p *workerpool.Pool) {
		for _, id := range ids {
			id := id
			p.SubmitCtx(ctx, func() {
				orderPtr, err := s.repo.Find(ctx, id)
				if err != nil {
					mu.Lock()
					errors[id] = err
					mu.Unlock()
					return
				}
				if orderPtr.UserID != userID {
					mu.Lock()
					errors[id] = errdefs.ErrDifferentUsers
					mu.Unlock()
					return
				}
				if s.now().After(orderPtr.ExpiresAt) {
					mu.Lock()
					errors[id] = errdefs.ErrStorageExpired
					mu.Unlock()
					return
				}
				if orderPtr.Status != models.StatusNew {
					mu.Lock()
					errors[id] = errdefs.ErrValidationFailed
					mu.Unlock()
					return
				}
				orderPtr.Status = models.StatusIssued
				if err := s.repo.Update(ctx, *orderPtr); err != nil {
					mu.Lock()
					errors[id] = err
					mu.Unlock()
					return
				}
				mu.Lock()
				successOrders = append(successOrders, id)
				metrics.OrdersIssuedTotal.Inc()
				mu.Unlock()
			})
		}
		p.Wait()
	})

	return successOrders, errors
}

func (s *Service) ClientReturn(ctx context.Context, userID string, ids []string) ([]string, map[string]error) {
	successOrders := make([]string, 0, len(ids))
	errors := make(map[string]error, len(ids))

	history, err := s.repo.History(ctx)
	if err != nil {
		history = []models.OrderHistoryItem{}
	}
	findIssue := func(id string) time.Time {
		for i := len(history) - 1; i >= 0; i-- {
			if history[i].OrderID == id && history[i].Status == models.StatusIssued {
				return history[i].Timestamp
			}
		}
		return time.Time{}
	}

	var mu sync.Mutex
	s.withPool(func(p *workerpool.Pool) {
		for _, id := range ids {
			id := id
			p.SubmitCtx(ctx, func() {
				orderPtr, err := s.repo.Find(ctx, id)
				if err != nil {
					mu.Lock()
					errors[id] = err
					mu.Unlock()
					return
				}
				if orderPtr.UserID != userID {
					mu.Lock()
					errors[id] = errdefs.ErrDifferentUsers
					mu.Unlock()
					return
				}
				if orderPtr.Status != models.StatusIssued {
					mu.Lock()
					errors[id] = errdefs.ErrValidationFailed
					mu.Unlock()
					return
				}
				if s.now().Sub(findIssue(id)) > 48*time.Hour {
					mu.Lock()
					errors[id] = errdefs.ErrLateReturn
					mu.Unlock()
					return
				}
				now := s.now()
				orderPtr.Status = models.StatusReturned
				orderPtr.ReturnedAt = &now
				if err := s.repo.Update(ctx, *orderPtr); err != nil {
					mu.Lock()
					errors[id] = err
					mu.Unlock()
					return
				}
				mu.Lock()
				successOrders = append(successOrders, id)
				mu.Unlock()
			})
		}
		p.Wait()
	})

	return successOrders, errors
}

func (s *Service) List(ctx context.Context, userID string) ([]*models.Order, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) Returns(ctx context.Context) ([]*models.Order, error) {
	return s.repo.ListReturns(ctx)
}

func (s *Service) History(ctx context.Context) ([]models.OrderHistoryItem, error) {
	return s.repo.History(ctx)
}

func (s *Service) Import(ctx context.Context, batch []models.Order) (int, error) {
	if len(batch) == 0 {
		return 0, nil
	}

	if bulk, ok := s.repo.(interface {
		SaveBatch(context.Context, []models.Order) error
	}); ok {
		if err := bulk.SaveBatch(ctx, batch); err != nil {
			return 0, err
		}
		return len(batch), nil
	}

	var (
		mu       sync.Mutex
		n        int
		firstErr error
	)

	s.withPool(func(p *workerpool.Pool) {
		for i := range batch {
			ord := batch[i]
			p.SubmitCtx(ctx, func() {
				if err := s.repo.Save(ctx, ord); err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
					return
				}
				mu.Lock()
				n++
				mu.Unlock()
			})
		}
		p.Wait()
	})

	return n, firstErr
}

func (s *Service) Scroll(ctx context.Context, userID, lastID string, limit int) ([]*models.Order, string, error) {
	allOrders, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	startIdx := 0
	if lastID != "" && lastID != "0" {
		for i, order := range allOrders {
			if order.ID == lastID {
				startIdx = i + 1
				break
			}
		}
	}
	endIdx := startIdx + limit
	if endIdx > len(allOrders) {
		endIdx = len(allOrders)
	}
	nextID := ""
	if endIdx < len(allOrders) {
		nextID = allOrders[endIdx-1].ID
	}
	return allOrders[startIdx:endIdx], nextID, nil
}

func (s *Service) OrderHistory(ctx context.Context, id string) ([]models.OrderHistoryItem, error) {
	return s.repo.HistoryByOrder(ctx, id)
}

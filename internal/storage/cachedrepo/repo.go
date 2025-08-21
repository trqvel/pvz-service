package cachedrepo

import (
	"context"
	"strings"
	"time"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	"gitlab.ozon.dev/trqvel/homework/pkg/cache"
)

type Config struct {
	Policy       string
	Capacity     int
	TTLByID      time.Duration
	TTLByUser    time.Duration
	TTLReturns   time.Duration
	TTLHistory   time.Duration
	CleanupEvery time.Duration
}

type repo struct {
	origin      repository.OrderRepository
	byID        cache.Cache[string, *models.Order]
	byUser      cache.Cache[string, []*models.Order]
	returns     cache.Cache[string, []*models.Order]
	hist        cache.Cache[string, []models.OrderHistoryItem]
	histByOrder cache.Cache[string, []models.OrderHistoryItem]
	ttlByID     time.Duration
	ttlByUser   time.Duration
	ttlReturns  time.Duration
	ttlHistory  time.Duration
}

func New(origin repository.OrderRepository, cfg Config) repository.OrderRepository {
	cCfg := cache.Config{
		Capacity:        cfg.Capacity,
		DefaultTTL:      0,
		CleanupInterval: cfg.CleanupEvery,
	}

	var (
		byID        cache.Cache[string, *models.Order]
		byUser      cache.Cache[string, []*models.Order]
		returns     cache.Cache[string, []*models.Order]
		hist        cache.Cache[string, []models.OrderHistoryItem]
		histByOrder cache.Cache[string, []models.OrderHistoryItem]
	)

	switch strings.ToLower(cfg.Policy) {
	case "lfu":
		byID = cache.NewLFU[string, *models.Order](cCfg)
		byUser = cache.NewLFU[string, []*models.Order](cCfg)
		returns = cache.NewLFU[string, []*models.Order](cCfg)
		hist = cache.NewLFU[string, []models.OrderHistoryItem](cCfg)
		histByOrder = cache.NewLFU[string, []models.OrderHistoryItem](cCfg)
	default:
		byID = cache.NewLRU[string, *models.Order](cCfg)
		byUser = cache.NewLRU[string, []*models.Order](cCfg)
		returns = cache.NewLRU[string, []*models.Order](cCfg)
		hist = cache.NewLRU[string, []models.OrderHistoryItem](cCfg)
		histByOrder = cache.NewLRU[string, []models.OrderHistoryItem](cCfg)
	}

	return &repo{
		origin:      origin,
		byID:        byID,
		byUser:      byUser,
		returns:     returns,
		hist:        hist,
		histByOrder: histByOrder,
		ttlByID:     cfg.TTLByID,
		ttlByUser:   cfg.TTLByUser,
		ttlReturns:  cfg.TTLReturns,
		ttlHistory:  cfg.TTLHistory,
	}
}

func (r *repo) Save(ctx context.Context, o models.Order) error {
	if err := r.origin.Save(ctx, o); err != nil {
		return err
	}
	r.byID.Del(o.ID)
	r.byUser.Del(o.UserID)
	r.hist.Del("history")
	r.histByOrder.Del(o.ID)
	if o.Status == models.StatusReturned {
		r.returns.Del("returns")
	}
	return nil
}

func (r *repo) SaveBatch(ctx context.Context, batch []models.Order) error {
	if err := r.origin.SaveBatch(ctx, batch); err != nil {
		return err
	}
	seenUsers := make(map[string]struct{})
	for _, o := range batch {
		r.byID.Del(o.ID)
		r.histByOrder.Del(o.ID)
		if _, ok := seenUsers[o.UserID]; !ok {
			r.byUser.Del(o.UserID)
			seenUsers[o.UserID] = struct{}{}
		}
		if o.Status == models.StatusReturned {
			r.returns.Del("returns")
		}
	}
	r.hist.Del("history")
	return nil
}

func (r *repo) Update(ctx context.Context, o models.Order) error {
	if err := r.origin.Update(ctx, o); err != nil {
		return err
	}
	r.byID.Del(o.ID)
	r.byUser.Del(o.UserID)
	r.hist.Del("history")
	r.histByOrder.Del(o.ID)
	if o.Status == models.StatusReturned || o.Status == models.StatusCompleted || o.Status == models.StatusIssued {
		r.returns.Del("returns")
	}
	return nil
}

func (r *repo) Find(ctx context.Context, id string) (*models.Order, error) {
	if v, ok := r.byID.Get(id); ok {
		return v, nil
	}
	o, err := r.origin.Find(ctx, id)
	if err != nil {
		return nil, err
	}
	r.byID.Set(id, o, r.ttlByID)
	return o, nil
}

func (r *repo) ListByUser(ctx context.Context, userID string) ([]*models.Order, error) {
	if v, ok := r.byUser.Get(userID); ok {
		return v, nil
	}
	list, err := r.origin.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	r.byUser.Set(userID, list, r.ttlByUser)
	return list, nil
}

func (r *repo) ListReturns(ctx context.Context) ([]*models.Order, error) {
	const key = "returns"
	if v, ok := r.returns.Get(key); ok {
		return v, nil
	}
	list, err := r.origin.ListReturns(ctx)
	if err != nil {
		return nil, err
	}
	r.returns.Set(key, list, r.ttlReturns)
	return list, nil
}

func (r *repo) History(ctx context.Context) ([]models.OrderHistoryItem, error) {
	const key = "history"
	if v, ok := r.hist.Get(key); ok {
		return v, nil
	}
	h, err := r.origin.History(ctx)
	if err != nil {
		return nil, err
	}
	r.hist.Set(key, h, r.ttlHistory)
	return h, nil
}

func (r *repo) HistoryByOrder(ctx context.Context, id string) ([]models.OrderHistoryItem, error) {
	if v, ok := r.histByOrder.Get(id); ok {
		return v, nil
	}
	h, err := r.origin.HistoryByOrder(ctx, id)
	if err != nil {
		return nil, err
	}
	r.histByOrder.Set(id, h, r.ttlHistory)
	return h, nil
}

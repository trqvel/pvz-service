package file

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
)

// repo - структура для хранения заказов в JSON формате.
// Содержит карту заказов, журнал изменений и индекс заказов пользователей.
type repo struct {
	path       string
	Orders     map[string]*models.Order  `json:"orders"`
	HistoryLog []models.OrderHistoryItem `json:"history"`
	UserIndex  map[string][]string       `json:"user_orders"`
	mu         sync.RWMutex
}

// New - создаёт новый экземпляр хранилища заказов в JSON формате.
// Инициализирует структуры данных и загружает существующие данные из файла.
func New(path string) (repository.OrderRepository, error) {
	r := &repo{
		path:       path,
		Orders:     map[string]*models.Order{},
		HistoryLog: []models.OrderHistoryItem{},
		UserIndex:  map[string][]string{},
	}
	if f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0o666); err == nil {
		_ = json.NewDecoder(f).Decode(r)
		_ = f.Close()
	}
	return r, nil
}

// Save - сохраняет новый заказ в хранилище.
// Добавляет заказ в основное хранилище и обновляет индексы пользователей и историю.
func (r *repo) Save(_ context.Context, o models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.Orders[o.ID]; ok {
		return errdefs.ErrOrderAlreadyExists
	}
	r.Orders[o.ID] = &o
	r.UserIndex[o.UserID] = append(r.UserIndex[o.UserID], o.ID)
	r.HistoryLog = append(r.HistoryLog, models.OrderHistoryItem{OrderID: o.ID, Status: o.Status, Timestamp: o.CreatedAt})
	return r.flush()
}

// SaveBatch добавляет несколько заказов за одну операцию последовательно под мьютексом.
func (r *repo) SaveBatch(ctx context.Context, batch []models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, o := range batch {
		if _, ok := r.Orders[o.ID]; ok {
			return errdefs.ErrOrderAlreadyExists
		}
		r.Orders[o.ID] = &o
		r.UserIndex[o.UserID] = append(r.UserIndex[o.UserID], o.ID)
		r.HistoryLog = append(r.HistoryLog, models.OrderHistoryItem{OrderID: o.ID, Status: o.Status, Timestamp: o.CreatedAt})
	}
	return r.flush()
}

// Update - обновляет существующий заказ в хранилище.
// Заменяет данные заказа и добавляет запись в историю изменений.
func (r *repo) Update(_ context.Context, o models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.Orders[o.ID]; !ok {
		return errdefs.ErrOrderNotFound
	}
	r.Orders[o.ID] = &o
	r.HistoryLog = append(r.HistoryLog, models.OrderHistoryItem{OrderID: o.ID, Status: o.Status, Timestamp: o.CreatedAt})
	return r.flush()
}

// Find - ищет заказ по его идентификатору.
// Возвращает заказ или ошибку, если заказ не найден.
func (r *repo) Find(_ context.Context, id string) (*models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if o, ok := r.Orders[id]; ok {
		return o, nil
	}
	return nil, errdefs.ErrOrderNotFound
}

// ListByUser - возвращает список заказов для указанного пользователя.
// Собирает все заказы, связанные с заданным идентификатором пользователя.
func (r *repo) ListByUser(_ context.Context, userID string) ([]*models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := r.UserIndex[userID]
	res := make([]*models.Order, 0, len(ids))
	for _, id := range ids {
		if o, ok := r.Orders[id]; ok {
			res = append(res, o)
		}
	}
	return res, nil
}

// ListReturns - возвращает список возвращенных заказов.
// Фильтрует заказы по статусу "возвращен".
func (r *repo) ListReturns(_ context.Context) ([]*models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var res []*models.Order
	for _, o := range r.Orders {
		if o.Status == models.StatusReturned {
			res = append(res, o)
		}
	}
	return res, nil
}

// History - возвращает историю изменений заказов.
// Предоставляет полный журнал изменений статусов всех заказов.
func (r *repo) History(_ context.Context) ([]models.OrderHistoryItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]models.OrderHistoryItem(nil), r.HistoryLog...), nil
}

// HistoryByOrder - возвращает историю изменений заказа по его идентификатору.
// Предоставляет историю изменений статуса заказа по его идентификатору.
func (r *repo) HistoryByOrder(_ context.Context, id string) ([]models.OrderHistoryItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []models.OrderHistoryItem
	for i := len(r.HistoryLog) - 1; i >= 0; i-- {
		if r.HistoryLog[i].OrderID == id {
			out = append(out, r.HistoryLog[i])
		}
	}
	if len(out) == 0 {
		return nil, errdefs.ErrOrderNotFound
	}
	return out, nil
}

// flush - сохраняет данные хранилища в файл.
// Записывает текущее состояние хранилища в JSON формате.
func (r *repo) flush() error {
	f, err := os.OpenFile(r.path, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0o666)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	return json.NewEncoder(f).Encode(r)
}

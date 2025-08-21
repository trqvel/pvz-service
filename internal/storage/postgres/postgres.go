package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
	events "gitlab.ozon.dev/trqvel/homework/internal/outbox"
)

// pgRepo реализация OrderRepository с использованием Postgres.
// Для write-запросов используется соединение RW(), для read – RO().
type pgRepo struct {
	db *DB
}

// NewPostgres создаёт репозиторий при наличии готового клиента db.DB.
func NewPostgres(cli *DB) repository.OrderRepository {
	return &pgRepo{db: cli}
}

// Save создаёт новый заказ.
func (r *pgRepo) Save(ctx context.Context, o models.Order) error {
	return r.db.TxExec(ctx, func(tx *sql.Tx) error {
		query := `INSERT INTO orders
                (id, user_id, status, expires_at, created_at, returned_at, package_type, weight, price)
              VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
              ON CONFLICT (id) DO NOTHING`

		res, err := tx.ExecContext(ctx, query,
			o.ID, o.UserID, string(o.Status), o.ExpiresAt, o.CreatedAt, o.ReturnedAt, string(o.Package), o.Weight, o.Price,
		)
		if err != nil {
			return err
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			return errdefs.ErrOrderAlreadyExists
		}

		payload, err := events.Build(
			"order_accepted",
			"courier",
			"0",
			o.ID,
			o.UserID,
			strings.ToLower(string(o.Status)),
		)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO outbox(id,payload,status,created_at) VALUES ($1,$2,'CREATED',now())`, uuid.New(), json.RawMessage(payload)); err != nil {
			return err
		}

		return r.appendHistoryTx(ctx, tx, o.ID, o.Status, o.CreatedAt)
	})
}

// Update обновляет существующий заказ.
func (r *pgRepo) Update(ctx context.Context, o models.Order) error {
	return r.db.TxExec(ctx, func(tx *sql.Tx) error {
		var updatedID string
		err := tx.QueryRowContext(ctx, `UPDATE orders SET
				user_id=$2, status=$3, expires_at=$4, returned_at=$5, package_type=$6, weight=$7, price=$8
			WHERE id=$1 RETURNING id`,
			o.ID, o.UserID, string(o.Status), o.ExpiresAt, o.ReturnedAt, string(o.Package), o.Weight, o.Price,
		).Scan(&updatedID)
		if errors.Is(err, sql.ErrNoRows) {
			return errdefs.ErrOrderNotFound
		}
		if err != nil {
			return err
		}

		var evtType string
		var actorType string
		var actorID string
		switch o.Status {
		case models.StatusCompleted:
			evtType = "order_returned_to_courier"
			actorType = "courier"
			actorID = "0"
		case models.StatusIssued:
			evtType = "order_issued"
			actorType = "client"
			actorID = o.UserID
		case models.StatusReturned:
			evtType = "order_returned_by_client"
			actorType = "client"
			actorID = o.UserID
		}

		if evtType != "" {
			payload, err := events.Build(evtType, actorType, actorID, o.ID, o.UserID, strings.ToLower(string(o.Status)))
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO outbox(id,payload,status,created_at) VALUES ($1,$2,'CREATED',now())`, uuid.New(), json.RawMessage(payload)); err != nil {
				return err
			}
		}
		return r.appendHistoryTx(ctx, tx, o.ID, o.Status, time.Now().UTC())
	})
}

// Find ищет заказ по ID.
func (r *pgRepo) Find(ctx context.Context, id string) (*models.Order, error) {
	row := r.db.RO().QueryRowContext(ctx, `SELECT id,user_id,status,expires_at,created_at,returned_at,package_type,weight,price FROM orders WHERE id=$1`, id)
	var o models.Order
	var status, pkgType string
	err := row.Scan(&o.ID, &o.UserID, &status, &o.ExpiresAt, &o.CreatedAt, &o.ReturnedAt, &pkgType, &o.Weight, &o.Price)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errdefs.ErrOrderNotFound
		}
		return nil, err
	}
	o.Status = models.Status(status)
	o.Package = models.PackageType(pkgType)
	return &o, nil
}

// ListByUser возвращает заказы пользователя.
func (r *pgRepo) ListByUser(ctx context.Context, userID string) ([]*models.Order, error) {
	rows, err := r.db.RO().QueryContext(ctx, `SELECT id,user_id,status,expires_at,created_at,returned_at,package_type,weight,price FROM orders WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*models.Order
	for rows.Next() {
		var o models.Order
		var status, pkgType string
		if err := rows.Scan(&o.ID, &o.UserID, &status, &o.ExpiresAt, &o.CreatedAt, &o.ReturnedAt, &pkgType, &o.Weight, &o.Price); err != nil {
			return nil, err
		}
		o.Status = models.Status(status)
		o.Package = models.PackageType(pkgType)
		res = append(res, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

// ListReturns возвращает все возвраты.
func (r *pgRepo) ListReturns(ctx context.Context) ([]*models.Order, error) {
	rows, err := r.db.RO().QueryContext(ctx, `SELECT id,user_id,status,expires_at,created_at,returned_at,package_type,weight,price FROM orders WHERE status=$1`, string(models.StatusReturned))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*models.Order
	for rows.Next() {
		var o models.Order
		var status, pkgType string
		if err := rows.Scan(&o.ID, &o.UserID, &status, &o.ExpiresAt, &o.CreatedAt, &o.ReturnedAt, &pkgType, &o.Weight, &o.Price); err != nil {
			return nil, err
		}
		o.Status = models.Status(status)
		o.Package = models.PackageType(pkgType)
		res = append(res, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

// History возвращает глобальную историю.
func (r *pgRepo) History(ctx context.Context) ([]models.OrderHistoryItem, error) {
	rows, err := r.db.RO().QueryContext(ctx, `SELECT order_id,status,ts FROM order_history ORDER BY ts DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []models.OrderHistoryItem
	for rows.Next() {
		var h models.OrderHistoryItem
		var status string
		if err := rows.Scan(&h.OrderID, &status, &h.Timestamp); err != nil {
			return nil, err
		}
		h.Status = models.Status(status)
		res = append(res, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

// HistoryByOrder возвращает историю конкретного заказа.
func (r *pgRepo) HistoryByOrder(ctx context.Context, id string) ([]models.OrderHistoryItem, error) {
	rows, err := r.db.RO().QueryContext(ctx, `SELECT order_id,status,ts FROM order_history WHERE order_id=$1 ORDER BY ts DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []models.OrderHistoryItem
	for rows.Next() {
		var h models.OrderHistoryItem
		var status string
		if err := rows.Scan(&h.OrderID, &status, &h.Timestamp); err != nil {
			return nil, err
		}
		h.Status = models.Status(status)
		res = append(res, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, errdefs.ErrOrderNotFound
	}
	return res, nil
}

// appendHistoryTx используется внутри транзакции
func (r *pgRepo) appendHistoryTx(ctx context.Context, tx *sql.Tx, orderID string, st models.Status, ts time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO order_history(order_id,status,ts) VALUES ($1,$2,$3)`, orderID, string(st), ts)
	return err
}

// SaveBatch сохраняет набор заказов одной транзакцией с многострочным INSERT.
func (r *pgRepo) SaveBatch(ctx context.Context, orders []models.Order) error {
	if len(orders) == 0 {
		return nil
	}
	return r.db.TxExec(ctx, func(tx *sql.Tx) error {
		query := `INSERT INTO orders (id, user_id, status, expires_at, created_at, returned_at, package_type, weight, price) VALUES `
		args := []interface{}{}
		placeholders := ""
		for i, o := range orders {
			idx := i * 9
			placeholders += fmt.Sprintf("($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)", idx+1, idx+2, idx+3, idx+4, idx+5, idx+6, idx+7, idx+8, idx+9)
			if i < len(orders)-1 {
				placeholders += ","
			}
			args = append(args, o.ID, o.UserID, string(o.Status), o.ExpiresAt, o.CreatedAt, o.ReturnedAt, string(o.Package), o.Weight, o.Price)
		}
		query += placeholders + ` ON CONFLICT (id) DO NOTHING`

		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return err
		}
		if rows, _ := res.RowsAffected(); rows == 0 {
			return errdefs.ErrOrderAlreadyExists
		}

		histQ := `INSERT INTO order_history(order_id,status,ts) VALUES ($1,$2,$3)`
		for _, o := range orders {
			if _, err := tx.ExecContext(ctx, histQ, o.ID, string(o.Status), o.CreatedAt); err != nil {
				return err
			}
		}
		return nil
	})
}

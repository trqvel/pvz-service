package transport

import (
	"context"
	"errors"
	"fmt"
	"time"

	gen "gitlab.ozon.dev/trqvel/homework/api/gen"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
	"gitlab.ozon.dev/trqvel/homework/internal/metrics"
	grpcsvc "gitlab.ozon.dev/trqvel/homework/internal/transport/grpc"
	"gitlab.ozon.dev/trqvel/homework/internal/workerpool"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type storageAdapter struct {
	service *services.Service
}

func NewStorageAdapter(repo repository.OrderRepository, pool *workerpool.Pool) grpcsvc.OrdersStorage {
	return &storageAdapter{service: services.NewWithPool(repo, pool)}
}

func (a *storageAdapter) AcceptOrder(ctx context.Context, o *gen.Order) error {
	orderID := grpcsvc.StrID(o.OrderId)
	userID := grpcsvc.StrID(o.UserId)

	var pkgType models.PackageType
	if o.Package != nil {
		pkgType = grpcsvc.FromProtoPackage(*o.Package)
	}

	_, err := a.service.Accept(
		ctx,
		orderID,
		userID,
		o.ExpiresAt.AsTime(),
		float64(o.Weight),
		float64(o.TotalPrice),
		pkgType,
	)
	return a.wrapErr(err)
}

func (a *storageAdapter) ReturnOrder(ctx context.Context, id uint64) (*gen.Order, error) {
	strID := grpcsvc.StrID(id)
	if err := a.service.ReturnCourier(ctx, strID); err != nil {
		return nil, a.wrapErr(err)
	}
	return &gen.Order{
		OrderId: id,
		Status:  gen.OrderStatus_ORDER_STATUS_DELETED,
	}, nil
}

func (a *storageAdapter) ProcessOrders(ctx context.Context, uid uint64, action gen.ActionType, ids []uint64) ([]uint64, []uint64, error) {
	userID := grpcsvc.StrID(uid)

	strIDs := make([]string, len(ids))
	for i, v := range ids {
		strIDs[i] = grpcsvc.StrID(v)
	}

	var ok []string
	var errs map[string]error
	if action == gen.ActionType_ACTION_TYPE_ISSUE {
		ok, errs = a.service.Issue(ctx, userID, strIDs)
	} else {
		ok, errs = a.service.ClientReturn(ctx, userID, strIDs)
	}

	var processed, failed []uint64
	for _, id := range ok {
		processed = append(processed, grpcsvc.UintID(id))
	}
	for k := range errs {
		failed = append(failed, grpcsvc.UintID(k))
	}

	if len(errs) != 0 && len(processed) == 0 {
		for _, e := range errs {
			return processed, failed, a.wrapErr(e)
		}
	}

	if action == gen.ActionType_ACTION_TYPE_ISSUE {
		metrics.OrdersIssuedTotal.Add(float64(len(processed)))
	}

	return processed, failed, nil
}

func (a *storageAdapter) ListOrders(ctx context.Context, uid uint64, inPVZ bool, lastN *uint32, p *gen.Pagination) ([]*gen.Order, int32, error) {
	list, total, err := a.list(ctx, uid, inPVZ, lastN, p)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (a *storageAdapter) list(ctx context.Context, uid uint64, inPVZ bool, lastN *uint32, p *gen.Pagination) ([]*gen.Order, int32, error) {
	userID := grpcsvc.StrID(uid)

	mOrders, err := a.service.List(ctx, userID)
	if err != nil {
		return nil, 0, a.wrapErr(err)
	}

	filter := mOrders
	if inPVZ {
		tmp := make([]*models.Order, 0)
		for _, o := range mOrders {
			if o.Status == models.StatusNew {
				tmp = append(tmp, o)
			}
		}
		filter = tmp
	}

	if lastN != nil && int(*lastN) < len(filter) {
		filter = filter[len(filter)-int(*lastN):]
	}

	if p != nil {
		page := int(p.Page)
		size := int(p.CountOnPage)
		if page <= 0 {
			page = 1
		}
		start := (page - 1) * size
		end := start + size
		if start >= len(filter) {
			filter = []*models.Order{}
		} else {
			if end > len(filter) {
				end = len(filter)
			}
			filter = filter[start:end]
		}
	}

	out := make([]*gen.Order, len(filter))
	for i, m := range filter {
		out[i] = grpcsvc.ToProtoOrder(m)
	}
	return out, int32(len(mOrders)), nil
}

func (a *storageAdapter) ListReturns(ctx context.Context, p *gen.Pagination) ([]*gen.Order, error) {
	rets, err := a.service.Returns(ctx)
	if err != nil {
		return nil, a.wrapErr(err)
	}
	if p != nil {
		page := int(p.Page)
		size := int(p.CountOnPage)
		if page <= 0 {
			page = 1
		}
		start := (page - 1) * size
		end := start + size
		if start >= len(rets) {
			rets = []*models.Order{}
		} else {
			if end > len(rets) {
				end = len(rets)
			}
			rets = rets[start:end]
		}
	}
	out := make([]*gen.Order, len(rets))
	for i, m := range rets {
		out[i] = grpcsvc.ToProtoOrder(m)
	}
	return out, nil
}

func (a *storageAdapter) GetHistory(ctx context.Context, p *gen.Pagination) ([]*gen.OrderHistory, error) {
	hist, err := a.service.History(ctx)
	if err != nil {
		return nil, a.wrapErr(err)
	}

	if p != nil {
		page := int(p.Page)
		size := int(p.CountOnPage)
		if page <= 0 {
			page = 1
		}
		start := (page - 1) * size
		end := start + size
		if start >= len(hist) {
			hist = []models.OrderHistoryItem{}
		} else {
			if end > len(hist) {
				end = len(hist)
			}
			hist = hist[start:end]
		}
	}

	out := make([]*gen.OrderHistory, len(hist))
	for i, h := range hist {
		out[i] = &gen.OrderHistory{
			OrderId:   grpcsvc.UintID(h.OrderID),
			Status:    grpcsvc.ToProtoStatus(h.Status),
			CreatedAt: timestamppb.New(h.Timestamp),
		}
	}
	return out, nil
}

func (a *storageAdapter) ImportOrders(ctx context.Context, orders []*gen.Order) (int32, []uint64, error) {
	batch := make([]models.Order, len(orders))
	for i, o := range orders {
		batch[i] = models.Order{
			ID:        grpcsvc.StrID(o.OrderId),
			UserID:    grpcsvc.StrID(o.UserId),
			ExpiresAt: o.ExpiresAt.AsTime(),
			Status:    grpcsvc.FromProtoStatus(o.Status),
			CreatedAt: time.Now(),
			Package:   grpcsvc.FromProtoPackage(getPackage(o)),
			Weight:    float64(o.Weight),
			Price:     float64(o.TotalPrice),
		}
	}
	n, err := a.service.Import(ctx, batch)
	if err != nil {
		return int32(n), []uint64{}, a.wrapErr(err)
	}
	return int32(n), []uint64{}, nil
}

func getPackage(o *gen.Order) gen.PackageType {
	if o.Package == nil {
		return gen.PackageType_PACKAGE_TYPE_UNSPECIFIED
	}
	return *o.Package
}

func (a *storageAdapter) wrapErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, errdefs.ErrOrderNotFound):
		return fmt.Errorf("%w", grpcsvc.ErrOrderNotFound)
	case errors.Is(err, errdefs.ErrOrderAlreadyExists):
		return fmt.Errorf("%w", grpcsvc.ErrOrderAlreadyExists)
	case errors.Is(err, errdefs.ErrStorageExpired):
		return fmt.Errorf("%w", grpcsvc.ErrExpiredOrder)
	case errors.Is(err, errdefs.ErrOrderIssued):
		return fmt.Errorf("%w", grpcsvc.ErrOrderWithUser)
	case errors.Is(err, errdefs.ErrDifferentUsers):
		return fmt.Errorf("%w", grpcsvc.ErrDifferentUsers)
	case errors.Is(err, errdefs.ErrLateReturn):
		return fmt.Errorf("%w", grpcsvc.ErrLateReturn)
	case errors.Is(err, errdefs.ErrValidationFailed):
		return fmt.Errorf("%w", grpcsvc.ErrValidation)
	default:
		return fmt.Errorf("%w: %v", grpcsvc.ErrInternalServerError, err)
	}
}

func (a *storageAdapter) GetOrderHistory(ctx context.Context, orderID uint64) ([]*gen.OrderHistory, error) {
	strID := grpcsvc.StrID(orderID)
	hist, err := a.service.OrderHistory(ctx, strID)
	if err != nil {
		return nil, a.wrapErr(err)
	}
	out := make([]*gen.OrderHistory, len(hist))
	for i, h := range hist {
		out[i] = &gen.OrderHistory{
			OrderId:   grpcsvc.UintID(h.OrderID),
			Status:    grpcsvc.ToProtoStatus(h.Status),
			CreatedAt: timestamppb.New(h.Timestamp),
		}
	}
	return out, nil
}

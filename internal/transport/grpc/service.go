package grpc

import (
	"context"
	"errors"
	"fmt"
	"time"

	api "gitlab.ozon.dev/trqvel/homework/api/gen"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrOrderNotFound       = errors.New("ORDER_NOT_FOUND")
	ErrOrderAlreadyExists  = errors.New("ORDER_ALREADY_EXISTS")
	ErrExpiredOrder        = errors.New("ORDER_HAS_EXPIRED")
	ErrOrderWithUser       = errors.New("ORDER_IS_WITH_USER")
	ErrLateReturn          = errors.New("LATE_RETURN")
	ErrDifferentUsers      = errors.New("ORDERS_BELONG_TO_DIFFERENT_USERS")
	ErrValidation          = errors.New("VALIDATION_ERROR")
	ErrInternalServerError = errors.New("INTERNAL_SERVER_ERROR")
)

type OrdersStorage interface {
	AcceptOrder(ctx context.Context, order *api.Order) error
	ReturnOrder(ctx context.Context, orderID uint64) (*api.Order, error)
	ProcessOrders(ctx context.Context, userID uint64, action api.ActionType, orderIDs []uint64) (processed []uint64, failed []uint64, err error)
	ListOrders(ctx context.Context, userID uint64, inPVZ bool, lastN *uint32, pagination *api.Pagination) ([]*api.Order, int32, error)
	ListReturns(ctx context.Context, pagination *api.Pagination) ([]*api.Order, error)
	GetHistory(ctx context.Context, pagination *api.Pagination) ([]*api.OrderHistory, error)
	ImportOrders(ctx context.Context, orders []*api.Order) (int32, []uint64, error)
	GetOrderHistory(ctx context.Context, orderID uint64) ([]*api.OrderHistory, error)
}

type (
	AcceptOrderRequest   = api.AcceptOrderRequest
	OrderIdRequest       = api.OrderIdRequest
	ProcessOrdersRequest = api.ProcessOrdersRequest
	ListOrdersRequest    = api.ListOrdersRequest
	ListReturnsRequest   = api.ListReturnsRequest
	GetHistoryRequest    = api.GetHistoryRequest
	ImportOrdersRequest  = api.ImportOrdersRequest

	OrderResponse    = api.OrderResponse
	ProcessResult    = api.ProcessResult
	OrdersList       = api.OrdersList
	ReturnsList      = api.ReturnsList
	OrderHistoryList = api.OrderHistoryList
	ImportResult     = api.ImportResult

	Order        = api.Order
	OrderHistory = api.OrderHistory
	Pagination   = api.Pagination

	OrderStatus = api.OrderStatus
	ActionType  = api.ActionType
)

type Service struct {
	api.UnimplementedOrdersServiceServer
	storage OrdersStorage
}

func NewService(storage OrdersStorage) *Service {
	return &Service{
		storage: storage,
	}
}

func (s *Service) AcceptOrder(ctx context.Context, req *api.AcceptOrderRequest) (*api.OrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	now := time.Now()
	if req.ExpiresAt.AsTime().Before(now) {
		return nil, status.Error(codes.InvalidArgument, ErrExpiredOrder.Error())
	}

	order := &api.Order{
		OrderId:    req.OrderId,
		UserId:     req.UserId,
		Status:     api.OrderStatus_ORDER_STATUS_EXPECTS,
		ExpiresAt:  req.ExpiresAt,
		Weight:     req.Weight,
		TotalPrice: req.Price,
		Package:    req.Package,
	}

	if err := s.storage.AcceptOrder(ctx, order); err != nil {
		if errors.Is(err, ErrOrderAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &api.OrderResponse{
		Status:  api.OrderStatus_ORDER_STATUS_EXPECTS,
		OrderId: req.OrderId,
	}, nil
}

func (s *Service) ReturnOrder(ctx context.Context, req *api.OrderIdRequest) (*api.OrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	order, err := s.storage.ReturnOrder(ctx, req.OrderId)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, ErrOrderWithUser):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &api.OrderResponse{
		Status:  api.OrderStatus_ORDER_STATUS_DELETED,
		OrderId: order.OrderId,
	}, nil
}

func (s *Service) ProcessOrders(ctx context.Context, req *api.ProcessOrdersRequest) (*api.ProcessResult, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	processed, failed, err := s.storage.ProcessOrders(ctx, req.UserId, req.Action, req.OrderIds)
	if err != nil {
		switch {
		case errors.Is(err, ErrDifferentUsers):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, ErrLateReturn):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		case errors.Is(err, ErrExpiredOrder):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &api.ProcessResult{
		Processed: processed,
		Errors:    failed,
	}, nil
}

func (s *Service) ListOrders(ctx context.Context, req *api.ListOrdersRequest) (*api.OrdersList, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	orders, total, err := s.storage.ListOrders(ctx, req.UserId, req.InPvz, req.LastN, req.Pagination)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &api.OrdersList{
		Orders: orders,
		Total:  total,
	}, nil
}

func (s *Service) ListReturns(ctx context.Context, req *api.ListReturnsRequest) (*api.ReturnsList, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	returns, err := s.storage.ListReturns(ctx, req.Pagination)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &api.ReturnsList{
		Returns: returns,
	}, nil
}

func (s *Service) GetHistory(ctx context.Context, req *api.GetHistoryRequest) (*api.OrderHistoryList, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	history, err := s.storage.GetHistory(ctx, req.Pagination)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &api.OrderHistoryList{
		History: history,
	}, nil
}

func (s *Service) ImportOrders(ctx context.Context, req *api.ImportOrdersRequest) (*api.ImportResult, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	orders := make([]*api.Order, 0, len(req.Orders))
	for _, o := range req.Orders {
		if err := o.Validate(); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}

		now := time.Now()
		if o.ExpiresAt.AsTime().Before(now) {
			return nil, status.Error(codes.InvalidArgument, fmt.Sprintf("order %d has expired", o.OrderId))
		}

		orders = append(orders, &api.Order{
			OrderId:    o.OrderId,
			UserId:     o.UserId,
			Status:     api.OrderStatus_ORDER_STATUS_EXPECTS,
			ExpiresAt:  o.ExpiresAt,
			Weight:     o.Weight,
			TotalPrice: o.Price,
			Package:    o.Package,
		})
	}

	imported, failed, err := s.storage.ImportOrders(ctx, orders)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &api.ImportResult{
		Imported: imported,
		Errors:   failed,
	}, nil
}

func (s *Service) GetOrderHistory(ctx context.Context, req *api.OrderIdRequest) (*api.OrderHistoryList, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	hist, err := s.storage.GetOrderHistory(ctx, req.OrderId)
	if err != nil {
		switch {
		case errors.Is(err, ErrOrderNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &api.OrderHistoryList{History: hist}, nil
}

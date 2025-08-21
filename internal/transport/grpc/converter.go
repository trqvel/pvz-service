package grpc

import (
	"strconv"

	gen "gitlab.ozon.dev/trqvel/homework/api/gen"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func StrID(u uint64) string  { return strconv.FormatUint(u, 10) }
func UintID(s string) uint64 { id, _ := strconv.ParseUint(s, 10, 64); return id }
func ToProtoStatus(s models.Status) gen.OrderStatus {
	switch s {
	case models.StatusNew:
		return gen.OrderStatus_ORDER_STATUS_EXPECTS
	case models.StatusIssued:
		return gen.OrderStatus_ORDER_STATUS_ACCEPTED
	case models.StatusReturned:
		return gen.OrderStatus_ORDER_STATUS_RETURNED
	case models.StatusCompleted:
		return gen.OrderStatus_ORDER_STATUS_DELETED
	default:
		return gen.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}
func FromProtoStatus(s gen.OrderStatus) models.Status {
	switch s {
	case gen.OrderStatus_ORDER_STATUS_EXPECTS:
		return models.StatusNew
	case gen.OrderStatus_ORDER_STATUS_ACCEPTED:
		return models.StatusIssued
	case gen.OrderStatus_ORDER_STATUS_RETURNED:
		return models.StatusReturned
	case gen.OrderStatus_ORDER_STATUS_DELETED:
		return models.StatusCompleted
	default:
		return models.StatusNew
	}
}

func ToProtoPackage(t models.PackageType) gen.PackageType {
	switch t {
	case models.PackageBag:
		return gen.PackageType_PACKAGE_TYPE_BAG
	case models.PackageBox:
		return gen.PackageType_PACKAGE_TYPE_BOX
	case models.PackageFilm:
		return gen.PackageType_PACKAGE_TYPE_TAPE
	case models.PackageBagFilm:
		return gen.PackageType_PACKAGE_TYPE_BAG_TAPE
	case models.PackageBoxFilm:
		return gen.PackageType_PACKAGE_TYPE_BOX_TAPE
	default:
		return gen.PackageType_PACKAGE_TYPE_UNSPECIFIED
	}
}
func FromProtoPackage(t gen.PackageType) models.PackageType {
	switch t {
	case gen.PackageType_PACKAGE_TYPE_BAG:
		return models.PackageBag
	case gen.PackageType_PACKAGE_TYPE_BOX:
		return models.PackageBox
	case gen.PackageType_PACKAGE_TYPE_TAPE:
		return models.PackageFilm
	case gen.PackageType_PACKAGE_TYPE_BAG_TAPE:
		return models.PackageBagFilm
	case gen.PackageType_PACKAGE_TYPE_BOX_TAPE:
		return models.PackageBoxFilm
	default:
		return models.PackageNone
	}
}

func ToProtoOrder(m *models.Order) *gen.Order {
	oid := UintID(m.ID)
	uid := UintID(m.UserID)
	pkg := ToProtoPackage(m.Package)

	out := &gen.Order{
		OrderId:    oid,
		UserId:     uid,
		Status:     ToProtoStatus(m.Status),
		ExpiresAt:  timestamppb.New(m.ExpiresAt),
		Weight:     float32(m.Weight),
		TotalPrice: float32(m.Price),
	}
	if pkg != gen.PackageType_PACKAGE_TYPE_UNSPECIFIED {
		out.Package = &pkg
	}
	return out
}

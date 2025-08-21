package services

import (
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
)

// PackageStrategy - интерфейс для стратегий упаковки.
// Определяет метод Apply, применяющий стратегию к заказу.
type PackageStrategy interface {
	Apply(weight float64, price float64) (float64, error)
}

// Factory - создаёт стратегию упаковки на основе указанного типа.
// Возвращает соответствующую стратегию для обработки заказа с выбранным типом упаковки.
func Factory(packageType models.PackageType) (PackageStrategy, error) {
	switch packageType {
	case models.PackageNone:
		return &NoPackageStrategy{}, nil
	case models.PackageBag:
		return &BagStrategy{}, nil
	case models.PackageBox:
		return &BoxStrategy{}, nil
	case models.PackageFilm:
		return &EnvelopeStrategy{}, nil
	case models.PackageBagFilm:
		return &CompositeStrategy{
			Strategies: []PackageStrategy{&BagStrategy{}, &EnvelopeStrategy{}},
		}, nil
	case models.PackageBoxFilm:
		return &CompositeStrategy{
			Strategies: []PackageStrategy{&BoxStrategy{}, &EnvelopeStrategy{}},
		}, nil
	default:
		return nil, errdefs.ErrInvalidPackage
	}
}

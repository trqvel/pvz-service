package services

import (
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
)

// NoPackageStrategy - стратегия для заказов без упаковки.
// Не добавляет дополнительной стоимости к заказу.
type NoPackageStrategy struct{}

// Apply - применяет стратегию для заказов без упаковки.
// Возвращает исходную цену без изменений.
func (s *NoPackageStrategy) Apply(weight float64, price float64) (float64, error) {
	return price, nil
}

// BagStrategy - стратегия для упаковки в пакет.
// Добавляет 5.0 к стоимости заказа, если вес не превышает 10 кг.
type BagStrategy struct{}

// Apply - применяет стратегию для упаковки в пакет.
// Проверяет вес и увеличивает цену на 5.0, если вес допустимый.
func (s *BagStrategy) Apply(weight float64, price float64) (float64, error) {
	if weight > 10.0 {
		return price, errdefs.ErrWeightTooHeavy
	}
	return price + 5.0, nil
}

// BoxStrategy - стратегия для упаковки в коробку.
// Добавляет 20.0 к стоимости заказа, если вес не превышает 30 кг.
type BoxStrategy struct{}

// Apply - применяет стратегию для упаковки в коробку.
// Проверяет вес и увеличивает цену на 20.0, если вес допустимый.
func (s *BoxStrategy) Apply(weight float64, price float64) (float64, error) {
	if weight > 30.0 {
		return price, errdefs.ErrWeightTooHeavy
	}
	return price + 20.0, nil
}

// EnvelopeStrategy - стратегия для упаковки в пленку.
// Добавляет 1.0 к стоимости заказа без ограничений по весу.
type EnvelopeStrategy struct{}

// Apply - применяет стратегию для упаковки в пленку.
// Увеличивает цену на 1.0 независимо от веса (параметр weight присутствует только для совместимости с интерфейсом).
func (s *EnvelopeStrategy) Apply(weight float64, price float64) (float64, error) {
	return price + 1.0, nil
}

// CompositeStrategy - комбинированная стратегия для нескольких стратегий упаковки.
// Позволяет последовательно применить несколько стратегий к заказу.
type CompositeStrategy struct {
	Strategies []PackageStrategy
}

// Apply - применяет комбинированную стратегию.
// Последовательно применяет все стратегии из списка.
func (s *CompositeStrategy) Apply(weight float64, price float64) (float64, error) {
	result := price
	for _, strategy := range s.Strategies {
		var err error
		result, err = strategy.Apply(weight, result)
		if err != nil {
			return price, err
		}
	}
	return result, nil
}

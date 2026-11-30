package mapper

import (
	"shop_api/internal/domain"
	models "shop_api/internal/repository/model"
)

// ProductToDomain преобразует модель БД в доменную сущность.
func ProductToDomain(m models.Product) domain.Product {
	return domain.RestoreProduct(
		m.ID,
		m.Name,
		m.Category,
		m.Price,
		m.AvailableStock,
		m.LastUpdateDate,
		m.SupplierID,
		m.ImageID,
	)
}

// ProductsToDomain преобразует список моделей БД в список доменных сущностей.
func ProductsToDomain(ms []models.Product) []domain.Product {
	result := make([]domain.Product, 0, len(ms))
	for _, m := range ms {
		result = append(result, ProductToDomain(m))
	}
	return result
}

// ProductFromDomain преобразует доменную сущность в модель БД.
func ProductFromDomain(p *domain.Product) models.Product {
	return models.Product{
		ID:             p.ID(),
		Name:           p.Name(),
		Category:       p.Category(),
		Price:          p.Price(),
		AvailableStock: p.AvailableStock(),
		LastUpdateDate: p.LastUpdateDate(),
		SupplierID:     p.SupplierID(),
		ImageID:        p.ImageID(),
	}
}

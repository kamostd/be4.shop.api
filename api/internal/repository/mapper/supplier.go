package mapper

import (
	"shop_api/internal/domain"
	models "shop_api/internal/repository/model"
)

func SupplierRowToDomain(m models.Supplier) domain.Supplier {
	return domain.RestoreSupplier(
		m.ID,
		m.Name,
		m.AddressID,
		domain.PhoneNumber(m.PhoneNumber),
	)
}

func SuppliersRowToDomains(ms []models.Supplier) []domain.Supplier {
	result := make([]domain.Supplier, 0, len(ms))
	for _, m := range ms {
		result = append(result, SupplierRowToDomain(m))
	}
	return result
}

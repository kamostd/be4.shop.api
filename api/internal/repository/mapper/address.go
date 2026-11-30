package mapper

import (
	"shop_api/internal/domain"
	"shop_api/internal/repository/model"
)

func AddressToDomain(note model.Address) domain.Address {
	return domain.RestoreAddress(
		note.ID,
		note.Country,
		note.City,
		note.Street,
	)
}

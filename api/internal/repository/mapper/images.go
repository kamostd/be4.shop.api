package mapper

import (
	"shop_api/internal/domain"
	models "shop_api/internal/repository/model"
)

func ImageRowToDomain(m models.Image) domain.Image {
	return domain.RestoreImage(m.ID, m.Image)
}

package mapper

import (
	"shop_api/internal/domain"
	"shop_api/internal/transport/view"
	"time"
)

func ProductRequestToProduct(r view.ProductRequest) (domain.Product, error) {
	return domain.NewProduct(
		r.Name,
		r.Category,
		r.Price,
		r.AvailableStock,
		time.Now(),
		r.SupplierID,
		r.ImageID,
	)
}

func ProductToResponse(p domain.Product) view.ProductResponse {
	return view.NewProductResponse(
		p.ID(),
		p.Name(),
		p.Category(),
		p.Price(),
		p.AvailableStock(),
		view.Date(p.LastUpdateDate()),
		p.SupplierID(),
		p.ImageID(),
	)
}

func ProductsToResponse(products []domain.Product) []view.ProductResponse {
	res := make([]view.ProductResponse, 0, len(products)) // пустой список -> [], а не null
	for _, p := range products {
		res = append(res, ProductToResponse(p))
	}
	return res
}

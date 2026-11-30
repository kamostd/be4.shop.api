package mapper

import (
	"shop_api/internal/domain"
	"shop_api/internal/transport/view"
)

func SupplierRequestToSupplierAddress(req view.SupplierRequest) (domain.Supplier, domain.Address, error) {
	address, err := domain.NewAddress(
		req.Address.City,
		req.Address.Country,
		req.Address.Street,
	)
	if err != nil {
		return domain.Supplier{}, domain.Address{}, err
	}

	supplier, err := domain.NewSupplier(
		req.Name,
		new(address.ID()),
		req.PhoneNumber,
	)
	if err != nil {
		return domain.Supplier{}, domain.Address{}, err
	}

	return supplier, address, nil
}

func SupplierToResponse(supplier domain.Supplier) view.SupplierResponse {
	return view.NewSupplierResponse(
		supplier.ID(),
		supplier.Name(),
		supplier.AddressID(),
		supplier.PhoneNumber().String(),
	)
}

func SuppliersToResponse(suppliers []domain.Supplier) []view.SupplierResponse {
	responses := make([]view.SupplierResponse, 0, len(suppliers))

	for _, supplier := range suppliers {
		responses = append(responses, SupplierToResponse(supplier))
	}

	return responses
}

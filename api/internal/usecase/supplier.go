package usecase

import (
	"context"
	"errors"
	"fmt"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/domain"

	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/google/uuid"
)

type AddressForSupplierRepository interface {
	Create(ctx context.Context, addr domain.Address) (uuid.UUID, error)
	FindByAddress(ctx context.Context, country string, city string, street string) (uuid.UUID, error)
}

type SupplierRepository interface {
	DeleteById(ctx context.Context, supplierID uuid.UUID) error
	FindById(ctx context.Context, supplierID uuid.UUID) (domain.Supplier, error)
	ListSuppliers(ctx context.Context) ([]domain.Supplier, error)
	Save(ctx context.Context, supplier domain.Supplier) (uuid.UUID, error)
	UpdateSupplierAddress(ctx context.Context, supplierID uuid.UUID, addressId uuid.UUID) error
}

type SupplierUsecase struct {
	supplierRepository SupplierRepository
	addressRepository  AddressForSupplierRepository
	txManager          trm.Manager
}

func NewSupplierUsecase(
	supplierRepository SupplierRepository,
	addressRepository AddressForSupplierRepository,
	txManager trm.Manager,
) *SupplierUsecase {
	return &SupplierUsecase{
		supplierRepository: supplierRepository,
		addressRepository:  addressRepository,
		txManager:          txManager,
	}
}

func (s SupplierUsecase) AddSupplier(ctx context.Context, supplier domain.Supplier, address domain.Address) (uuid.UUID, error) {
	var supplierID uuid.UUID

	err := s.txManager.Do(ctx, func(ctx context.Context) error {
		addressId, err := s.addressRepository.Create(ctx, address)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				addressId, err = s.addressRepository.FindByAddress(
					ctx,
					address.Country(),
					address.City(),
					address.Street(),
				)
				if err != nil {
					return fmt.Errorf("create address: %w", err)
				}
			} else {
				return fmt.Errorf("create address: %w", err)
			}
		}

		if err := supplier.ChangeAddress(addressId); err != nil {
			return fmt.Errorf("save supplier: %w", err)
		}

		id, err := s.supplierRepository.Save(ctx, supplier)
		if err != nil {
			return fmt.Errorf("save supplier: %w", err)
		}

		supplierID = id
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	return supplierID, nil
}

func (s SupplierUsecase) ChangeSupplierAddress(ctx context.Context, supplierId uuid.UUID, address domain.Address) (uuid.UUID, error) {
	var addressID uuid.UUID

	err := s.txManager.Do(ctx, func(ctx context.Context) error {
		id, err := s.addressRepository.Create(ctx, address)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				id, err = s.addressRepository.FindByAddress(
					ctx,
					address.Country(),
					address.City(),
					address.Street(),
				)
				if err != nil {
					return fmt.Errorf("create address: %w", err)
				}
			} else {
				return fmt.Errorf("create address: %w", err)
			}
		}

		if err := s.supplierRepository.UpdateSupplierAddress(ctx, supplierId, id); err != nil {
			return fmt.Errorf("update supplier address: %w", err)
		}

		addressID = id
		return nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	return addressID, nil
}

func (s SupplierUsecase) DeleteSupplierById(ctx context.Context, supplierId uuid.UUID) error {
	if err := s.supplierRepository.DeleteById(ctx, supplierId); err != nil {
		return fmt.Errorf("delete supplier: %w", err)
	}
	return nil
}

func (s SupplierUsecase) ListSuppliers(ctx context.Context) ([]domain.Supplier, error) {
	suppliers, err := s.supplierRepository.ListSuppliers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list suppliers: %w", err)
	}
	return suppliers, nil
}

func (s SupplierUsecase) FindSupplierById(ctx context.Context, supplierId uuid.UUID) (domain.Supplier, error) {
	supplier, err := s.supplierRepository.FindById(ctx, supplierId)
	if err != nil {
		return domain.Supplier{}, fmt.Errorf("find supplier: %w", err)
	}
	return supplier, nil
}

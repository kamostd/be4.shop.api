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

type AddressForCilentRepository interface {
	Create(ctx context.Context, addr domain.Address) (uuid.UUID, error)
	FindByAddress(ctx context.Context, country string, city string, street string) (uuid.UUID, error)
}

type ClientRepository interface {
	DeleteById(ctx context.Context, clientId uuid.UUID) error
	FindClientByNameAndSurname(ctx context.Context, name, surname string) ([]domain.Client, error)
	ListClient(ctx context.Context, limit int, offset int) ([]domain.Client, error)
	Save(ctx context.Context, client domain.Client) (uuid.UUID, error)
	UpdateClientAddress(ctx context.Context, clientID uuid.UUID, addressId uuid.UUID) error
}

type ClientUsecase struct {
	clientRepo  ClientRepository
	addressRepo AddressForCilentRepository
	txManager   trm.Manager
}

func NewClientUsecase(
	clientRepo ClientRepository,
	addressRepo AddressForCilentRepository,
	txManager trm.Manager,
) *ClientUsecase {
	return &ClientUsecase{
		clientRepo:  clientRepo,
		addressRepo: addressRepo,
		txManager:   txManager,
	}
}

// AddClient сохраняет клиента и его адрес в одной транзакции.
// AddClient в одной транзакции создаёт адрес, затем клиента со ссылкой на него.
func (c ClientUsecase) AddClient(ctx context.Context, client domain.Client, address domain.Address) (uuid.UUID, error) {
	var clientID uuid.UUID

	if err := c.txManager.Do(ctx, func(ctx context.Context) error {
		addressId, err := c.addressRepo.Create(ctx, address)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				addressId, err = c.addressRepo.FindByAddress(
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

		client.UpdateAddressId(addressId)

		id, err := c.clientRepo.Save(ctx, client)
		if err != nil {
			return fmt.Errorf("save client: %w", err)
		}

		clientID = id
		return nil
	}); err != nil {
		return uuid.Nil, err
	}

	return clientID, nil
}

func (c ClientUsecase) DeleteClient(ctx context.Context, clientId uuid.UUID) error {
	if err := c.clientRepo.DeleteById(ctx, clientId); err != nil {
		return fmt.Errorf("delete client: %w", err)
	}

	return nil
}

func (c ClientUsecase) GetClientByNameAndSurname(ctx context.Context, name, surname string) ([]domain.Client, error) {
	client, err := c.clientRepo.FindClientByNameAndSurname(ctx, name, surname)
	if err != nil {
		return nil, fmt.Errorf("find client: %w", err)
	}
	return client, nil
}

// ListClients: limit и offset опциональны. Если limit == nil — возвращаем всех.
func (c ClientUsecase) ListClients(ctx context.Context, limit, offset *int) ([]domain.Client, error) {
	l, o := 0, 0 // limit <= 0 означает "без ограничения"
	if limit != nil && *limit > 0 {
		l = *limit
	}
	if offset != nil && *offset > 0 {
		o = *offset
	}

	clients, err := c.clientRepo.ListClient(ctx, l, o)
	if err != nil {
		return nil, fmt.Errorf("list clients: %w", err)
	}
	return clients, nil
}

func (c ClientUsecase) ChangeClientAddress(ctx context.Context, clientId uuid.UUID, address domain.Address) (uuid.UUID, error) {
	var id uuid.UUID

	if err := c.txManager.Do(ctx, func(ctx context.Context) error {
		addressId, err := c.addressRepo.Create(ctx, address)
		if err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				addressId, err = c.addressRepo.FindByAddress(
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

		id = addressId

		if err := c.clientRepo.UpdateClientAddress(ctx, clientId, addressId); err != nil {
			return fmt.Errorf("update client address: %w", err)
		}

		return nil
	}); err != nil {
		return uuid.Nil, err
	}

	return id, nil
}

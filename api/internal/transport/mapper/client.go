package mapper

import (
	"shop_api/internal/core/apperrors"
	"shop_api/internal/domain"
	"shop_api/internal/transport/view"
	"time"
)

func ClientRequestToClientAddress(req view.ClientRequest) (domain.Client, domain.Address, error) {
	address, err := domain.NewAddress(
		req.Address.City,
		req.Address.Country,
		req.Address.Street,
	)
	if err != nil {
		return domain.Client{}, domain.Address{}, err
	}

	registrationDate, err := time.Parse(time.DateOnly, time.Now().Format(time.DateOnly))
	if err != nil {
		return domain.Client{}, domain.Address{}, apperrors.ErrInternal
	}

	client, err := domain.NewClient(
		req.Name,
		req.Surname,
		req.Birthday.Time(),
		domain.Gender(req.Gender),
		registrationDate,
		new(address.ID()),
	)
	if err != nil {
		return domain.Client{}, domain.Address{}, err
	}

	return client, address, nil
}

func ClientToResponse(client domain.Client) view.ClientResponse {
	return view.NewClientResponse(
		client.ID(),
		client.Name(),
		client.Surname(),
		client.Gender().String(),
		view.Date(client.Birthday()),
		view.Date(client.RegistrationDate()),
		client.AddressId(),
	)
}

func ClientsToResponse(clients []domain.Client) []view.ClientResponse {
	responses := make([]view.ClientResponse, 0, len(clients))

	for _, client := range clients {
		responses = append(responses, ClientToResponse(client))
	}

	return responses
}

func AddressRequestToDomain(req view.ChangeAddressRequest) (domain.Address, error) {
	return domain.NewAddress(req.City, req.Country, req.Street)
}

package mapper

import (
	"shop_api/internal/domain"
	models "shop_api/internal/repository/model"
)

func ClientRowToDomain(model models.Client) (domain.Client, error) {
	cl := domain.RestoreClient(
		model.ID,
		model.ClientName,
		model.ClientSurname,
		model.Birthday,
		domain.Gender(model.Gender),
		model.RegistrationDate,
		model.AddressID,
	)

	return cl, nil
}

func ClientsRowToDomains(models []models.Client) ([]domain.Client, error) {
	clients := make([]domain.Client, 0, len(models))

	for _, model := range models {
		client, err := ClientRowToDomain(model)
		if err != nil {
			return nil, err
		}

		clients = append(clients, client)
	}

	return clients, nil
}

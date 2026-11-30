package domain

import (
	"fmt"
	"shop_api/internal/core/utils"

	"github.com/google/uuid"
)

const (
	maxCountryLen = 100
	maxCityLen    = 100
	maxStreetLen  = 255
)

type Address struct {
	id      uuid.UUID
	country string
	city    string
	street  string
}

func NewAddress(
	city, country, street string,
) (Address, error) {
	country, err := utils.ValidateString("country", country, maxCountryLen)
	if err != nil {
		return Address{}, fmt.Errorf("address: %w", err)
	}

	city, err = utils.ValidateString("city", city, maxCityLen)
	if err != nil {
		return Address{}, fmt.Errorf("address: %w", err)
	}

	street, err = utils.ValidateString("street", street, maxStreetLen)
	if err != nil {
		return Address{}, fmt.Errorf("address: %w", err)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Address{}, fmt.Errorf("address: id: %w", err)

	}

	return Address{id: id, country: country, city: city, street: street}, nil
}

func (a Address) ID() uuid.UUID   { return a.id }
func (a Address) Country() string { return a.country }
func (a Address) City() string    { return a.city }
func (a Address) Street() string  { return a.street }

func RestoreAddress(
	id uuid.UUID,
	country string,
	city string,
	street string,
) Address {
	return Address{
		id:      id,
		country: country,
		city:    city,
		street:  street,
	}
}

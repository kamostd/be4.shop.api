package domain

import (
	"fmt"
	"shop_api/internal/core/apperrors"
	"shop_api/internal/core/utils"
	"time"

	"github.com/google/uuid"
)

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

func (g Gender) IsValid() bool {
	return g == GenderMale || g == GenderFemale
}

func (g Gender) String() string {
	return string(g)
}

const (
	maxClientNameLen    = 100
	maxClientSurnameLen = 100
)

type Client struct {
	id               uuid.UUID
	name             string
	surname          string
	birthday         time.Time
	gender           Gender
	registrationDate time.Time
	addressId        *uuid.UUID
}

func NewClient(
	name, surname string,
	birthday time.Time,
	gender Gender,
	registrationDate time.Time,
	address_id *uuid.UUID,
) (Client, error) {
	name, err := utils.ValidateString("name", name, maxClientNameLen)
	if err != nil {
		return Client{}, fmt.Errorf("client: %w", err)
	}
	surname, err = utils.ValidateString("surname", surname, maxClientSurnameLen)
	if err != nil {
		return Client{}, fmt.Errorf("client: %w", err)
	}

	if !gender.IsValid() {
		return Client{}, fmt.Errorf("client: gender: %w: %q", apperrors.ErrInvalid, gender)
	}

	now := time.Now()

	if birthday.IsZero() {
		return Client{}, fmt.Errorf("client: birthday: %w", apperrors.ErrEmpty)
	}
	if birthday.After(now) {
		return Client{}, fmt.Errorf("client: birthday: %w: in the future", apperrors.ErrInvalid)
	}

	if registrationDate.IsZero() {
		return Client{}, fmt.Errorf("client: registration_date: %w", apperrors.ErrEmpty)
	}
	if registrationDate.After(now) {
		return Client{}, fmt.Errorf("client: registration_date: %w: in the future", apperrors.ErrInvalid)
	}
	if registrationDate.After(now.UTC().Truncate(24 * time.Hour)) {
		return Client{}, fmt.Errorf("client: registration_date: %w: earlier than birthday", apperrors.ErrInvalid)
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Client{}, fmt.Errorf("client: id: %w", err)

	}

	return Client{
		id:               id,
		name:             name,
		surname:          surname,
		birthday:         birthday,
		gender:           gender,
		registrationDate: registrationDate,
		addressId:        address_id,
	}, nil
}
func (c Client) ID() uuid.UUID               { return c.id }
func (c Client) Name() string                { return c.name }
func (c Client) Surname() string             { return c.surname }
func (c Client) Birthday() time.Time         { return c.birthday }
func (c Client) Gender() Gender              { return c.gender }
func (c Client) RegistrationDate() time.Time { return c.registrationDate }
func (c Client) AddressId() *uuid.UUID       { return c.addressId }

func (c *Client) UpdateAddressId(id uuid.UUID) { c.addressId = &id }

func RestoreClient(
	id uuid.UUID,
	name, surname string,
	birthday time.Time,
	gender Gender,
	registrationDate time.Time,
	address_id *uuid.UUID,
) Client {
	return Client{
		id:               id,
		name:             name,
		surname:          surname,
		birthday:         birthday,
		gender:           gender,
		registrationDate: registrationDate,
		addressId:        address_id,
	}
}

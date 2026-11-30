package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Address struct {
	ID      uuid.UUID `db:"id"`
	Country string    `db:"country"`
	City    string    `db:"city"`
	Street  string    `db:"street"`
}

type Image struct {
	ID    uuid.UUID `db:"id"`
	Image []byte    `db:"image"`
}

type Supplier struct {
	ID          uuid.UUID  `db:"id"`
	Name        string     `db:"name"`
	PhoneNumber string     `db:"phone_number"`
	AddressID   *uuid.UUID `db:"address_id"`
}

type Product struct {
	ID             uuid.UUID       `db:"id"`
	Name           string          `db:"name"`
	Category       string          `db:"category"`
	Price          decimal.Decimal `db:"price"`
	AvailableStock int             `db:"available_stock"`
	LastUpdateDate time.Time       `db:"last_update_date"`
	SupplierID     uuid.UUID       `db:"supplier_id"`
	ImageID        *uuid.UUID      `db:"image_id"` // nullable
}

type Client struct {
	ID               uuid.UUID  `db:"id"`
	ClientName       string     `db:"client_name"`
	ClientSurname    string     `db:"client_surname"`
	Birthday         time.Time  `db:"birthday"`
	Gender           string     `db:"gender"` // 'male' | 'female'
	RegistrationDate time.Time  `db:"registration_date"`
	AddressID        *uuid.UUID `db:"address_id"`
}

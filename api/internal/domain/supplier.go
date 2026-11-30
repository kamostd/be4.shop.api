package domain

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"shop_api/internal/core/apperrors"
)

// PhoneNumber - номер телефона в формате E.164 (например, +31612345678).
type PhoneNumber string

var phoneRegexp = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

// NewPhoneNumber нормализует (убирает пробелы, дефисы, скобки) и валидирует номер.
func NewPhoneNumber(raw string) (PhoneNumber, error) {
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(raw)
	if cleaned == "" {
		return "", fmt.Errorf("phone_number: %w", apperrors.ErrEmpty)
	}
	if !phoneRegexp.MatchString(cleaned) {
		return "", fmt.Errorf("phone_number: %w", apperrors.ErrInvalid)
	}
	return PhoneNumber(cleaned), nil
}

func (p PhoneNumber) String() string { return string(p) }

// Supplier - доменная сущность «Поставщик».
type Supplier struct {
	id          uuid.UUID
	name        string
	addressID   *uuid.UUID
	phoneNumber PhoneNumber
}

// NewSupplier создаёт нового поставщика с проверкой инвариантов.
func NewSupplier(
	name string,
	addressID *uuid.UUID,
	phoneNumber string,
) (Supplier, error) {
	phone, err := NewPhoneNumber(phoneNumber)
	if err != nil {
		return Supplier{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Supplier{}, fmt.Errorf("supplier: id: %w", err)

	}

	s := Supplier{
		id:          id,
		name:        strings.TrimSpace(name),
		addressID:   addressID,
		phoneNumber: phone,
	}
	if err := s.validate(); err != nil {
		return Supplier{}, err
	}
	return s, nil
}

func RestoreSupplier(
	id uuid.UUID,
	name string,
	addressID *uuid.UUID,
	phoneNumber PhoneNumber,
) Supplier {
	return Supplier{
		id:          id,
		name:        name,
		addressID:   addressID,
		phoneNumber: phoneNumber,
	}
}

func (s *Supplier) validate() error {
	switch {
	case s.id == uuid.Nil:
		return fmt.Errorf("id: %w", apperrors.ErrEmpty)
	case s.name == "":
		return fmt.Errorf("name: %w", apperrors.ErrEmpty)
	}
	return nil
}

// Геттеры.

func (s *Supplier) ID() uuid.UUID            { return s.id }
func (s *Supplier) Name() string             { return s.name }
func (s *Supplier) AddressID() *uuid.UUID    { return s.addressID }
func (s *Supplier) PhoneNumber() PhoneNumber { return s.phoneNumber }

// Бизнес-методы.

// Rename меняет название поставщика.
func (s *Supplier) Rename(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name: %w", apperrors.ErrEmpty)
	}
	s.name = name
	return nil
}

// ChangePhoneNumber меняет номер телефона.
func (s *Supplier) ChangePhoneNumber(phoneNumber string) error {
	phone, err := NewPhoneNumber(phoneNumber)
	if err != nil {
		return err
	}
	s.phoneNumber = phone
	return nil
}

// ChangeAddress привязывает поставщика к другому адресу.
func (s *Supplier) ChangeAddress(addressID uuid.UUID) error {
	if addressID == uuid.Nil {
		return fmt.Errorf("address_id: %w", apperrors.ErrEmpty)
	}
	s.addressID = &addressID
	return nil
}

package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"shop_api/internal/core/apperrors"

	"github.com/nyaruka/phonenumbers"
)

const (
	minFieldLen   = 5
	maxFieldLen   = 21
	maxEmailLen   = 254
	defaultRegion = "RU"
)

type RegistrationUser struct {
	name     string
	surname  string
	phone    string
	email    string
	login    string
	password string
}

func NewRegistrationUser(name, surname, phone, email, login, password string) (RegistrationUser, error) {
	name = strings.TrimSpace(name)
	surname = strings.TrimSpace(surname)
	phone = strings.TrimSpace(phone)
	email = strings.ToLower(strings.TrimSpace(email))
	login = strings.TrimSpace(login)

	if err := checkLen("name", name, minFieldLen, maxFieldLen); err != nil {
		return RegistrationUser{}, err
	}

	if err := checkLen("surname", surname, minFieldLen, maxFieldLen); err != nil {
		return RegistrationUser{}, err
	}

	if err := checkLen("login", login, minFieldLen, maxFieldLen); err != nil {
		return RegistrationUser{}, err
	}

	if err := checkLen("password", password, minFieldLen, maxFieldLen); err != nil {
		return RegistrationUser{}, err
	}

	if phone == "" {
		return RegistrationUser{}, fmt.Errorf("%w: phone", apperrors.ErrEmpty)
	}

	num, err := phonenumbers.Parse(phone, defaultRegion)
	if err != nil {
		return RegistrationUser{}, fmt.Errorf("%w: phone", apperrors.ErrSyntax)
	}
	if !phonenumbers.IsValidNumber(num) {
		return RegistrationUser{}, fmt.Errorf("%w: phone", apperrors.ErrInvalidInput)
	}

	phoneE164 := phonenumbers.Format(num, phonenumbers.E164)

	if email == "" {
		return RegistrationUser{}, fmt.Errorf("%w: email", apperrors.ErrEmpty)
	}

	if len(email) > maxEmailLen {
		return RegistrationUser{}, fmt.Errorf("%w: email", apperrors.ErrTooLong)
	}

	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return RegistrationUser{}, fmt.Errorf("%w: email", apperrors.ErrSyntax)
	}

	return RegistrationUser{
		name: name, surname: surname, phone: phoneE164,
		email: email, login: login, password: password,
	}, nil
}

func (u RegistrationUser) Name() string     { return u.name }
func (u RegistrationUser) Surname() string  { return u.surname }
func (u RegistrationUser) Email() string    { return u.email }
func (u RegistrationUser) Login() string    { return u.login }
func (u RegistrationUser) Password() string { return u.password }
func (u RegistrationUser) Phone() string    { return u.phone }

type AuthenticationUser struct {
	login    string
	password string
}

func NewAuthenticationUser(login, password string) (AuthenticationUser, error) {
	login = strings.TrimSpace(login)

	if err := checkLen("login", login, 1, maxFieldLen); err != nil {
		return AuthenticationUser{}, err
	}

	if err := checkLen("password", password, 1, maxFieldLen); err != nil {
		return AuthenticationUser{}, err
	}

	return AuthenticationUser{login: login, password: password}, nil
}

func (u AuthenticationUser) Login() string    { return u.login }
func (u AuthenticationUser) Password() string { return u.password }

func checkLen(field, v string, min, max int) error {
	n := utf8.RuneCountInString(v)
	switch {
	case n == 0:
		return fmt.Errorf("%w: %s", apperrors.ErrEmpty, field)
	case n > max:
		return fmt.Errorf("%w: %s must be at most %d characters", apperrors.ErrTooLong, field, max)
	case n < min:
		return fmt.Errorf("%w: %s must be at least %d characters", apperrors.ErrInvalidInput, field, min)
	}
	return nil
}

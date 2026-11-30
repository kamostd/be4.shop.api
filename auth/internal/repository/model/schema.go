package model

import (
	"time"

	"github.com/google/uuid"
)

const UsersTable = "users"

// Column
const (
	UsersColID           = "id"
	UsersColLogin        = "login"
	UsersColName         = "name"
	UsersColSurname      = "surname"
	UsersColEmail        = "email"
	UsersColPhone        = "phone"
	UsersColPasswordHash = "password_hash"
	UsersColRole         = "role"
	UsersColCreatedAt    = "created_at"
	UsersColUpdatedAt    = "updated_at"
)

// Constraint
const (
	// UNIQUE
	UsersConstraintLoginKey = "users_login_key"
	UsersConstraintEmailKey = "users_email_key"
	UsersConstraintPhoneKey = "users_phone_key"

	// CHECK
	UsersConstraintLoginLen     = "users_login_len"
	UsersConstraintNameLen      = "users_name_len"
	UsersConstraintSurnameLen   = "users_surname_len"
	UsersConstraintEmailLen     = "users_email_len"
	UsersConstraintEmailLower   = "users_email_lower"
	UsersConstraintPhoneE164    = "users_phone_e164"
	UsersConstraintHashNotEmpty = "users_hash_notempty"
	UsersConstraintRoleCheck    = "users_role_check"
)

type UserRow struct {
	ID           uuid.UUID `db:"id"`
	Login        string    `db:"login"`
	Name         string    `db:"name"`
	Surname      string    `db:"surname"`
	Email        string    `db:"email"`
	Phone        string    `db:"phone"`
	PasswordHash string    `db:"password_hash"`
	Role         string    `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

func NewUserRow(
	Id uuid.UUID,
	login string,
	name string,
	surname string,
	email string,
	phone string,
	passwordHash string,
	role string,
	createdAt, updatedAt time.Time,
) UserRow {
	return UserRow{
		ID:           Id,
		Login:        login,
		Name:         name,
		Surname:      surname,
		Email:        email,
		Phone:        phone,
		PasswordHash: passwordHash,
		Role:         role,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}
